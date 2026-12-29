# SPDX-License-Identifier: AGPL-3.0-only

import hashlib
from pathlib import Path
import tempfile
import unittest

from release_publish import LAUNCHERS, promote, stage


TAG = "v0.24.2"
PREVIOUS = "v0.24.1"
SOURCE = "a" * 40


class Releases:
    def __init__(self, assets, draft=None):
        self.tag = TAG
        self.contents = {name: name.encode() for name in assets}
        self.digests = {name: hashlib.sha256(body).hexdigest() for name, body in self.contents.items()}
        self.latest_tag = PREVIOUS
        self.events = []
        self.draft = draft
        self.immutable = True
        self.previous_immutable = False
        self.previous_tectrun = False

    def latest(self):
        return self.latest_tag

    def latest_release(self):
        return {"id": 2, "tag_name": self.latest_tag, "prerelease": False, "immutable": self.previous_immutable}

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
        if release_id == 2:
            return [{"name": "release-plan.json", "state": "uploaded"}] if self.previous_tectrun else []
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
        for name in (*LAUNCHERS, "SOURCE.tar.gz", "release-plan.json"):
            (self.payload / name).write_bytes(name.encode())
        self.github = Releases(path.name for path in self.payload.iterdir())

    def stage(self, fixture="42", previous=PREVIOUS):
        return stage(self.github, TAG, SOURCE, self.notes, self.payload, previous, fixture)

    def promote(self, release, unix=TAG, windows=TAG, update=None):
        if update is None:
            update = f"{TAG}/{SOURCE}/{release[2]['install.sh']}"
        release_id, previous, digests, _ = release
        promote(self.github, TAG, SOURCE, release_id, previous, digests, unix, windows, update)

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

    def test_cutover_holds_latest_without_matching_installed_engine_update(self):
        release = self.stage()
        for evidence in ("", f"{PREVIOUS}/{SOURCE}/{release[2]['install.sh']}",
                         f"{TAG}/{'b' * 40}/{release[2]['install.sh']}",
                         f"{TAG}/{SOURCE}/{'b' * 64}"):
            with self.subTest(evidence=evidence), self.assertRaisesRegex(ValueError, "update evidence must match"):
                self.promote(release, update=evidence)
            self.assertEqual(self.github.latest(), PREVIOUS)
        self.assertNotIn("promote", self.github.events)
        self.promote(release)
        self.assertEqual(self.github.latest(), TAG)

    def test_cutover_requires_verified_fixture_before_creating_or_publishing_a_draft(self):
        for draft, fixture in ((None, ""), (True, ""), (True, "unverified")):
            with self.subTest(draft=draft, fixture=fixture):
                self.github.draft = draft
                with self.assertRaisesRegex(ValueError, "fixture is required before staging"):
                    self.stage(fixture=fixture)
                self.assertEqual(self.github.events, [])
                self.assertEqual(self.github.latest(), PREVIOUS)
        release = self.stage()
        self.assertTrue(release[3])
        self.assertIn("publish", self.github.events)

    def test_later_release_with_immutable_tectrun_latest_needs_the_two_fresh_smokes(self):
        self.github.previous_immutable = True
        self.github.previous_tectrun = True
        release = self.stage(fixture="")
        self.assertFalse(release[3])
        self.promote(release, update="")
        self.assertEqual(self.github.latest(), TAG)

    def test_immutable_legacy_latest_still_requires_the_cutover_rehearsal(self):
        self.github.previous_immutable = True
        with self.assertRaisesRegex(ValueError, "update evidence must match"):
            self.promote(self.stage(), update="")
        self.assertEqual(self.github.latest(), PREVIOUS)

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

    def test_staging_refuses_latest_change_after_preflight(self):
        self.github.latest_tag = "v0.24.0"
        with self.assertRaisesRegex(ValueError, "Latest unexpectedly changed"):
            self.stage()
        self.assertEqual(self.github.events, [])
