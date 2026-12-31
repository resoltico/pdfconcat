# SPDX-License-Identifier: AGPL-3.0-only

import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from release_candidate import PACKAGE_WORKFLOW, package_pins
from release_publish import prepare
from tectrun_release import BUILDER_EVIDENCE, record_verified_builder


TAG = "v0.24.3"
SOURCE = "1" * 40
SMOKE = "2" * 40
REPO = "resoltico/pdfconcat"
PLAN = "release-plan.json"
LAUNCHERS = ("install.sh", "install.ps1", "quick-install.sh", "quick-install.ps1")


def digest(body):
    return hashlib.sha256(body).hexdigest()


class PrepareTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.qualified = self.root / "qualified"
        self.bundle = self.qualified / "tectrun"
        self.bundle.mkdir(parents=True)
        self.workflow = PACKAGE_WORKFLOW.read_text(encoding="utf-8")
        self.builder_tag, self.builder_revision = package_pins(self.workflow)
        self.plan = {
            "format": "tectrun-plan-2",
            "product_tag": TAG,
            "product_revision": SOURCE,
            "tectrun_version": self.builder_tag[1:],
            "tectrun_revision": self.builder_revision,
            "repository": {"owner": "resoltico", "name": "pdfconcat"},
            "targets": [],
            "engines": [],
        }
        for goos, os in (("linux", "linux"), ("darwin", "macos"), ("windows", "windows")):
            for goarch, arch in (("amd64", "x86_64"), ("arm64", "aarch64")):
                stem = f"pdfconcat_{goos}_{goarch}"
                archive = stem + (".zip" if goos == "windows" else ".tar.gz")
                body = f"{goos}/{goarch} packaged product".encode()
                (self.qualified / archive).write_bytes(body)
                (self.qualified / f"{stem}.cdx.json").write_text("{}", encoding="utf-8")
                self.plan["targets"].append({
                    "os": os, "arch": arch, "asset": archive,
                    "archive_size": len(body), "archive_sha256": digest(body),
                })
                engine = f"tectrun-engine-{self.builder_tag[1:]}-{os}-{arch}"
                if os == "windows":
                    engine += ".exe"
                body = f"{os}/{arch} engine".encode()
                (self.bundle / engine).write_bytes(body)
                self.plan["engines"].append({
                    "os": os, "arch": arch, "size": len(body), "sha256": digest(body),
                })
        (self.qualified / "SOURCE.tar.gz").write_bytes(b"packaged source")
        for launcher in LAUNCHERS:
            (self.bundle / launcher).write_bytes(launcher.encode())
        self.write_plan()
        self.release = {
            "tag_name": self.builder_tag, "immutable": True, "draft": False, "prerelease": False,
            "assets": [{
                "name": f"tectrun-{self.builder_tag[1:]}-macos-aarch64", "state": "uploaded",
                "digest": f"sha256:{'a' * 64}", "size": 45,
            }],
        }
        record_verified_builder(self.qualified, self.workflow, "ARM64", self.github)

    def github(self, route):
        return {
            f"releases/tags/{self.builder_tag}": self.release,
            f"commits/refs/tags/{self.builder_tag}": {"sha": self.builder_revision},
        }[route]

    def write_plan(self):
        (self.bundle / PLAN).write_text(json.dumps(self.plan), encoding="utf-8")

    def prepare(self, name="publish"):
        payload = self.root / name
        prepare(self.qualified, payload, REPO, TAG, SOURCE, SMOKE)
        return payload

    def test_exact_published_inventory_and_payload_bytes(self):
        payload = self.prepare()
        published = {p.name: p.read_bytes() for p in self.qualified.iterdir() if p.is_file()}
        published.update({p.name: p.read_bytes() for p in self.bundle.iterdir()})
        actual = {p.name: p.read_bytes() for p in payload.iterdir()}
        checksums = actual.pop("checksums.txt").decode().splitlines()
        expected_checksums = [f"{digest(data)}  {name}" for name, data in sorted(actual.items())]
        self.assertEqual(expected_checksums, checksums)
        self.assertEqual({"tag": TAG, "source_sha": SOURCE, "smoke_sha": SMOKE},
                         json.loads(actual.pop("release-identity.json")))
        self.assertEqual(published, actual)

    def test_refuses_stale_plan_and_identity_disagreement(self):
        for field, altered, error in (
            ("format", "tectrun-plan-1", "must use tectrun-plan-2"),
            ("product_revision", "3" * 40, "candidate identity"),
            ("tectrun_revision", "4" * 40, "reviewed release pins"),
            ("tectrun_version", "0.4.1", "reviewed release pins"),
        ):
            with self.subTest(field=field):
                original = self.plan[field]
                self.plan[field] = altered
                self.write_plan()
                with self.assertRaisesRegex(ValueError, error):
                    self.prepare()
                self.plan[field] = original

    def test_refuses_archive_size_and_digest_mismatches(self):
        archive = self.qualified / "pdfconcat_windows_arm64.zip"
        body = archive.read_bytes()
        archive.write_bytes(body + b"?")
        with self.assertRaisesRegex(ValueError, "archive size differs"):
            self.prepare("wrong-size")
        archive.write_bytes(b"?" + body[1:])
        with self.assertRaisesRegex(ValueError, "archive digest differs"):
            self.prepare("wrong-digest")

    def test_refuses_changed_bundle_bytes_independently_for_each_launcher(self):
        for name in (*LAUNCHERS, PLAN):
            with self.subTest(name=name):
                path = self.bundle / name
                body = path.read_bytes()
                path.write_bytes(body + b" ")
                with self.assertRaisesRegex(ValueError, "bundle size differs"):
                    self.prepare("changed-" + name)
                path.write_bytes(body)

    def test_refuses_unknown_bundle_asset_and_engine_digest(self):
        extra = self.bundle / "bytes-to-omit"
        extra.touch()
        with self.assertRaisesRegex(ValueError, "unexpected inventory"):
            self.prepare("unexpected-inventory")
        extra.unlink()
        path = self.bundle / f"tectrun-engine-{self.builder_tag[1:]}-windows-aarch64.exe"
        body = path.read_bytes()
        path.write_bytes(b"?" + body[1:])
        with self.assertRaisesRegex(ValueError, "engine digest differs"):
            self.prepare("changed-engine")

    def test_refuses_inconsistent_builder_evidence_or_upstream_tag(self):
        path = self.qualified / BUILDER_EVIDENCE
        evidence = json.loads(path.read_bytes())
        evidence["revision"] = "5" * 40
        path.write_text(json.dumps(evidence), encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "builder does not match the reviewed release pins"):
            self.prepare("invalid-builder")
        with self.assertRaisesRegex(ValueError, "same immutable release"):
            record_verified_builder(self.qualified, self.workflow, "ARM64",
                                    lambda route: self.release if route.startswith("releases/") else {"sha": "6" * 40})
