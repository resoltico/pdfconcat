# SPDX-License-Identifier: AGPL-3.0-only

from contextlib import ExitStack, nullcontext
import hashlib
import io
from pathlib import Path
import subprocess
import sys
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import tectrun_smoke as smoke
import tectrun_smoke_cleanup as cleanup
import tectrun_smoke_rehearsal as rehearsal
from tectrun_smoke_cleanup import path_without_rehearsal_entries, remove_reported_retirement, reported_paths


class WindowsCleanupTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name).resolve()
        self.work = self.root / "work"
        self.destination = self.work / "tools"
        engine = self.destination / ".pdfconcat-install" / "engine" / "tectrun-engine.exe"
        engine.parent.mkdir(parents=True)
        self.image = b"verified retired engine"
        engine.write_bytes(self.image)
        self.hashes = {engine.name: hashlib.sha256(self.image).hexdigest()}
        self.retired_name = ".pdfconcat-retired-engine-" + "0" * 32

    def result(self, path=None):
        output = f"The installer retained \u2068{path}\u2069.\r\n".encode() if path else b""
        return subprocess.CompletedProcess(["installer"], 0, stdout=b"", stderr=output)

    def test_removes_reported_verified_private_retirements_after_exit(self):
        legacy = self.work / ("tectrun-" + "1" * 32) / "tectrun-engine.exe"
        retired = self.destination / self.retired_name / "tectrun-engine.exe"
        for image, use_receipt in ((retired, True), (legacy, False)):
            with self.subTest(path=image):
                def finish(*args, **kwargs):
                    image.parent.mkdir()
                    image.write_bytes(self.image)
                    if use_receipt:
                        (image.parent / "retired-image.json").write_text("{}", encoding="ascii")
                    return self.result(image.parent if use_receipt else image)

                with (patch.object(smoke, "WINDOWS", True),
                      patch.object(smoke, "invoke", side_effect=finish),
                      patch("builtins.print")):
                    smoke.invoke_mutation(["installer"], self.destination, self.work, {}, check=False)
                self.assertFalse(image.parent.exists())

    def test_normalizes_reported_output_and_deduplicates(self):
        path = self.work / self.retired_name
        result = self.result(path)
        result.stdout = b"\xef\xbb\xbf" + result.stderr
        self.assertEqual(reported_paths(result), (path,))

    def test_preserves_unexpected_content_and_preexisting_or_external_paths(self):
        outside = self.root / self.retired_name
        outside.mkdir()
        (outside / "tectrun-engine.exe").write_bytes(self.image)
        with self.assertRaisesRegex(ValueError, "outside the smoke workspace"):
            remove_reported_retirement(outside, self.destination, self.work, set(), self.hashes)
        self.assertTrue(outside.is_dir())

        retirement = self.work / self.retired_name
        retirement.mkdir()
        engine = retirement / "tectrun-engine.exe"
        engine.write_bytes(self.image)
        with self.assertRaisesRegex(ValueError, "pre-existing retirement"):
            remove_reported_retirement(retirement, self.destination, self.work, {retirement}, self.hashes)
        user_file = retirement / "user-file.txt"
        user_file.write_text("keep me", encoding="ascii")
        with self.assertRaisesRegex(ValueError, "Unexpected files"):
            remove_reported_retirement(retirement, self.destination, self.work, set(), self.hashes)
        self.assertTrue(engine.is_file())
        self.assertEqual(user_file.read_bytes(), b"keep me")
        user_file.unlink()
        engine.write_bytes(b"copy with different content")
        with self.assertRaisesRegex(ValueError, "differs from the verified installation"):
            remove_reported_retirement(retirement, self.destination, self.work, set(), self.hashes)
        self.assertTrue(engine.is_file())

    def test_refuses_unreported_and_unresolved_stage(self):
        stage = self.work / ("tectrun-" + "1" * 32)
        stage.mkdir()
        for result, message in ((self.result(), "unreported smoke stage"),
                                (self.result(stage), "unresolved stage")):
            with self.subTest(message=message):
                with (patch.object(smoke, "WINDOWS", True),
                      patch.object(smoke, "known_cleanup_inputs", return_value=(set(), self.hashes)),
                      patch.object(smoke, "invoke", return_value=result),
                      self.assertRaisesRegex(ValueError, message)):
                    smoke.invoke_mutation(["installer"], self.destination, self.work, {}, check=False)
                self.assertTrue(stage.is_dir())

    def test_only_drops_entries_inside_the_disposable_workspace(self):
        baseline = str(self.root / "user tools")
        escaped = str(self.work / ".." / "outside")
        current = ";".join((baseline, str(self.destination), escaped))
        self.assertEqual(path_without_rehearsal_entries(current, self.work), f"{baseline};{escaped}")

    def test_transition_preserves_the_original_error_if_path_cleanup_fails(self):
        failure = ValueError("the transition failed")
        with (patch.object(cleanup, "windows_user_path", return_value=("baseline", 2)),
              patch.object(cleanup, "restore_failed_windows_path", side_effect=ValueError("unexpected PATH")) as restore,
              patch.object(cleanup.sys, "stderr", new_callable=io.StringIO) as diagnostics,
              self.assertRaises(ValueError) as raised):
            with cleanup.restore_path_on_failure(self.work, windows=True):
                raise failure
        self.assertIs(raised.exception, failure)
        restore.assert_called_once_with(("baseline", 2), self.work)
        self.assertIn("PATH cleanup also failed: unexpected PATH", diagnostics.getvalue())

    def test_public_and_controlled_entries_recover_the_owned_path_once(self):
        baseline = (str(self.root / "user tools"), 2)
        previous = SimpleNamespace(
            tag="v0.24.2", source="previous", format="tectrun-plan-2", archive_sha256="previous archive",
            tectrun_revision="builder", engine_sha256="engine", launcher=self.root / "install.ps1",
        )
        candidate = SimpleNamespace(
            tag="v0.24.3", source="candidate", format="tectrun-plan-2", tectrun_version="0.5.0",
            tectrun_revision="builder", engine_sha256="engine", launcher=self.root / "install.ps1",
            archive=self.root / "pdfconcat_windows_arm64.zip",
        )
        scenarios = [("public", None), ("controlled", None), ("public", "unrelated entry"),
                     ("public", "registry type"), ("public", "before recovery write")]
        for transport, concurrent_edit in scenarios:
            with self.subTest(transport=transport, concurrent_edit=concurrent_edit):
                current = baseline
                reads = []
                writes = []
                failure = RuntimeError("failure after the previous installation")

                def read_path():
                    reads.append(current)
                    return current

                def write_path(key, name, reserved, kind, value):
                    nonlocal current
                    current = (value, kind)
                    writes.append(current)

                def install(release, destination, work, env, managed_path):
                    nonlocal current
                    self.assertTrue(managed_path)
                    self.assertEqual(reads, [baseline])
                    current = (f"{destination};{baseline[0]}", baseline[1])
                    return destination / "installed-engine"

                def fail_before_update(*args):
                    nonlocal current
                    if concurrent_edit == "unrelated entry":
                        current = (f"{current[0]};{self.root / 'unrelated'}", current[1])
                    elif concurrent_edit == "registry type":
                        current = (current[0], 1)
                    raise failure

                def query_path(key, name):
                    nonlocal current
                    if concurrent_edit == "before recovery write":
                        current = (f"{current[0]};{self.root / 'unrelated'}", current[1])
                    return current

                registry = SimpleNamespace(
                    HKEY_CURRENT_USER=1, KEY_QUERY_VALUE=1, KEY_SET_VALUE=2,
                    OpenKey=lambda *args, **kwargs: nullcontext(object()), QueryValueEx=query_path, SetValueEx=write_path,
                )
                evidence = self.root / "evidence"
                with ExitStack() as stack:
                    stack.enter_context(patch.dict(sys.modules, {"winreg": registry}))
                    stack.enter_context(patch.object(cleanup, "windows_user_path", side_effect=read_path))
                    stack.enter_context(patch.object(cleanup.sys, "stderr", new_callable=io.StringIO))
                    stack.enter_context(patch.object(smoke, "WINDOWS", True))
                    stack.enter_context(patch.object(smoke, "isolated_env", return_value={}))
                    stack.enter_context(patch.object(smoke, "path_state", side_effect=lambda *args: current[0]))
                    stack.enter_context(patch.object(smoke, "install", side_effect=install))
                    stack.enter_context(patch.object(smoke, "seed_product_data", side_effect=fail_before_update))
                    update = stack.enter_context(patch.object(smoke, "invoke_mutation"))
                    with self.assertRaises(RuntimeError) as raised:
                        if transport == "public":
                            with patch.object(smoke, "collect_release", side_effect=[candidate, previous]):
                                args = SimpleNamespace(
                                    tag=candidate.tag, source=candidate.source, route="compatible", mirror=None,
                                    digest="launcher", candidate_plan_digest="plan",
                                    previous_release=previous.tag, previous_mirror=None, evidence=evidence,
                                )
                                smoke.smoke(args, self.work)
                        else:
                            with (patch.object(rehearsal, "WINDOWS", True),
                                  patch.object(rehearsal, "release_target", return_value=("windows", "aarch64")),
                                  patch.object(rehearsal, "serve_fixture", return_value=nullcontext([])),
                                  patch.object(rehearsal, "require_negative_controls"),
                                  patch.object(rehearsal, "isolated_env", return_value={})):
                                rehearsal.rehearsal(candidate, previous, previous, evidence, (None, None), {},
                                                    selected_route="compatible")
                self.assertIs(raised.exception, failure)
                self.assertFalse(evidence.exists())
                update.assert_not_called()
                if concurrent_edit:
                    self.assertEqual(writes, [])
                    if concurrent_edit == "registry type":
                        self.assertEqual(current[1], 1)
                    else:
                        self.assertTrue(current[0].endswith(f";{self.root / 'unrelated'}"))
                    self.assertEqual(len(reads), 2)
                else:
                    self.assertEqual(writes, [baseline])
                    self.assertEqual(current, baseline)
                    self.assertEqual(len(reads), 3)
