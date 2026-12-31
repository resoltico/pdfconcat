# SPDX-License-Identifier: AGPL-3.0-only
"""Clean up Windows retirements and failed PATH edits owned by a smoke workspace."""

from contextlib import contextmanager
from pathlib import Path
import re
import stat
import sys

from tectrun_smoke_release import sha256


IMAGE_NAMES = {"program": "pdfconcat.exe", "engine": "tectrun-engine.exe"}
RETIRED = re.compile(r"\.pdfconcat-retired-(program|engine)-[0-9a-f]{32}")
LEGACY_STAGE = re.compile(r"tectrun-[0-9a-f]{32}")
REPORT = re.compile(r"^The installer retained (.+)\.$", re.MULTILINE)


def reported_paths(result):
    messages = (result.stdout + b"\n" + result.stderr).decode("utf-8", errors="replace")
    messages = messages.translate(str.maketrans("", "", "\u2068\u2069\ufeff")).replace("\r\n", "\n")
    return tuple(dict.fromkeys(Path(path) for path in REPORT.findall(messages)))


def cleanup_entries(destination, work):
    return {entry for root in (work, destination, work / "home" / "Temp") if root.is_dir()
            for entry in root.iterdir() if RETIRED.fullmatch(entry.name) or LEGACY_STAGE.fullmatch(entry.name)}


def known_cleanup_inputs(destination, work):
    executable = destination / IMAGE_NAMES["program"]
    engine = destination / ".pdfconcat-install" / "engine" / IMAGE_NAMES["engine"]
    hashes = {path.name: sha256(path) for path in (executable, engine) if path.is_file()}
    return cleanup_entries(destination, work), hashes


def remove_reported_retirement(path, destination, work, existing, hashes):
    # The current engine reports a directory. The old Windows self-removal
    # path reports its copied executable instead.
    match = RETIRED.fullmatch(path.name)
    if match:
        directory, image_name = path, IMAGE_NAMES[match[1]]
        allowed = {image_name, "retired-image.json"}
    elif path.name == IMAGE_NAMES["engine"] and LEGACY_STAGE.fullmatch(path.parent.name):
        directory, image_name = path.parent, path.name
        allowed = {image_name}
    else:
        raise ValueError(f"Tectrun reported an unresolved stage or unexpected retirement: {path}.")

    if directory.parent not in (destination, work) or directory in existing:
        raise ValueError(f"Tectrun reported a pre-existing retirement or one outside the smoke workspace: {path}.")
    try:
        metadata = directory.lstat()
    except FileNotFoundError:
        return
    if not stat.S_ISDIR(metadata.st_mode) or is_reparse_point(metadata) or directory.resolve() != directory:
        raise ValueError(f"Tectrun reported an unsafe smoke retirement directory: {directory}.")

    entries = {entry.name: entry for entry in directory.iterdir()}
    if image_name not in entries or not entries.keys() <= allowed:
        raise ValueError(f"Unexpected files in the smoke retirement directory: {directory}.")
    for entry in entries.values():
        metadata = entry.lstat()
        if not stat.S_ISREG(metadata.st_mode) or is_reparse_point(metadata):
            raise ValueError(f"Unexpected file type in the smoke retirement directory: {entry}.")
    if sha256(entries[image_name]) != hashes.get(image_name):
        raise ValueError(f"The retired image differs from the verified installation: {entries[image_name]}.")
    entries[image_name].unlink()
    if "retired-image.json" in entries:
        entries["retired-image.json"].unlink()
    directory.rmdir()
    if directory.exists():
        raise ValueError(f"The verified smoke retirement is still present: {directory}.")
    print(f"Removed the verified smoke retirement after process exit: {directory}", flush=True)


def is_reparse_point(metadata):
    return bool(getattr(metadata, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT)


def windows_user_path():
    import winreg

    try:
        with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment") as key:
            return winreg.QueryValueEx(key, "Path")
    except FileNotFoundError:
        return None


def path_without_rehearsal_entries(value, work):
    remaining = []
    for entry in value.split(";"):
        path = Path(entry)
        if not (path.is_absolute() and path.is_relative_to(work) and ".." not in path.relative_to(work).parts):
            remaining.append(entry)
    return ";".join(remaining)


def restore_failed_windows_path(baseline, work):
    import winreg

    current = windows_user_path()
    if current == baseline:
        return False
    expected = baseline[0] if baseline else ""
    expected_kind = baseline[1] if baseline else winreg.REG_EXPAND_SZ
    if (current is None or current[1] != expected_kind or not isinstance(current[0], str)
            or path_without_rehearsal_entries(current[0], work) != expected or current[0] == expected):
        raise ValueError("The Windows user PATH contains changes outside the rehearsal workspace.")
    access = winreg.KEY_QUERY_VALUE | winreg.KEY_SET_VALUE
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, "Environment", access=access) as key:
        if winreg.QueryValueEx(key, "Path") != current:
            raise ValueError("The Windows user PATH changed before recovery.")
        if baseline is None:
            winreg.DeleteValue(key, "Path")
        else:
            winreg.SetValueEx(key, "Path", 0, baseline[1], baseline[0])
    if windows_user_path() != baseline:
        raise ValueError("Windows user PATH did not return to its saved value and registry type.")
    return True


@contextmanager
def restore_path_on_failure(work, *, windows):
    baseline = windows_user_path() if windows else None
    try:
        yield
    except BaseException:
        if windows:
            try:
                if restore_failed_windows_path(baseline, work):
                    print("Restored the disposable Windows user PATH after the transition failed.", file=sys.stderr)
            except (OSError, ValueError) as error:
                print(f"Windows transition PATH cleanup also failed: {error}", file=sys.stderr)
        raise
