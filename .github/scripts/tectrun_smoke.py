# SPDX-License-Identifier: AGPL-3.0-only
"""Exercise Tectrun installation, update and offline uninstall on this host."""

import argparse
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import sys
import tempfile

from release_candidate import stable_version
from release_transition import LEGACY_PLAN_FORMAT, PLAN_FORMAT, route, transition_outcomes
from tectrun_smoke_cleanup import (
    cleanup_entries, known_cleanup_inputs, remove_reported_retirement, reported_paths, restore_path_on_failure,
)
from tectrun_smoke_release import (
    LAUNCHER, LEGAL, SUFFIX, WINDOWS, collect_release, native_target, public_https_env, release_target, sha256,
    windows_system_directory,
)


PRODUCT = "pdfconcat" + SUFFIX
RECORD = ".pdfconcat-install"
LOCK = ".pdfconcat-install.lock"
PLAN_BYTES = b'{"version":11,"output":"sentinel.pdf","page_defaults":{"size":"A4"},"items":[{"page":{}}]}\n'


def powershell_command():
    executable = shutil.which("pwsh.exe") or windows_system_directory() / "WindowsPowerShell" / "v1.0" / "powershell.exe"
    return [executable, "-NoProfile", "-NonInteractive"]


def launcher_command(launcher):
    if WINDOWS:
        return [*powershell_command(), "-File", launcher]
    return ["sh", launcher]


def invoke(command, work, env, capture=False, check=True):
    return subprocess.run(command, cwd=work, env=env, stdin=subprocess.DEVNULL,
                          capture_output=capture, check=check, timeout=120)


def invoke_mutation(command, destination, work, env, check=True):
    if not WINDOWS:
        if check:
            return invoke(command, work, env)
        return invoke(command, work, env, capture=True, check=False)
    existing, hashes = known_cleanup_inputs(destination, work)
    result = invoke(command, work, env, capture=True, check=False)
    if check:
        for stream, output in ((sys.stdout, result.stdout), (sys.stderr, result.stderr)):
            stream.buffer.write(output)
            stream.flush()
        result.check_returncode()
    paths = reported_paths(result)
    if result.returncode and paths:
        raise ValueError(f"Tectrun refused the transition and reported unresolved cleanup: {paths}.")
    for path in paths:
        remove_reported_retirement(path, destination, work, existing, hashes)
    if leftovers := cleanup_entries(destination, work) - existing:
        raise ValueError(f"Tectrun left an unreported smoke stage or retirement: {sorted(map(str, leftovers))}.")
    return result


def isolated_env(work):
    env = {key: value for key, value in public_https_env().items()
           if not key.upper().startswith(("PDFCONCAT_", "TECTRUN_", "XDG_"))
           and key.upper() not in {"GH_TOKEN", "GITHUB_TOKEN"}}
    home = work / "home"
    home.mkdir()
    env.update(HOME=str(home), SHELL="/bin/sh", XDG_CACHE_HOME=str(home / ".cache"),
               LOCALAPPDATA=str(home), TEMP=str(work), TMP=str(work), TMPDIR=str(work))
    if not WINDOWS:
        env["PATH"] = "/usr/bin:/bin:/usr/sbin:/sbin"
        (home / ".profile").write_bytes(b"# user startup file\n")
    return env


def verify_installation(destination, release, work, env, managed_path):
    version = release.tag[1:]
    executable = destination / PRODUCT
    result = invoke([executable, "--version"], work, env, capture=True)
    want = f"pdfconcat {version}".encode("ascii")
    allowed = (want + b"\n", want + b"\r\n") if WINDOWS else (want + b"\n",)
    if result.stdout not in allowed or result.stderr:
        raise ValueError(f"Unexpected version probe bytes: {result.stdout!r} {result.stderr!r}")
    metadata = json.loads(invoke([executable, "version", "--json"], work, env, capture=True).stdout)
    if (metadata["version"], metadata["commit"], metadata["platform"]) != (
            version, release.source, "/".join(native_target())):
        raise ValueError(f"Installed executable differs from the native {release.tag} at {release.source}: {metadata}")

    record = destination / RECORD
    legal = record / "legal"
    engine = record / "engine" / ("tectrun-engine" + SUFFIX)
    if {entry.name for entry in legal.iterdir()} != LEGAL:
        raise ValueError("The installer did not record the complete legal inventory.")
    actual = {PRODUCT: sha256(executable), **{name: sha256(legal / name) for name in LEGAL}}
    if actual != release.payload or sha256(engine) != release.engine_sha256:
        raise ValueError(f"Installed executable, legal or engine bytes differ from {release.tag}.")
    notices = invoke([executable, "licenses"], work, env, capture=True).stdout
    if (legal / "NOTICES.txt").read_bytes() != notices:
        raise ValueError("Installed notices differ from the product's embedded notices.")

    if release.format == PLAN_FORMAT:
        status = invoke([engine, "status", "--language", "en"], work, env, capture=True).stdout.decode("utf-8")
        status = status.translate(str.maketrans("", "", "\u2068\u2069"))
        edits = "1 managed PATH edit." if managed_path else "0 managed PATH edits."
        if (f"PDFConcat {release.tag} is verified at " not in status
                or f"with Tectrun {release.tectrun_version} and an established product lock." not in status
                or f"The installation record lists {edits}" not in status):
            raise ValueError(f"Tectrun status did not verify installation identity and PATH ownership: {status!r}")
    elif release.format == LEGACY_PLAN_FORMAT:
        verify_historical_record(record, release, managed_path)
    else:
        raise ValueError(f"Cannot verify installation using plan format {release.format!r}.")
    return engine


def verify_historical_record(record, release, managed_path):
    # The historical engine does not expose status. Observe its existing
    # fixture read-only and use the exact old engine for the removal check.
    receipt = record / "record.json"
    if sha256(receipt) != (record / "record.sha256").read_text(encoding="ascii").strip():
        raise ValueError(f"The historical receipt does not verify for {release.tag}.")
    data = json.loads(receipt.read_bytes())
    if (data["version"] != release.tag or data["plan_sha256"] != release.plan_sha256
            or data["engine"]["sha256"] != release.engine_sha256
            or data["engine"]["version"] != release.tectrun_version
            or len(data["path_edits"]) != int(managed_path)):
        raise ValueError(f"The historical receipt differs from the verified {release.tag} bundle.")


def launch_saved_installer(release, destination, work, env, modify_path):
    options = [] if modify_path else ["--no-modify-path"]
    invoke_mutation([*launcher_command(release.launcher), "--install-dir", destination, "--version", release.tag,
                     "--language", "en", *options], destination, work, env)


def install(release, destination, work, env, managed_path=False):
    launch_saved_installer(release, destination, work, env, modify_path=managed_path)
    return verify_installation(destination, release, work, env, managed_path)


def snapshot(directory):
    state = {}
    for entry in directory.rglob("*"):
        mode = entry.lstat().st_mode
        if stat.S_ISREG(mode):
            state[entry.relative_to(directory)] = (mode, sha256(entry))
        elif stat.S_ISDIR(mode):
            state[entry.relative_to(directory)] = (mode, None)
        else:
            raise ValueError(f"Unexpected filesystem entry in the smoke fixture: {entry}.")
    return state


def uninstall(engine, destination, work, env, retained=()):
    offline = {key: value for key, value in env.items()
               if key.upper() not in {"HTTPS_PROXY", "HTTP_PROXY", "ALL_PROXY", "NO_PROXY"}}
    offline.update(PDFCONCAT_DOWNLOAD_BASE=str(work / "unavailable mirror"),
                   HTTPS_PROXY="http://127.0.0.1:1", ALL_PROXY="http://127.0.0.1:1")
    invoke_mutation([engine, "uninstall", "--language", "en"], destination, work, offline)
    if {entry.name for entry in destination.iterdir()} != {LOCK, *retained} or not (destination / LOCK).is_file():
        raise ValueError("Offline uninstall did not remove the complete managed installation.")


def path_state(work, env):
    if WINDOWS:
        output = invoke([*powershell_command(), "-Command",
                         "[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); "
                         "@{ path = [Environment]::GetEnvironmentVariable('Path', 'User') } | ConvertTo-Json -Compress"],
                        work, env, capture=True).stdout
        return json.loads(output)["path"]
    return (Path(env["HOME"]) / ".profile").read_bytes()


def verify_path(expected, work, env):
    if path_state(work, env) != expected:
        raise ValueError("Managed PATH differs from the required before/after state.")


def seed_product_data(directory, executable, work, env):
    directory.mkdir()
    plan = directory / "sentinel.json"
    report = directory / "sentinel.report.json"
    plan.write_bytes(PLAN_BYTES)
    invoke([executable, "build", "--plan", plan, "--report", report], work, env)
    if not (directory / "sentinel.pdf").read_bytes().startswith(b"%PDF-") or not report.is_file():
        raise ValueError("PDFConcat did not create its sentinel PDF and report.")
    return snapshot(directory)


def verify_data(directory, expected):
    if snapshot(directory) != expected:
        raise ValueError("The transition changed a user plan, generated PDF or product report.")


def verify_new_product_data(executable, directory, expected, work, env):
    verify_data(directory, expected)
    invoke([executable, "check", "--plan", directory / "sentinel.json",
            "--output", work / "check-only.pdf"], work, env)
    verify_data(directory, expected)


def start_previous(previous, destination, data, work, env, previous_env):
    original_path = path_state(work, env)
    engine = install(previous, destination, work, previous_env, managed_path=True)
    managed_path = path_state(work, env)
    marker = str(destination) if WINDOWS else os.fsencode(destination)
    if not managed_path or managed_path == original_path or marker not in managed_path:
        raise ValueError("The previous installer did not establish its managed PATH edit.")
    sentinel = seed_product_data(data, destination / PRODUCT, work, env)
    return engine, original_path, managed_path, sentinel


def old_update_refusal(previous, candidate):
    reason = b"UnsupportedFormat"
    if WINDOWS and previous.tectrun_version == "0.4.1":
        # v0.4.1 checks the body before it decodes the plan. Its Windows
        # bootstrap limit lives in Tectrun crates/plan/src/lib.rs at that tag.
        launcher = candidate.launcher.read_bytes()
        lines = [line for line in launcher.splitlines(keepends=True) if line.startswith(b"$tectrunPlan = '")]
        if len(lines) != 1:
            raise ValueError("The verified PowerShell launcher does not have one plan assignment.")
        if len(launcher) - len(lines[0]) > 8 * 1024:
            reason = b"TooLarge"
    return b"Could not verify the installation record. " + reason


def require_old_update_refusal(engine, destination, update_command, work, env, expected):
    before = snapshot(destination)
    result = invoke_mutation([engine, *update_command], destination, work, env, check=False)
    if result.returncode != 1 or result.stdout or result.stderr.strip() != expected:
        raise ValueError(f"The old installed engine did not refuse the new release as expected ({expected!r}). "
                         f"Exit {result.returncode}, stdout {result.stdout!r}, stderr {result.stderr!r}")
    if snapshot(destination) != before:
        raise ValueError("The incompatible update changed managed installation files.")
    print(result.stderr.decode("utf-8").strip(), flush=True)


def exercise_saved_cutover(candidate, destination, data, sentinel, original_path, managed_path, work, env):
    engine = install(candidate, destination, work, env, managed_path=True)
    verify_path(managed_path, work, env)
    verify_new_product_data(destination / PRODUCT, data, sentinel, work, env)
    uninstall(engine, destination, work, env)
    verify_path(original_path, work, env)
    verify_data(data, sentinel)


def exercise_fallback(previous, candidate, work, env, previous_env):
    destination = work / "fallback tools"
    data = work / "fallback data"
    engine, original_path, managed_path, sentinel = start_previous(
        previous, destination, data, work, env, previous_env)
    uninstall(engine, destination, work, env)
    verify_path(original_path, work, env)
    verify_data(data, sentinel)
    exercise_saved_cutover(candidate, destination, data, sentinel, original_path, managed_path, work, env)


def verify_sibling(sibling, mode):
    if sibling.lstat().st_mode != mode or not stat.S_ISREG(mode) or sibling.read_bytes() != PLAN_BYTES:
        raise ValueError("The transition changed a user plan beside the executable.")


def exercise_shared_directory(previous, candidate, mode, update_command, work, env, previous_env):
    destination = work / "shared tools"
    destination.mkdir()
    sibling = destination / "user-plan.json"
    sibling.write_bytes(PLAN_BYTES)
    sibling_mode = sibling.stat().st_mode
    original_path = path_state(work, env)
    launch_saved_installer(previous, destination, work, previous_env, modify_path=True)
    engine = verify_installation(destination, previous, work, env, managed_path=False)
    verify_path(original_path, work, env)
    verify_sibling(sibling, sibling_mode)
    if mode == "cutover":
        require_old_update_refusal(engine, destination, update_command, work, env,
                                   old_update_refusal(previous, candidate))
        verify_path(original_path, work, env)
        verify_sibling(sibling, sibling_mode)
        launch_saved_installer(candidate, destination, work, env, modify_path=True)
    else:
        invoke_mutation([engine, *update_command], destination, work, env)
    engine = verify_installation(destination, candidate, work, env, managed_path=False)
    verify_path(original_path, work, env)
    verify_sibling(sibling, sibling_mode)
    invoke([destination / PRODUCT, "check", "--plan", sibling, "--output", work / "shared-check.pdf"], work, env)
    verify_sibling(sibling, sibling_mode)
    uninstall(engine, destination, work, env, retained=(sibling.name,))
    verify_path(original_path, work, env)
    verify_sibling(sibling, sibling_mode)


def exercise_transition(candidate, previous, mode, work, env, previous_env):
    if stable_version(previous.tag) >= stable_version(candidate.tag):
        raise ValueError("An exact-tag update must start from an older verified product release.")
    if route(previous.format, candidate.format) != mode:
        raise ValueError("The selected check does not match the previous and candidate plan formats.")
    destination = work / "test tools"
    data = work / "user data"
    with restore_path_on_failure(work, windows=WINDOWS):
        engine, original_path, managed_path, sentinel = start_previous(
            previous, destination, data, work, env, previous_env)
        update_command = ["update", "--version", candidate.tag, "--language", "en"]
        if mode == "cutover":
            require_old_update_refusal(engine, destination, update_command, work, env,
                                       old_update_refusal(previous, candidate))
            verify_path(managed_path, work, env)
            verify_data(data, sentinel)
            exercise_saved_cutover(candidate, destination, data, sentinel, original_path, managed_path, work, env)
            exercise_fallback(previous, candidate, work, env, previous_env)
        else:
            invoke_mutation([engine, *update_command], destination, work, env)
            engine = verify_installation(destination, candidate, work, env, managed_path=True)
            verify_path(managed_path, work, env)
            verify_new_product_data(destination / PRODUCT, data, sentinel, work, env)
            uninstall(engine, destination, work, env)
            verify_data(data, sentinel)
            verify_path(original_path, work, env)
        exercise_shared_directory(previous, candidate, mode, update_command, work, env, previous_env)
    return transition_outcomes(mode)


def transition_evidence(candidate, previous, mode, previous_origin, transport, outcomes):
    system, arch = release_target()
    return {"route": mode, "system": system, "arch": arch,
            "previous_origin": previous_origin, "transport": transport,
            **previous.evidence("previous"), **candidate.evidence("candidate"), "outcomes": outcomes}


def smoke(args, work):
    env = isolated_env(work)
    if args.mirror:
        env["PDFCONCAT_DOWNLOAD_BASE"] = str(args.mirror)
    candidate = collect_release(
        args.mirror or work / "candidate", tag=args.tag, source=args.source, launcher_digest=args.digest,
        plan_digest=args.candidate_plan_digest, public=args.digest is not None)
    if args.route:
        previous = collect_release(args.previous_mirror or work / "previous",
                                   tag=args.previous_release, public=args.previous_release is not None)
        previous_env = dict(env, PDFCONCAT_DOWNLOAD_BASE=str(args.previous_mirror)) if args.previous_mirror else env
        outcomes = exercise_transition(candidate, previous, args.route, work, env, previous_env)
        evidence = transition_evidence(candidate, previous, args.route,
                                       "release" if args.previous_release else "mirror", "public-github", outcomes)
        args.evidence.write_text(json.dumps(evidence, sort_keys=True) + "\n", encoding="utf-8")
    else:
        destination = work / "test tools"
        original_path = path_state(work, env)
        engine = install(candidate, destination, work, env)
        verify_path(original_path, work, env)
        data = work / "user data"
        sentinel = seed_product_data(data, destination / PRODUCT, work, env)
        uninstall(engine, destination, work, env)
        verify_path(original_path, work, env)
        verify_data(data, sentinel)
    print(f"{args.route or LAUNCHER} smoke and data verification passed for {candidate.tag} at {candidate.source}.",
          flush=True)


def parse_args():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tag")
    parser.add_argument("source")
    transport = parser.add_mutually_exclusive_group(required=True)
    transport.add_argument("--mirror", type=lambda path: Path(path).resolve())
    transport.add_argument("--digest")
    parser.add_argument("--candidate-plan-digest")
    previous = parser.add_mutually_exclusive_group()
    previous.add_argument("--previous-mirror", type=lambda path: Path(path).resolve(),
                          help="Qualified compatible starting bundle for an installed-engine update rehearsal.")
    previous.add_argument("--previous-release", help="Immutable published starting tag.")
    parser.add_argument("--route", choices=("cutover", "compatible"))
    parser.add_argument("--evidence", type=Path)
    args = parser.parse_args()
    if args.digest and not args.candidate_plan_digest:
        parser.error("Public smoke requires the candidate plan digest.")
    if args.route:
        if not (args.digest and (args.previous_release or args.previous_mirror) and args.evidence):
            parser.error("A transition requires a public candidate, a starting release or mirror, and --evidence.")
        if args.route == "cutover" and not args.previous_release:
            parser.error("A cutover requires an immutable published starting release.")
    elif args.previous_release or args.previous_mirror or args.evidence:
        parser.error("Select an explicit --route for transition checks.")
    return args


if __name__ == "__main__":
    args = parse_args()
    try:
        stable_version(args.tag)
        if args.previous_release:
            stable_version(args.previous_release)
        with tempfile.TemporaryDirectory(prefix="pdfconcat-smoke-") as temp:
            smoke(args, Path(temp).resolve())
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
