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
REPOSITORY = "resoltico/pdfconcat"
PRODUCT_URL = f"https://github.com/{REPOSITORY}/releases/download"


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
           if not key.upper().startswith(("PDFCONCAT_", "TECTRUN_", "XDG_"))
           and key.upper() not in {"GH_TOKEN", "GITHUB_TOKEN"}}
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


def path_state(work, env):
    if WINDOWS:
        return invoke(["pwsh", "-NoProfile", "-NonInteractive", "-Command",
                       "[Environment]::GetEnvironmentVariable('Path', 'User') | ConvertTo-Json -Compress"],
                      work, env, capture=True).stdout
    return (Path(env["HOME"]) / ".profile").read_bytes()


def previous_release(tag, work):
    previous = work / "previous"
    previous.mkdir()
    for name in (LAUNCHER, "release-plan.json"):
        asset = previous / name
        download(f"{PRODUCT_URL}/{tag}/{name}", asset)
        subprocess.run(["gh", "release", "verify-asset", tag, asset, "--repo", REPOSITORY],
                       check=True, timeout=120)
    plan = json.loads((previous / "release-plan.json").read_bytes())
    if plan["product_tag"] != tag:
        raise ValueError(f"The verified update starting point does not match {tag}.")
    return previous / LAUNCHER, plan["product_revision"]


def smoke(args, work):
    env = isolated_env(work)
    destination = work / "test tools"
    destination.mkdir()
    sentinel = destination / "user-file.txt"
    sentinel.write_bytes(b"user file\n")
    if args.previous_release:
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
        install(args.previous_mirror / LAUNCHER, destination, prior["product_tag"],
                prior["product_revision"], work, prior_env)
        print(f"Installed qualified update fixture {prior['product_tag']} at {prior['product_revision']}.", flush=True)
    if args.previous_release:
        if stable_version(args.previous_release) >= stable_version(args.tag):
            raise ValueError("The installed-engine update must start from an older release.")
        prior_launcher, prior_source = previous_release(args.previous_release, work)
        prior_engine = install(prior_launcher, destination, args.previous_release, prior_source, work, env)
        print(f"Installed verified update starting point {args.previous_release} at {prior_source}.", flush=True)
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
    if args.previous_release and path_state(work, env) != original_path:
        raise ValueError("Offline uninstall changed the pre-existing PATH state after update.")
    print(f"{check} and offline uninstall passed for {args.tag} at {args.source}.", flush=True)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("source")
    transport = parser.add_mutually_exclusive_group(required=True)
    transport.add_argument("--mirror", type=lambda path: Path(path).resolve())
    transport.add_argument("--digest")
    previous = parser.add_mutually_exclusive_group()
    previous.add_argument("--previous-mirror", type=lambda path: Path(path).resolve(),
                          help="Older qualified bundle for a local saved-launcher update.")
    previous.add_argument("--previous-release", help="Immutable published tag for an installed-engine update.")
    args = parser.parse_args()
    if args.previous_release and not args.digest:
        parser.error("The published update starting point requires --digest.")
    if args.previous_mirror and not args.mirror:
        parser.error("The local update starting point requires --mirror.")
    try:
        stable_version(args.tag)
        with tempfile.TemporaryDirectory(prefix="pdfconcat-smoke-") as temp:
            smoke(args, Path(temp).resolve())
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
