# SPDX-License-Identifier: AGPL-3.0-only

import argparse
from contextlib import redirect_stdout
import hashlib
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import tectrun_smoke as smoke


class InstalledEngineUpdateTests(unittest.TestCase):
    def test_public_update_invokes_the_older_installed_engine_by_exact_tag(self):
        candidate = "v0.24.2"
        source = "c" * 40
        older_tag = "v0.0.0"
        older_source = "a" * 40
        launcher_bytes = b"qualified launcher"

        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            older = root / "older fixture"
            older.mkdir()
            (older / "release-plan.json").write_text(json.dumps({
                "product_tag": older_tag,
                "product_revision": older_source,
            }), encoding="utf-8")
            work = root / "smoke"
            work.mkdir()
            destination = work / "test tools"
            installed_engine = destination / "existing engine"
            updated_engine = destination / "updated engine"
            args = argparse.Namespace(tag=candidate, source=source, mirror=None,
                                      digest=hashlib.sha256(launcher_bytes).hexdigest(),
                                      previous_mirror=older, installed_engine_update=True)

            with (patch.object(smoke, "download", side_effect=lambda url, path: path.write_bytes(launcher_bytes)) as download,
                  patch.object(smoke, "path_state", return_value=b"original PATH"),
                  patch.object(smoke, "install", return_value=installed_engine) as install,
                  patch.object(smoke, "invoke") as invoke,
                  patch.object(smoke, "verify_installation", return_value=updated_engine) as verify,
                  patch.object(smoke, "uninstall") as uninstall,
                  redirect_stdout(io.StringIO())):
                smoke.smoke(args, work)

            self.assertEqual(download.call_args.args[0], f"{smoke.PRODUCT_URL}/{candidate}/{smoke.LAUNCHER}")
            install.assert_called_once()
            self.assertEqual(install.call_args.args[:4], (older / smoke.LAUNCHER, destination, older_tag, older_source))
            self.assertEqual(install.call_args.args[5]["PDFCONCAT_DOWNLOAD_BASE"], str(older))
            invoke.assert_called_once()
            self.assertEqual(invoke.call_args.args[:2], ([installed_engine, "update", "--version", candidate], work))
            self.assertNotIn("PDFCONCAT_DOWNLOAD_BASE", invoke.call_args.args[2])
            self.assertEqual(verify.call_args.args[:4], (destination, candidate, source, work))
            self.assertEqual(uninstall.call_args.args[:3], (updated_engine, destination, destination / "user-file.txt"))
