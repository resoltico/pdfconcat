# SPDX-License-Identifier: AGPL-3.0-only
"""Collect and verify the exact release files used by installer smoke tests."""

from dataclasses import dataclass
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import sys
import tarfile
import zipfile

from release_candidate import stable_version
from release_transition import LEGACY_PLAN_FORMAT, PLAN_ASSET, PLAN_FORMAT, engine_asset


WINDOWS = os.name == "nt"
SUFFIX = ".exe" if WINDOWS else ""
LAUNCHER = "install.ps1" if WINDOWS else "install.sh"
LEGAL = {"LICENSE", "PROJECT-NOTICE.md", "LICENSE-COMMERCIAL.md", "NOTICES.txt"}
REPOSITORY = "resoltico/pdfconcat"
PRODUCT_URL = f"https://github.com/{REPOSITORY}/releases/download"
TLS_OVERRIDES = {"CURL_CA_BUNDLE", "CURL_SSL_BACKEND", "SSL_CERT_FILE", "SSL_CERT_DIR", "SSLKEYLOGFILE",
                 "GIT_SSL_CAINFO", "GIT_SSL_CAPATH", "GIT_SSL_NO_VERIFY"}


def public_https_env():
    return {key: value for key, value in os.environ.items()
            if key.upper() not in TLS_OVERRIDES and not key.upper().endswith("_PROXY")}


def sha256(path):
    with path.open("rb") as asset:
        return hashlib.file_digest(asset, "sha256").hexdigest()


def windows_system_directory():
    import ctypes

    directory = ctypes.create_unicode_buffer(32768)
    length = ctypes.windll.kernel32.GetSystemDirectoryW(directory, len(directory))
    if not length or length >= len(directory):
        raise OSError("Could not locate the native Windows system directory.")
    return Path(directory.value)


def native_curl():
    return windows_system_directory() / "curl.exe" if WINDOWS else "curl"


def download(url, path):
    subprocess.run([native_curl(), "-q", "--proto", "=https",
                    "--proto-redir", "=https", "--tlsv1.2", "--fail", "--silent", "--show-error",
                    "--location", "--max-redirs", "5", "--retry", "3", "--connect-timeout", "15",
                    "--max-time", "120", "--output", path, url], env=public_https_env(), check=True)


def native_target():
    cpu = os.environ.get("RUNNER_ARCH", platform.machine()).lower()
    arch = {"x64": "amd64", "x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[cpu]
    return ("windows" if WINDOWS else sys.platform), arch


def release_target():
    system, arch = native_target()
    return {"darwin": "macos"}.get(system, system), {"amd64": "x86_64", "arm64": "aarch64"}[arch]


def require_digest(path, expected, size=None):
    observed = sha256(path)
    if observed != expected or (size is not None and path.stat().st_size != size):
        raise ValueError(f"{path.name} differs from its verified release identity.")
    return observed


def archive_payload(archive, target):
    """Hash the published members without extracting any path to disk."""
    names = {target["executable"], *target["legal_files"]}
    prefix = f"{target['archive_root']}/" if target["archive_root"] else ""
    members = {}
    if archive.suffix == ".zip":
        with zipfile.ZipFile(archive) as data:
            for name in names:
                with data.open(prefix + name) as content:
                    members[name] = hashlib.file_digest(content, "sha256").hexdigest()
        return members
    with tarfile.open(archive, "r:gz") as data:
        for name in names:
            member = data.getmember(prefix + name)
            if not member.isfile():
                raise ValueError(f"Product archive member is not a regular file: {name}.")
            with data.extractfile(member) as content:
                members[name] = hashlib.file_digest(content, "sha256").hexdigest()
        return members


@dataclass(frozen=True)
class Release:
    launcher: Path
    archive: Path
    tag: str
    source: str
    format: str
    tectrun_version: str
    tectrun_revision: str
    archive_sha256: str
    launcher_sha256: str
    engine_sha256: str
    plan_sha256: str
    payload: dict[str, str]

    def evidence(self, side):
        return {f"{side}_{key}": getattr(self, key) for key in
                ("tag", "source", "format", "launcher_sha256", "engine_sha256", "plan_sha256")}


def collect_release(location, *, tag=None, source=None, launcher_digest=None, plan_digest=None, public=False):
    """Gather a qualified mirror, qualified candidate, or attested previous release."""
    if public:
        location.mkdir()
    elif not location.is_dir():
        raise ValueError(f"Missing qualified release mirror: {location}.")
    if public and launcher_digest is None:
        subprocess.run(["gh", "release", "verify", tag, "--repo", REPOSITORY],
                       env=public_https_env(), check=True, timeout=120)

    def acquire(name):
        # Plan asset names are single portable basenames.
        if not re.fullmatch(r"[a-zA-Z0-9._-]+", name) or name in {".", ".."}:
            raise ValueError(f"Invalid release asset name: {name!r}.")
        asset = location / name
        if public:
            download(f"{PRODUCT_URL}/{tag}/{name}", asset)
            if launcher_digest is None:
                subprocess.run(["gh", "release", "verify-asset", tag, asset, "--repo", REPOSITORY],
                               env=public_https_env(), check=True, timeout=120)
        return asset

    launcher = acquire(LAUNCHER)
    plan_path = acquire(PLAN_ASSET)
    observed_launcher = require_digest(launcher, launcher_digest) if launcher_digest else sha256(launcher)
    observed_plan = require_digest(plan_path, plan_digest) if plan_digest else sha256(plan_path)
    plan = json.loads(plan_path.read_bytes())
    stable_version(plan["product_tag"])
    if (tag is not None and plan["product_tag"] != tag) or (source is not None and plan["product_revision"] != source):
        raise ValueError(f"The verified release plan does not match {tag} at {source}.")
    if plan["format"] not in {LEGACY_PLAN_FORMAT, PLAN_FORMAT}:
        raise ValueError(f"Unsupported release-plan format: {plan['format']!r}.")
    if plan["repository"] != {"owner": "resoltico", "name": "pdfconcat"} or plan["product"]["id"] != "pdfconcat":
        raise ValueError("The plan does not belong to PDFConcat.")

    system, arch = release_target()
    engine, = (row for row in plan["engines"] if (row["os"], row["arch"]) == (system, arch))
    target, = (row for row in plan["targets"] if (row["os"], row["arch"]) == (system, arch))
    if target["executable"] != "pdfconcat" + SUFFIX or set(target["legal_files"]) != LEGAL:
        raise ValueError("The product archive target does not identify the PDFConcat payload.")
    # Generation one did not carry byte counts. Its immutable asset attestation
    # and published plan digest authenticate the historical fixture.
    observed_engine = require_digest(acquire(engine_asset(plan["tectrun_version"], system, arch)), engine["sha256"],
                                     engine["size"] if plan["format"] == PLAN_FORMAT else None)
    archive = acquire(target["asset"])
    observed_archive = require_digest(archive, target["archive_sha256"],
                                      target["archive_size"] if plan["format"] == PLAN_FORMAT else None)
    return Release(launcher=launcher, archive=archive, tag=plan["product_tag"], source=plan["product_revision"],
                   format=plan["format"], tectrun_version=plan["tectrun_version"],
                   tectrun_revision=plan["tectrun_revision"], archive_sha256=observed_archive,
                   launcher_sha256=observed_launcher, engine_sha256=observed_engine, plan_sha256=observed_plan,
                   payload=archive_payload(archive, target))
