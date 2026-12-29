# SPDX-License-Identifier: AGPL-3.0-only

import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from release_candidate import stable_version


class ReleaseCandidateTests(unittest.TestCase):
    def test_stable_tag_policy(self):
        self.assertEqual(stable_version("v0.24.2"), (0, 24, 2))
        self.assertEqual(stable_version("v999999999.0.0"), (999999999, 0, 0))
        for tag in ("v0.24.2+qa", "v0.24.2-rc.1", "v01.24.2", "0.24.2", "v0.24.2\n",
                    "v1000000000.0.0", "v0.24.2/other", "v0.٢٤.2"):
            with self.subTest(tag=tag), self.assertRaises(ValueError):
                stable_version(tag)

    def test_dispatch_pins_smoke_to_reviewed_workflow_for_an_older_tag(self):
        script = Path(__file__).with_name("release_candidate.py").resolve()
        with tempfile.TemporaryDirectory() as work:
            def git(*args):
                return subprocess.check_output(["git", "-C", work, *args], text=True).strip()

            git("init", "--quiet")
            git("config", "user.name", "Release test")
            git("config", "user.email", "release@example.invalid")
            git("config", "commit.gpgsign", "false")
            git("commit", "--allow-empty", "-qm", "Tagged source")
            git("tag", "--no-sign", "v0.24.2")
            source = git("rev-parse", "HEAD")
            git("commit", "--allow-empty", "-qm", "Reviewed workflow")
            workflow = git("rev-parse", "HEAD")
            git("update-ref", "refs/remotes/origin/main", workflow)
            output, summary = Path(work, "output"), Path(work, "summary")
            env = dict(os.environ, TAG="v0.24.2", WORKFLOW_SHA=workflow,
                       GITHUB_OUTPUT=str(output), GITHUB_STEP_SUMMARY=str(summary))
            subprocess.run([sys.executable, script], cwd=work, env=env, check=True)
            self.assertEqual(dict(line.split("=", 1) for line in output.read_text().splitlines()),
                             {"tag": "v0.24.2", "sha": source, "smoke_sha": workflow})
            self.assertIn(f"`{source}` with public smoke code from `{workflow}`", summary.read_text())
            failure = subprocess.run([sys.executable, script], cwd=work,
                                     env=dict(env, WORKFLOW_SHA=source), capture_output=True, text=True)
            self.assertNotEqual(failure.returncode, 0)
            self.assertIn("checkout differs", failure.stderr)

            unrelated = git("commit-tree", "HEAD^{tree}", "-m", "Unreviewed source")
            package_env = dict(env, SOURCE_SHA=source, GITHUB_EVENT_NAME="workflow_dispatch", GITHUB_SHA=workflow)
            for requested, event in ((unrelated, "workflow_dispatch"), ("origin/main", "workflow_dispatch"),
                                     (source, "pull_request")):
                with self.subTest(requested=requested, event=event):
                    failure = subprocess.run(
                        [sys.executable, script, "checkout-package-source"], cwd=work,
                        env=dict(package_env, SOURCE_SHA=requested, GITHUB_EVENT_NAME=event),
                        capture_output=True,
                    )
                    self.assertNotEqual(failure.returncode, 0)
                    self.assertEqual(git("rev-parse", "HEAD"), workflow)
            subprocess.run([sys.executable, script, "checkout-package-source"], cwd=work, check=True,
                           env=dict(package_env, SOURCE_SHA=workflow, GITHUB_EVENT_NAME="pull_request"))
            self.assertEqual(git("rev-parse", "HEAD"), workflow)
            subprocess.run([sys.executable, script, "checkout-package-source"], cwd=work, check=True, env=package_env)
            self.assertEqual(git("rev-parse", "HEAD"), source)
