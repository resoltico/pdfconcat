# SPDX-License-Identifier: AGPL-3.0-only
"""Exercise Tectrun installation, update and offline uninstall on this host."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import subprocess
import sys
import tempfile

from release_candidate import stable_version


WINDOWS = os.name == "nt"
SUFFIX = ".exe" if WINDOWS else ""
LAUNCHER = "install.ps1" if WINDOWS else "install.sh"
LEGAL = {"LICENSE", "PROJECT-NOTICE.md", "LICENSE-COMMERCIAL.md", "NOTICES.txt"}
LEGACY_TAG = "v0.24.1"
LEGACY_CHECKSUMS = "acb363b9e28f6693968baa50fa5c9672b2206f8d5aed8749b5cf9fce07bf9b1e"
PRODUCT_URL = "https://github.com/resoltico/pdfconcat/releases/download"


def sha256(path):
    with path.open("rb") as asset:
        return hashlib.file_digest(asset, "sha256").hexdigest()


def download(url, path):
    subprocess.run(["curl.exe" if WINDOWS else "curl", "-q", "--proto", "=https",
                    "--proto-redir", "=https", "--tlsv1.2", "--fail", "--silent", "--show-error",
                    "--location", "--max-redirs", "5", "--retry", "3", "--connect-timeout", "15",
                    "--max-time", "120", "--output", path, url], check=True)


def launcher_command(launcher):
    if WINDOWS:
        return ["pwsh", "-NoProfile", "-NonInteractive", "-File", launcher]
    return ["sh", launcher]


def invoke(command, work, env, capture=False, check=True):
    return subprocess.run(command, cwd=work, env=env, stdin=subprocess.DEVNULL,
                          capture_output=capture, check=check, timeout=120)


def isolated_env(work):
    env = {key: value for key, value in os.environ.items()
           if not key.upper().startswith(("PDFCONCAT_", "TECTRUN_", "XDG_"))}
    home = work / "home"
    home.mkdir()
    env.update(HOME=str(home), SHELL="/bin/sh", XDG_CACHE_HOME=str(home / ".cache"),
               LOCALAPPDATA=str(home), TEMP=str(work), TMP=str(work), TMPDIR=str(work))
    if not WINDOWS:
        env["PATH"] = "/usr/bin:/bin:/usr/sbin:/sbin"
    return env


def native_target():
    cpu = os.environ.get("RUNNER_ARCH", platform.machine()).lower()
    arch = {"x64": "amd64", "x86_64": "amd64", "amd64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[cpu]
    return ("windows" if WINDOWS else sys.platform), arch


def verify_installation(destination, tag, source, work, env):
    version = tag[1:]
    executable = destination / ("pdfconcat" + SUFFIX)
    result = invoke([executable, "--version"], work, env, capture=True)
    want = f"pdfconcat {version}".encode("ascii")
    allowed = (want + b"\n", want + b"\r\n") if WINDOWS else (want + b"\n",)
    if result.stdout not in allowed or result.stderr:
        raise ValueError(f"Unexpected version probe bytes: {result.stdout!r} {result.stderr!r}")
    metadata = json.loads(invoke([executable, "version", "--json"], work, env, capture=True).stdout)
    if (metadata["version"], metadata["commit"]) != (version, source):
        raise ValueError(f"Installed executable differs from {tag} at {source}: {metadata}")
    if metadata["platform"] != "/".join(native_target()):
        raise ValueError(f"The installed executable is not the native target: {metadata['platform']}.")
    record = destination / ".pdfconcat-install"
    legal = record / "legal"
    receipt = record / "record.json"
    if (sha256(receipt) != (record / "record.sha256").read_text(encoding="ascii").strip()
            or json.loads(receipt.read_bytes())["version"] != tag):
        raise ValueError(f"The installed receipt does not verify for {tag}.")
    if {entry.name for entry in legal.iterdir()} != LEGAL:
        raise ValueError("The installer did not record the complete legal inventory.")
    notices = invoke([executable, "licenses"], work, env, capture=True).stdout
    if (legal / "NOTICES.txt").read_bytes() != notices:
        raise ValueError("Installed notices differ from the product's embedded notices.")
    return record / "engine" / ("tectrun-engine" + SUFFIX)


def install(launcher, destination, tag, source, work, env, modify_path=False):
    options = [] if modify_path else ["--no-modify-path"]
    invoke([*launcher_command(launcher), "--install-dir", destination, "--version", tag, *options], work, env)
    return verify_installation(destination, tag, source, work, env)


def uninstall(engine, destination, sentinel, work, env):
    offline = dict(env, PDFCONCAT_DOWNLOAD_BASE=str(work / "unavailable mirror"))
    invoke([engine, "uninstall"], work, offline)
    if ((destination / ("pdfconcat" + SUFFIX)).exists()
            or (destination / ".pdfconcat-install").exists()
            or not (destination / ".pdfconcat-install.lock").is_file()
            or sentinel.read_bytes() != b"user file\n"):
        raise ValueError("Offline uninstall left managed files or changed user data.")


def legacy_fixture(work, mirror):
    system, arch = native_target()
    archive = f"pdfconcat_{system}_{arch}." + ("zip" if WINDOWS else "tar.gz")
    if mirror is None:
        mirror = work / "legacy-assets"
        mirror.mkdir()
        for name in ("checksums.txt", LAUNCHER, archive):
            download(f"{PRODUCT_URL}/{LEGACY_TAG}/{name}", mirror / name)
    checksums = mirror / "checksums.txt"
    if sha256(checksums) != LEGACY_CHECKSUMS:
        raise ValueError(f"The legacy {LEGACY_TAG} checksum fixture has changed.")
    entries = dict(line.split()[::-1] for line in checksums.read_text(encoding="ascii").splitlines())
    for name in (LAUNCHER, archive):
        if sha256(mirror / name) != entries[name]:
            raise ValueError(f"The legacy {LEGACY_TAG} fixture differs for {name}.")
    return mirror


def path_state(work, env):
    if WINDOWS:
        return invoke(["pwsh", "-NoProfile", "-NonInteractive", "-Command",
                       "[Environment]::GetEnvironmentVariable('Path', 'User') | ConvertTo-Json -Compress"],
                      work, env, capture=True).stdout
    return (Path(env["HOME"]) / ".profile").read_bytes()


def migrate(args, work, mirror, check_refusal):
    work.mkdir()
    env = isolated_env(work)
    destination = work / "migration tools"
    state = destination / ".pdfconcat-install"
    executable = destination / ("pdfconcat" + SUFFIX)
    sentinel = Path(env["HOME"]) / "user-file.txt"
    sentinel.write_bytes(b"user file\n")
    if not WINDOWS:
        (Path(env["HOME"]) / ".profile").write_bytes(b"# user startup file\n")
    before_path = path_state(work, env)

    legacy = dict(env, PDFCONCAT_DOWNLOAD_BASE=str(mirror))
    old_launcher = launcher_command(mirror / LAUNCHER)
    if WINDOWS:
        old_command = [*old_launcher, "-InstallDir", destination, "-NoModifyPath"]
        install_flags, uninstall_flags = ["-Version", LEGACY_TAG[1:]], ["-Uninstall"]
    else:
        old_command = [*old_launcher, "--install-dir", destination]
        install_flags, uninstall_flags = ["--version", LEGACY_TAG[1:]], ["--uninstall"]
    invoke([*old_command, *install_flags], work, legacy)
    old_digest = sha256(executable)
    receipt = {path.relative_to(state): sha256(path) for path in state.rglob("*") if path.is_file()}
    old_path = path_state(work, env)
    if not receipt or (WINDOWS and old_path != before_path) or (not WINDOWS and old_path == before_path):
        raise ValueError("The legacy installation did not establish the expected receipt and PATH state.")

    launcher = args.mirror / LAUNCHER
    env["PDFCONCAT_DOWNLOAD_BASE"] = str(args.mirror)
    if check_refusal:
        lock = destination / ".pdfconcat-install.lock"
        had_lock = lock.exists()
        attempt = invoke([*launcher_command(launcher), "--install-dir", destination, "--no-modify-path"],
                         work, env, capture=True, check=False)
        after = {path.relative_to(state): sha256(path) for path in state.rglob("*") if path.is_file()}
        if (attempt.returncode == 0 or receipt != after or sha256(executable) != old_digest
                or path_state(work, env) != old_path):
            raise ValueError(f"Tectrun did not preserve the refused legacy installation: {attempt.stderr!r}")
        if lock.exists() != had_lock:
            raise ValueError(f"Refusal changed the legacy install lock and can prevent exact-tag removal: "
                             f"{attempt.stderr!r}")

    offline = dict(legacy, PDFCONCAT_DOWNLOAD_BASE=str(work / "unavailable mirror"))
    invoke([*old_command, *uninstall_flags], work, offline)
    if executable.exists() or state.exists() or path_state(work, env) != before_path:
        raise ValueError("Exact-tag legacy uninstall left an executable, receipt or owned PATH edit.")

    engine = install(launcher, destination, args.tag, args.source, work, env, modify_path=not WINDOWS)
    if (path_state(work, env) == before_path) != WINDOWS:
        raise ValueError("Fresh Tectrun install did not establish the expected PATH state.")
    uninstall(engine, destination, sentinel, work, env)
    if path_state(work, env) != before_path:
        raise ValueError("Tectrun uninstall changed the pre-existing PATH state.")
    sequence = " after a refused Tectrun install" if check_refusal else " before installing Tectrun"
    print(f"Legacy {LEGACY_TAG} exact-tag removal{sequence}, then fresh Tectrun install, passed.", flush=True)


def smoke(args, work):
    env = isolated_env(work)
    destination = work / "test tools"
    destination.mkdir()
    sentinel = destination / "user-file.txt"
    sentinel.write_bytes(b"user file\n")
    if args.installed_engine_update:
        if not WINDOWS:
            (Path(env["HOME"]) / ".profile").write_bytes(b"# user startup file\n")
        original_path = path_state(work, env)
    if args.mirror:
        launcher = args.mirror / LAUNCHER
        env["PDFCONCAT_DOWNLOAD_BASE"] = str(args.mirror)
    else:
        launcher = work / LAUNCHER
        download(f"{PRODUCT_URL}/{args.tag}/{LAUNCHER}", launcher)
        if sha256(launcher) != args.digest:
            raise ValueError(f"Public {LAUNCHER} differs from the qualified installer for {args.tag}.")
    if args.previous_mirror:
        prior = json.loads((args.previous_mirror / "release-plan.json").read_bytes())
        if stable_version(prior["product_tag"]) >= stable_version(args.tag):
            raise ValueError("Use an older verified bundle as the update fixture.")
        prior_env = dict(env, PDFCONCAT_DOWNLOAD_BASE=str(args.previous_mirror))
        prior_engine = install(args.previous_mirror / LAUNCHER, destination, prior["product_tag"],
                               prior["product_revision"], work, prior_env)
        print(f"Installed qualified update fixture {prior['product_tag']} at {prior['product_revision']}.", flush=True)
    if args.installed_engine_update:
        print(f"Running the installed engine's update --version {args.tag} via the public exact-tag route.", flush=True)
        invoke([prior_engine, "update", "--version", args.tag], work, env)
        engine = verify_installation(destination, args.tag, args.source, work, env)
        if path_state(work, env) != original_path:
            raise ValueError("The installed-engine update changed the pre-existing PATH state.")
        check = "Installed-engine exact-tag update"
    else:
        engine = install(launcher, destination, args.tag, args.source, work, env)
        check = "Saved-launcher update" if args.previous_mirror else f"Tectrun {LAUNCHER} install"
    uninstall(engine, destination, sentinel, work, env)
    if args.installed_engine_update and path_state(work, env) != original_path:
        raise ValueError("Offline uninstall changed the pre-existing PATH state after update.")
    print(f"{check} and offline uninstall passed for {args.tag} at {args.source}.", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("source")
    transport = parser.add_mutually_exclusive_group(required=True)
    transport.add_argument("--mirror", type=lambda path: Path(path).resolve())
    transport.add_argument("--digest")
    legacy = parser.add_mutually_exclusive_group()
    legacy.add_argument("--legacy-public", action="store_true", help="Download the pinned legacy migration fixture.")
    legacy.add_argument("--legacy-mirror", type=lambda path: Path(path).resolve())
    parser.add_argument("--check-legacy-refusal", action="store_true",
                        help="Also require exact-tag removal to work after a refused Tectrun install.")
    parser.add_argument("--previous-mirror", type=lambda path: Path(path).resolve(),
                        help="Older qualified bundle for an update rehearsal.")
    parser.add_argument("--installed-engine-update", action="store_true",
                        help="Run the older fixture's installed engine against the staged tag.")
    args = parser.parse_args()
    if (args.legacy_public or args.legacy_mirror) and not args.mirror:
        parser.error("Legacy migration fixtures require --mirror.")
    if args.installed_engine_update and not (args.digest and args.previous_mirror):
        parser.error("Installed-engine update requires --digest and --previous-mirror.")
    if args.previous_mirror and not (args.mirror or args.installed_engine_update):
        parser.error("An older fixture requires --mirror or --installed-engine-update.")
    if args.check_legacy_refusal and not (args.legacy_public or args.legacy_mirror):
        parser.error("The refusal check requires a legacy fixture.")
    try:
        stable_version(args.tag)
        with tempfile.TemporaryDirectory(prefix="pdfconcat-smoke-") as temp:
            smoke(args, Path(temp).resolve())
        if args.legacy_public or args.legacy_mirror:
            with tempfile.TemporaryDirectory(prefix="pdfconcat-migration-") as temp:
                work = Path(temp).resolve()
                fixture = legacy_fixture(work, args.legacy_mirror)
                migrate(args, work / "uninstall first", fixture, check_refusal=False)
                if args.check_legacy_refusal:
                    migrate(args, work / "refused install", fixture, check_refusal=True)
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
