# SPDX-License-Identifier: AGPL-3.0-only

import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from release_publish import LAUNCHERS, prepare_transition, promote, stage
from tectrun_compatible_fixture import fixture_receipt
from tectrun_release import BUILDER_EVIDENCE


TAG = "v0.24.3"
PREVIOUS = "v0.24.2"
SOURCE = "a" * 40
PRIOR_SOURCE = "b" * 40
FORMATS = {PREVIOUS: "tectrun-plan-1", TAG: "tectrun-plan-2"}


def plan(tag):
    return {"product_tag": tag, "product_revision": SOURCE if tag == TAG else PRIOR_SOURCE,
            "format": FORMATS[tag], "tectrun_version": "0.5.0" if tag == TAG else "0.4.1"}


def engine_name(tag, system):
    suffix = ".exe" if system == "windows" else ""
    return f"tectrun-engine-{plan(tag)['tectrun_version']}-{system}-x86_64{suffix}"


PLATFORMS = {"linux": "install.sh", "windows": "install.ps1"}
OUTCOMES = {
    "cutover": ["old-update-refused", "saved-installer-cutover", "offline-uninstall-reinstall",
                "data-preserved", "path-restored", "shared-directory-preserved"],
    "compatible": ["installed-engine-update", "offline-uninstall", "data-preserved",
                   "path-restored", "shared-directory-preserved"],
}


class Releases:
    def __init__(self, assets, draft=None):
        self.tag = TAG
        self.contents = {path.name: path.read_bytes() for path in assets}
        self.digests = {name: hashlib.sha256(body).hexdigest() for name, body in self.contents.items()}
        self.latest_tag = PREVIOUS
        self.events = []
        self.draft = draft
        self.immutable = True

    def latest(self):
        return self.latest_tag

    def latest_release(self):
        return {"tag_name": self.latest_tag}

    def verify_tag(self, tag, source):
        if (tag, source) != (self.tag, SOURCE):
            raise ValueError("Remote tag moved")

    def get(self, release_id):
        return {"id": release_id, "tag_name": self.tag, "draft": self.draft,
                "immutable": self.immutable and not self.draft, "prerelease": False}

    def by_tag(self, tag):
        return None if self.draft is None else self.get(1)

    def create_draft(self, tag, source, notes, files):
        self.events.append("draft")
        self.draft = True
        return self.by_tag(tag)

    def publish(self, release_id):
        self.events.append("publish")
        self.draft = False

    def promote(self, release_id):
        self.events.append("promote")
        self.latest_tag = self.tag

    def assets(self, release_id):
        self.events.append("inventory")
        return [{"name": name, "digest": f"sha256:{digest}", "state": "uploaded"}
                for name, digest in self.digests.items()]

    def download_asset(self, asset, path):
        self.events.append("download")
        path.write_bytes(self.contents[asset["name"]])

    def release_attestation(self, tag):
        self.events.append("attest")
        return {"predicate": {"tag": tag, "databaseId": "1"},
                "subject": [{"name": name, "digest": {"sha256": digest}}
                            for name, digest in self.digests.items()]}

    def latest_launcher(self, tag, name, path):
        if self.latest_tag != tag:
            raise ValueError("Latest launcher routes to the wrong release")
        self.events.append(name)
        path.write_bytes(self.contents[name])


class ReleaseGateTests(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.payload = Path(work.name, "assets")
        self.payload.mkdir()
        self.notes = Path(work.name, "notes")
        self.qualified = Path(work.name, "qualified")
        self.fixture = Path(work.name, "fixture")
        builder = self.qualified / BUILDER_EVIDENCE
        builder.parent.mkdir(parents=True)
        builder.write_text("{}", encoding="utf-8")
        for name in (*LAUNCHERS, "SOURCE.tar.gz", *(engine_name(TAG, system) for system in PLATFORMS)):
            (self.payload / name).write_bytes(name.encode())
        (self.payload / "release-plan.json").write_text(json.dumps(plan(TAG)), encoding="utf-8")
        self.github = Releases(self.payload.iterdir())
        self.prior_plan = plan(PREVIOUS)
        self.prior_digests = {name: hashlib.sha256(("prior:" + name).encode()).hexdigest()
                              for name in (*LAUNCHERS, "release-plan.json",
                                           *(engine_name(PREVIOUS, system) for system in PLATFORMS))}
        mock = patch("release_publish.previous_plan", side_effect=lambda *_: (self.prior_plan, self.prior_digests))
        mock.start()
        self.addCleanup(mock.stop)
        fixture = {"tag": PREVIOUS, "source": PRIOR_SOURCE, "format": "tectrun-plan-2",
                   "plan_sha256": "d" * 64,
                   "platforms": {system: {"launcher_sha256": "c" * 64,
                                         "engine_sha256": self.github.digests[engine_name(TAG, system)]}
                                 for system in PLATFORMS}}
        receipt = {"release": fixture, "digests": {}}
        build = patch("release_publish.build_fixture", return_value=receipt)
        inspect = patch("release_publish.fixture_receipt", return_value=receipt)
        self.build_fixture = build.start()
        self.inspect_fixture = inspect.start()
        self.addCleanup(build.stop)
        self.addCleanup(inspect.stop)

    def preflight(self):
        return prepare_transition(self.github, TAG, SOURCE, self.payload, self.qualified, self.fixture)

    def stage(self, preflight=None):
        if preflight is None:
            preflight = self.preflight()
        return stage(self.github, TAG, SOURCE, self.notes, self.payload, preflight, self.fixture)

    def report(self, release, system, fixture=False):
        launcher = PLATFORMS[system]
        route = "compatible" if fixture or self.prior_plan["format"] == "tectrun-plan-2" else "cutover"
        return {
            "route": route, "previous_origin": "mirror" if fixture else "release",
            "transport": "public-github",
            "system": system, "arch": "x86_64",
            "previous_tag": PREVIOUS, "previous_source": PRIOR_SOURCE,
            "previous_format": "tectrun-plan-2" if fixture else self.prior_plan["format"],
            "previous_launcher_sha256": "c" * 64 if fixture else self.prior_digests[launcher],
            "previous_engine_sha256": release[2][engine_name(TAG, system)] if fixture else self.prior_digests[engine_name(PREVIOUS, system)],
            "previous_plan_sha256": "d" * 64 if fixture else self.prior_digests["release-plan.json"],
            "candidate_tag": TAG, "candidate_source": SOURCE, "candidate_format": "tectrun-plan-2",
            "candidate_launcher_sha256": release[2][launcher],
            "candidate_engine_sha256": release[2][engine_name(TAG, system)],
            "candidate_plan_sha256": release[2]["release-plan.json"],
            "outcomes": OUTCOMES[route],
        }

    def promote(self, release, unix=TAG, windows=TAG, *, reports=None, fixture_reports=None):
        release_id, previous, digests, transition = release
        if reports is None:
            reports = tuple(self.report(release, system) for system in PLATFORMS) if transition else (None, None)
        fixture = None
        if transition and transition["route"] == "cutover":
            fixture = {"tag": PREVIOUS, "source": PRIOR_SOURCE, "format": "tectrun-plan-2",
                       "plan_sha256": "d" * 64,
                       "platforms": {system: {"launcher_sha256": "c" * 64,
                                             "engine_sha256": digests[engine_name(TAG, system)]}
                                     for system in PLATFORMS}}
            if fixture_reports is None:
                fixture_reports = tuple(self.report(release, system, fixture=True) for system in PLATFORMS)
        promote(self.github, TAG, SOURCE, release_id, previous, digests, unix, windows, transition,
                *reports, fixture, *(fixture_reports or (None, None)))

    def test_require_exact_public_smoke_and_verify_latest(self):
        release = self.stage()
        self.assertEqual(self.github.latest(), PREVIOUS)
        events = self.github.events
        self.assertLess(events.index("download"), events.index("publish"))
        self.assertLess(events.index("publish"), events.index("attest"))
        self.assertEqual(events.count("download"), 2 * len(self.github.digests))
        for unix, windows in (("", TAG), (TAG, ""), (TAG, PREVIOUS)):
            with self.subTest(unix=unix, windows=windows), self.assertRaisesRegex(ValueError, "must explicitly pass"):
                self.promote(release, unix, windows)
        self.assertNotIn("promote", events)
        self.promote(release)
        self.assertEqual(self.github.latest(), TAG)
        self.assertEqual(events[-5:], ["promote", *LAUNCHERS])

    def test_holds_latest_without_matching_cutover_evidence_on_both_platforms(self):
        release = self.stage()
        valid = [self.report(release, system) for system in PLATFORMS]
        wrong = {"previous_tag": "v0.23.0", "previous_source": SOURCE, "previous_format": "tectrun-plan-2",
                 "previous_engine_sha256": "e" * 64, "candidate_tag": PREVIOUS, "candidate_source": PRIOR_SOURCE,
                 "candidate_launcher_sha256": "e" * 64, "candidate_engine_sha256": "e" * 64,
                 "candidate_plan_sha256": "e" * 64, "arch": "aarch64", "route": "compatible",
                 "outcomes": ["saved-installer-cutover"], "transport": "controlled-https"}
        for index, system in enumerate(PLATFORMS):
            for evidence in (None, *(dict(valid[index], **{field: value}) for field, value in wrong.items())):
                reports = valid.copy()
                reports[index] = evidence
                with self.subTest(system=system, evidence=evidence), self.assertRaisesRegex(
                        ValueError, f"{system} cutover evidence must match"):
                    self.promote(release, reports=reports)
                self.assertEqual(self.github.latest(), PREVIOUS)
        self.assertNotIn("promote", self.github.events)
        self.promote(release)

    def test_cutover_needs_separate_compatible_evidence(self):
        release = self.stage()
        linux = self.report(release, "linux", fixture=True)
        for evidence in (None, self.report(release, "windows")):
            with self.subTest(evidence=evidence), self.assertRaisesRegex(ValueError, "windows compatible evidence must match"):
                self.promote(release, fixture_reports=(linux, evidence))
        self.assertEqual(self.github.latest(), PREVIOUS)

    def test_compatible_release_rejects_cutover_and_mirror_evidence(self):
        self.prior_plan["format"] = "tectrun-plan-2"
        release = self.stage()
        self.assertEqual(release[3]["route"], "compatible")
        linux, windows = [self.report(release, system) for system in PLATFORMS]
        for extra in ({"route": "cutover"}, {"previous_origin": "mirror"}):
            with self.subTest(extra=extra), self.assertRaisesRegex(ValueError, "linux compatible evidence must match"):
                self.promote(release, reports=(dict(linux, **extra), windows))
        self.promote(release)

    def test_unsupported_previous_plan_stops_before_publication(self):
        self.prior_plan["format"] = "unknown"
        with self.assertRaisesRegex(ValueError, "Unsupported previous Tectrun plan format"):
            self.stage()
        self.assertNotIn("draft", self.github.events)

    def test_preflight_refuses_a_failed_or_wrong_compatible_fixture(self):
        fixture = self.build_fixture.return_value
        self.build_fixture.side_effect = ValueError("fixture builder failed")
        with self.assertRaisesRegex(ValueError, "fixture builder failed"):
            self.preflight()
        self.build_fixture.side_effect = None
        self.build_fixture.return_value = dict(fixture, release=dict(fixture["release"], source="c" * 40))
        with self.assertRaisesRegex(ValueError, "must preserve the previous product identity"):
            self.preflight()
        self.assertEqual(self.github.events, [])

    def test_stage_refuses_changed_route_fixture_or_candidate_before_creating_draft(self):
        preflight = self.preflight()
        wrong_route = dict(preflight["transition"], route="compatible")
        with self.assertRaisesRegex(ValueError, "route conflicts"):
            self.stage(dict(preflight, transition=wrong_route))
        receipt = self.inspect_fixture.return_value
        self.inspect_fixture.return_value = dict(receipt, digests={"quick-install.ps1": "e" * 64})
        with self.assertRaisesRegex(ValueError, "fixture differs"):
            self.stage(preflight)
        (self.payload / "install.sh").write_bytes(b"changed")
        with self.assertRaisesRegex(ValueError, "candidate differs"):
            self.stage(preflight)
        self.assertEqual(self.github.events, [])

    def test_stage_rejects_retained_members_outside_platform_evidence(self):
        self.fixture.mkdir()
        arm_engine = "tectrun-engine-0.5.0-linux-aarch64"
        engines = (*(engine_name(TAG, system) for system in PLATFORMS), arm_engine)
        for name in (*LAUNCHERS, *engines):
            (self.fixture / name).write_bytes(name.encode())
        fixture_plan = plan(PREVIOUS)
        fixture_plan.update(
            format="tectrun-plan-2", tectrun_version="0.5.0", tectrun_revision="a" * 40, targets=[],
            engines=[
                {"os": system, "arch": arch, "sha256": hashlib.sha256(name.encode()).hexdigest(), "size": len(name)}
                for name, (system, arch) in zip(engines, (("linux", "x86_64"), ("windows", "x86_64"), ("linux", "aarch64")))
            ],
        )
        (self.fixture / "release-plan.json").write_text(json.dumps(fixture_plan), encoding="utf-8")
        self.build_fixture.return_value = fixture_receipt(PREVIOUS, self.fixture)
        self.inspect_fixture.side_effect = fixture_receipt
        preflight = self.preflight()
        for name, message in ((arm_engine, "asset differs from the verified plan"),
                              ("quick-install.ps1", "fixture differs from the verified prepublication inputs")):
            with self.subTest(asset=name):
                (self.fixture / name).write_bytes(b"changed")
                with self.assertRaisesRegex(ValueError, message):
                    self.stage(preflight)
                (self.fixture / name).write_bytes(name.encode())
        (self.fixture / "unexpected.txt").write_text("extra", encoding="utf-8")
        with self.assertRaisesRegex(ValueError, "unexpected file inventory"):
            self.stage(preflight)
        self.assertEqual(self.github.events, [])

    def test_already_promoted_retry_only_verifies_latest_routes(self):
        self.github.draft = False
        self.github.latest_tag = TAG
        self.promote(self.stage())
        self.assertNotIn("promote", self.github.events)
        self.assertEqual(self.github.events[-4:], list(LAUNCHERS))

    def test_resume_complete_draft_and_public_candidate(self):
        self.github.draft = True
        release = self.stage()
        self.assertNotIn("draft", self.github.events)
        self.assertEqual(self.github.events.count("publish"), 1)
        self.assertEqual(self.stage(), release)
        self.assertEqual(self.github.events.count("publish"), 1)
        self.assertEqual(self.github.latest(), PREVIOUS)

    def test_refuse_incomplete_draft_and_incorrect_download(self):
        self.github.draft = True
        prior_digest = self.github.digests.pop("install.ps1")
        with self.assertRaisesRegex(ValueError, "inventory or asset hashes"):
            self.stage()
        self.github.digests["install.ps1"] = prior_digest
        self.github.contents["install.ps1"] = b"different bytes"
        with self.assertRaisesRegex(ValueError, "Downloaded release asset differs"):
            self.stage()
        self.assertNotIn("publish", self.github.events)

    def test_refuse_unavailable_verification_or_mutable_release(self):
        self.github.draft = False
        self.github.immutable = False
        with self.assertRaisesRegex(ValueError, "not public and immutable"):
            self.stage()
        self.github.immutable = True
        self.github.release_attestation = lambda tag: {"predicate": {"tag": tag, "databaseId": "1"}, "subject": []}
        with self.assertRaisesRegex(ValueError, "attestation asset set differs"):
            self.stage()
        self.assertNotIn("promote", self.github.events)

    def test_refuse_an_older_retry_or_a_latest_change_during_smoke(self):
        release = self.stage()
        self.github.latest_tag = "v0.25.0"
        with self.assertRaisesRegex(ValueError, "Refusing to retry older"):
            self.stage()
        with self.assertRaisesRegex(ValueError, "Latest unexpectedly changed"):
            self.promote(release)
        self.assertNotIn("promote", self.github.events)
