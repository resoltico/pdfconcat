# SPDX-License-Identifier: AGPL-3.0-only

from pathlib import Path
import subprocess
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch

import tectrun_smoke as smoke
import tectrun_smoke_release as release
import tectrun_smoke_rehearsal as rehearsal


class InstalledEngineUpdateTests(unittest.TestCase):
    def setUp(self):
        self.candidate = SimpleNamespace(tag="v0.24.3", format="tectrun-plan-2")
        self.compatible = SimpleNamespace(tag="v0.24.2", format="tectrun-plan-2")
        self.historical = SimpleNamespace(tag="v0.24.2", format="tectrun-plan-1")
        self.work = Path("work")
        self.env = {"HOME": "user"}
        self.fixture_env = dict(self.env, PDFCONCAT_DOWNLOAD_BASE="qualified fixture")
        self.engine = Path("previous-engine")
        self.new_engine = Path("new-engine")

    def test_compatible_uses_the_installed_engine_by_exact_tag_and_no_fixture_override(self):
        with (patch.object(smoke, "start_previous", return_value=(self.engine, "before", "after", {})) as start,
              patch.object(smoke, "invoke") as invoke,
              patch.object(smoke, "install") as saved,
              patch.object(smoke, "verify_path"),
              patch.object(smoke, "verify_data"),
              patch.object(smoke, "verify_new_product_data"),
              patch.object(smoke, "verify_installation", return_value=self.new_engine),
              patch.object(smoke, "uninstall") as uninstall,
              patch.object(smoke, "exercise_shared_directory") as shared):
            outcomes = smoke.exercise_transition(self.candidate, self.compatible, "compatible",
                                                 self.work, self.env, self.fixture_env)
        self.assertEqual(start.call_args.args[-1], self.fixture_env)
        invoke.assert_called_once_with([self.engine, "update", "--version", "v0.24.3", "--language", "en"],
                                       self.work, self.env)
        saved.assert_not_called()
        uninstall.assert_called_once_with(self.new_engine, self.work / "test tools", self.work, self.env)
        shared.assert_called_once_with(self.compatible, self.candidate, "compatible",
                                       ["update", "--version", "v0.24.3", "--language", "en"],
                                       self.work, self.env, self.fixture_env)
        self.assertIn("installed-engine-update", outcomes)
        self.assertIn("shared-directory-preserved", outcomes)
        self.assertNotIn("saved-installer-cutover", outcomes)

    def test_cutover_exercises_both_saved_launcher_routes_after_old_refusal(self):
        expected = b"Could not verify the installation record. UnsupportedFormat"
        with (patch.object(smoke, "start_previous", return_value=(self.engine, "before", "after", {})),
              patch.object(smoke, "require_old_update_refusal") as refuse,
              patch.object(smoke, "old_update_refusal", return_value=expected),
              patch.object(smoke, "verify_path"),
              patch.object(smoke, "verify_data"),
              patch.object(smoke, "exercise_saved_cutover") as direct,
              patch.object(smoke, "exercise_fallback") as fallback,
              patch.object(smoke, "exercise_shared_directory") as shared):
            outcomes = smoke.exercise_transition(self.candidate, self.historical, "cutover",
                                                 self.work, self.env, self.env)
        refuse.assert_called_once_with(self.engine, self.work / "test tools",
                                       ["update", "--version", "v0.24.3", "--language", "en"], self.work, self.env,
                                       expected)
        direct.assert_called_once()
        fallback.assert_called_once()
        shared.assert_called_once()
        self.assertIn("old-update-refused", outcomes)
        self.assertNotIn("installed-engine-update", outcomes)

    def test_rejects_crossing_and_compatible_modes_switched(self):
        for previous, mode in ((self.historical, "compatible"), (self.compatible, "cutover")):
            with self.subTest(mode=mode), patch.object(smoke, "start_previous") as start:
                with self.assertRaisesRegex(ValueError, "does not match"):
                    smoke.exercise_transition(self.candidate, previous, mode, self.work, self.env, self.env)
                start.assert_not_called()

    def test_rejects_an_update_failure_unrelated_to_format(self):
        expected = b"Could not verify the installation record. UnsupportedFormat"
        result = SimpleNamespace(returncode=1, stdout=b"", stderr=b"Could not verify the installation record. TooLarge")
        with (patch.object(smoke, "invoke_mutation", return_value=result),
              patch.object(smoke, "snapshot", return_value={}),
              self.assertRaisesRegex(ValueError, "did not refuse the new release")):
            smoke.require_old_update_refusal(self.engine, self.work, ["update"], self.work, self.env, expected)

    def test_rejects_a_format_refusal_that_changes_managed_files(self):
        expected = b"Could not verify the installation record. UnsupportedFormat"
        result = SimpleNamespace(returncode=1, stdout=b"", stderr=expected + b"\n")
        with (patch.object(smoke, "invoke_mutation", return_value=result),
              patch.object(smoke, "snapshot", side_effect=[{"pdfconcat": "old"}, {"pdfconcat": "new"}]),
              self.assertRaisesRegex(ValueError, "changed managed installation files")):
            smoke.require_old_update_refusal(self.engine, self.work, ["update"], self.work, self.env, expected)

    def test_powershell_body_limit_changes_the_exact_legacy_refusal(self):
        previous = SimpleNamespace(tectrun_version="0.4.1")
        with tempfile.TemporaryDirectory() as temp, patch.object(smoke, "WINDOWS", True):
            candidate = SimpleNamespace(launcher=Path(temp) / "install.ps1")
            for body_size, reason in ((8192, b"UnsupportedFormat"), (8193, b"TooLarge")):
                with self.subTest(body_size=body_size):
                    candidate.launcher.write_bytes(b"$tectrunPlan = 'fixture'\n" + b"x" * (body_size - 1) + b"\n")
                    self.assertEqual(smoke.old_update_refusal(previous, candidate),
                                     b"Could not verify the installation record. " + reason)


class SharedDirectoryTests(unittest.TestCase):
    def test_rejects_replaced_user_plan(self):
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "user-plan.json"
            path.write_bytes(smoke.PLAN_BYTES)
            mode = path.stat().st_mode
            smoke.verify_sibling(path, mode)
            path.write_bytes(b"replaced")
            with self.assertRaisesRegex(ValueError, "changed a user plan beside"):
                smoke.verify_sibling(path, mode)


class ExactReleaseTests(unittest.TestCase):
    def test_public_transport_ignores_ambient_proxy_and_trust_overrides(self):
        original = {"https_proxy": "proxy", "NO_PROXY": "bypass", "CURL_CA_BUNDLE": "custom.pem",
                    "SSL_CERT_FILE": "custom.pem", "CURL_SSL_BACKEND": "openssl", "GH_TOKEN": "qualification-token"}
        with patch.dict(smoke.os.environ, original, clear=True):
            self.assertEqual(release.public_https_env(), {"GH_TOKEN": "qualification-token"})

    def test_controlled_trace_rejects_a_saved_launcher_as_compatible_update(self):
        prefix = "/resoltico/pdfconcat/releases/download/v0.24.3/"
        requests = [prefix + "install.sh"]
        with self.assertRaisesRegex(ValueError, "unexpected exact-tag HTTPS requests"):
            rehearsal.verify_requests(requests, prefix, ["release-plan.json"])
        rehearsal.verify_requests(requests, prefix, ["install.sh"])
        self.assertEqual(requests, [])

    def test_refuses_a_starting_release_without_an_asset_attestation(self):
        with tempfile.TemporaryDirectory() as temp:
            with (patch.object(release, "download") as download,
                  patch.object(release.subprocess, "run",
                               side_effect=[None, subprocess.CalledProcessError(1, "gh")]) as verify,
                  self.assertRaises(subprocess.CalledProcessError)):
                release.collect_release(Path(temp) / "previous", tag="v0.24.2", public=True)
            download.assert_called_once()
            self.assertEqual(verify.call_args.args[0][:4], ["gh", "release", "verify-asset", "v0.24.2"])

    def test_refuses_a_candidate_plan_whose_contents_differ_from_the_qualified_digest(self):
        with tempfile.TemporaryDirectory() as temp:
            location = Path(temp) / "candidate"

            def write_asset(url, path):
                path.write_bytes(b"candidate launcher" if path.name == release.LAUNCHER else b"altered plan")

            with (patch.object(release, "download", side_effect=write_asset),
                  self.assertRaisesRegex(ValueError, "release-plan.json differs")):
                release.collect_release(location, tag="v0.24.3", public=True,
                                        launcher_digest="388ccfb40f9af13434e05f3ba2c659c682b29b16485a09ddd08d9875aea114ed",
                                        plan_digest="a" * 64)


class WindowsRehearsalTests(unittest.TestCase):
    def setUp(self):
        self.shell = ["powershell.exe", "-NoProfile", "-NonInteractive"]
        self.curl = Path("Windows/System32/curl.exe")
        self.curl_version = "curl 8.23.0 (Windows) libcurl/8.23.0 Schannel zlib/1.3.2"
        self.url = "https://github.com/resoltico/pdfconcat/releases/download/v0.24.3/install.ps1"

    def test_windows_path_probe_preserves_an_unset_value(self):
        with (patch.object(smoke, "WINDOWS", True),
              patch.object(smoke, "powershell_command", return_value=self.shell),
              patch.object(smoke, "invoke", return_value=SimpleNamespace(stdout=b'{"path":null}\r\n')) as invoke):
            self.assertIsNone(smoke.path_state(Path("work"), {}))
        self.assertIn("@{ path =", invoke.call_args.args[0][-1])

    def test_requires_windows_guest_disconnection(self):
        for connected in ("0\n", "2\n"):
            with (self.subTest(connected=connected),
                  patch.object(rehearsal, "powershell_command", return_value=self.shell),
                  patch.object(rehearsal.subprocess, "run", return_value=SimpleNamespace(stdout=connected))):
                if connected == "0\n":
                    rehearsal.require_isolated_windows()
                else:
                    with self.assertRaisesRegex(ValueError, "Disconnect every non-loopback"):
                        rehearsal.require_isolated_windows()

    def test_records_existing_power_shell_policy_and_stock_curl(self):
        with (patch.object(rehearsal, "require_native_windows"),
              patch.object(rehearsal, "powershell_command", return_value=self.shell),
              patch.object(rehearsal, "native_curl", return_value=self.curl),
              patch.object(rehearsal.subprocess, "check_output",
                           side_effect=["RemoteSigned\n5.1.26100.10248\n", self.curl_version]) as probe):
            facts = rehearsal.windows_curl_and_policy()
        self.assertEqual(probe.call_args_list[0].args[0][:3], self.shell)
        self.assertEqual(probe.call_args_list[1].args[0], [self.curl, "-q", "--version"])
        self.assertEqual(facts, {"tls_trust": "windows-schannel-store", "system_curl": self.curl_version,
                                 "powershell_policy": "RemoteSigned", "powershell": "powershell.exe",
                                 "powershell_version": "5.1.26100.10248"})

    def test_refuses_a_restricted_account_before_using_curl(self):
        with (patch.object(rehearsal, "require_native_windows"),
              patch.object(rehearsal, "powershell_command", return_value=self.shell),
              patch.object(rehearsal.subprocess, "check_output",
                           return_value="Restricted\n5.1.26100.10248\n") as probe,
              self.assertRaisesRegex(ValueError, "Restricted blocks")):
            rehearsal.windows_curl_and_policy()
        probe.assert_called_once()

    def test_refuses_old_or_non_schannel_stock_curl(self):
        for version in ("curl 8.3.0 (Windows) libcurl/8.3.0 Schannel",
                        "curl 8.23.0 (Windows) libcurl/8.23.0 OpenSSL"):
            with (self.subTest(curl=version),
                  patch.object(rehearsal, "require_native_windows"),
                  patch.object(rehearsal, "powershell_command", return_value=self.shell),
                  patch.object(rehearsal, "native_curl", return_value=self.curl),
                  patch.object(rehearsal.subprocess, "check_output", side_effect=["RemoteSigned\n5.1\n", version]),
                  self.assertRaisesRegex(ValueError, "8.4.0 or later with Schannel")):
                rehearsal.windows_curl_and_policy()

    def test_windows_fixture_checks_hostname_with_stock_trust(self):
        requests = []

        def response(command, env, **kwargs):
            self.assertEqual(command[0], self.curl)
            self.assertNotIn("--insecure", command)
            self.assertNotIn("--cacert", command)
            self.assertNotIn("CURL_CA_BUNDLE", env)
            url = command[-1]
            if url == self.url + ".unexpected":
                requests.append(rehearsal.urlsplit(url).path)
                return SimpleNamespace(returncode=22, stderr=b"HTTP 404")
            self.assertEqual(url, self.url.replace("github.com", "127.0.0.1"))
            return SimpleNamespace(returncode=60, stderr=b"TLS name mismatch")

        with (patch.object(rehearsal, "WINDOWS", True),
              patch.object(rehearsal, "native_curl", return_value=self.curl),
              patch.object(rehearsal.subprocess, "run", side_effect=response) as probe):
            rehearsal.require_negative_controls(self.url, {}, requests)
        self.assertEqual(probe.call_count, 2)
        self.assertEqual(requests, [])

    def test_windows_fixture_reports_missing_schannel_trust(self):
        with (patch.object(rehearsal, "WINDOWS", True),
              patch.object(rehearsal, "native_curl", return_value=self.curl),
              patch.object(rehearsal.subprocess, "run",
                           return_value=SimpleNamespace(returncode=60, stderr=b"Untrusted root")),
              self.assertRaisesRegex(ValueError, "existing certificate trust.*Untrusted root")):
            rehearsal.require_negative_controls(self.url, {}, [])
