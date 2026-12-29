# SPDX-License-Identifier: AGPL-3.0-only

import argparse
from contextlib import redirect_stdout
import hashlib
import io
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import tectrun_smoke as smoke


class InstalledEngineUpdateTests(unittest.TestCase):
    def test_public_update_invokes_the_older_installed_engine_by_exact_tag(self):
        candidate = "v0.24.3"
        source = "c" * 40
        older_tag = "v0.24.2"
        older_source = "a" * 40
        launcher_bytes = b"qualified launcher"

        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            work = root / "smoke"
            work.mkdir()
            destination = work / "test tools"
            installed_engine = destination / "existing engine"
            updated_engine = destination / "updated engine"
            args = argparse.Namespace(tag=candidate, source=source, mirror=None,
                                      digest=hashlib.sha256(launcher_bytes).hexdigest(),
                                      previous_mirror=None, previous_release=older_tag)

            def download_asset(url, path):
                if path.name == "release-plan.json":
                    path.write_text(json.dumps({"product_tag": older_tag, "product_revision": older_source}))
                else:
                    path.write_bytes(launcher_bytes)

            with (patch.dict(smoke.os.environ, {"GH_TOKEN": "test token"}),
                  patch.object(smoke, "download", side_effect=download_asset) as download,
                  patch.object(smoke.subprocess, "run") as verify_asset,
                  patch.object(smoke, "path_state", return_value=b"original PATH"),
                  patch.object(smoke, "install", return_value=installed_engine) as install,
                  patch.object(smoke, "invoke") as invoke,
                  patch.object(smoke, "verify_installation", return_value=updated_engine) as verify,
                  patch.object(smoke, "uninstall") as uninstall,
                  redirect_stdout(io.StringIO())):
                smoke.smoke(args, work)

            self.assertEqual([call.args[0] for call in download.call_args_list], [
                f"{smoke.PRODUCT_URL}/{candidate}/{smoke.LAUNCHER}",
                f"{smoke.PRODUCT_URL}/{older_tag}/{smoke.LAUNCHER}",
                f"{smoke.PRODUCT_URL}/{older_tag}/release-plan.json",
            ])
            older = work / "previous"
            self.assertEqual([call.args[0] for call in verify_asset.call_args_list], [
                ["gh", "release", "verify-asset", older_tag, older / asset, "--repo", smoke.REPOSITORY]
                for asset in (smoke.LAUNCHER, "release-plan.json")
            ])
            install.assert_called_once()
            self.assertEqual(install.call_args.args[:4], (older / smoke.LAUNCHER, destination, older_tag, older_source))
            self.assertNotIn("PDFCONCAT_DOWNLOAD_BASE", install.call_args.args[5])
            invoke.assert_called_once()
            self.assertEqual(invoke.call_args.args[:2], ([installed_engine, "update", "--version", candidate], work))
            self.assertNotIn("PDFCONCAT_DOWNLOAD_BASE", invoke.call_args.args[2])
            self.assertNotIn("GH_TOKEN", invoke.call_args.args[2])
            self.assertEqual(verify.call_args.args[:4], (destination, candidate, source, work))
            self.assertEqual(uninstall.call_args.args[:3], (updated_engine, destination, destination / "user-file.txt"))

    def test_refuses_a_starting_release_without_an_asset_attestation(self):
        with tempfile.TemporaryDirectory() as temp:
            with (patch.object(smoke, "download"),
                  patch.object(smoke.subprocess, "run", side_effect=subprocess.CalledProcessError(1, "gh")),
                  self.assertRaises(subprocess.CalledProcessError)):
                smoke.previous_release("v0.24.2", Path(temp))
