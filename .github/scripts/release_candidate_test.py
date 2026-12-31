# SPDX-License-Identifier: AGPL-3.0-only

import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from release_candidate import stable_version


ACTION_SHA = "1" * 40
PACKAGE = f"uses: resoltico/tectrun@{ACTION_SHA}\ntectrun-tag: v0.5.0\n"


def git_fixture(work, *args):
    return subprocess.check_output(["git", "-C", work, *args], text=True).strip()


def create_fixture(work):
    git_fixture(work, "init", "--quiet")
    git_fixture(work, "config", "user.name", "Release test")
    git_fixture(work, "config", "user.email", "release@example.invalid")
    git_fixture(work, "config", "commit.gpgsign", "false")
    workflow = Path(work, ".github", "workflows", "package.yml")
    helper = Path(work, ".github", "scripts", "tectrun_release.py")
    workflow.parent.mkdir(parents=True)
    helper.parent.mkdir(parents=True)
    workflow.with_name("ci.yml").write_text("name: CI\n", encoding="utf-8")
    return workflow, helper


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
                return git_fixture(work, *args)

            package, helper = create_fixture(work)
            package.write_text(PACKAGE, encoding="utf-8")
            shutil.copyfile(script.with_name("tectrun_release.py"), helper)
            Path(work, "product.txt").write_text("Tagged source", encoding="utf-8")
            git("add", ".github")
            git("add", "product.txt")
            git("commit", "-qm", "Tagged source")
            git("tag", "--no-sign", "v0.24.2")
            source = git("rev-parse", "HEAD")
            for name in ("release_candidate.py", "release_transition.py", "tectrun_smoke_release.py"):
                shutil.copyfile(script.with_name(name), helper.with_name(name))
            Path(work, "product.txt").write_text("Working copy for the reviewed workflow", encoding="utf-8")
            git("add", ".github", "product.txt")
            git("commit", "-qm", "Reviewed workflow")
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
                        [sys.executable, script, "checkout-package-source", "product"], cwd=work,
                        env=dict(package_env, SOURCE_SHA=requested, GITHUB_EVENT_NAME=event),
                        capture_output=True,
                    )
                    self.assertNotEqual(failure.returncode, 0)
                    self.assertEqual(git("rev-parse", "HEAD"), workflow)
            subprocess.run([sys.executable, script, "checkout-package-source", "pr-product"], cwd=work, check=True,
                           env=dict(package_env, SOURCE_SHA=workflow, GITHUB_EVENT_NAME="pull_request"))
            self.assertEqual(git("rev-parse", "HEAD"), workflow)
            self.assertEqual(git_fixture(Path(work, "pr-product"), "rev-parse", "HEAD"), workflow)
            subprocess.run([sys.executable, script, "checkout-package-source", "product"], cwd=work,
                           check=True, env=package_env)
            self.assertEqual(git("rev-parse", "HEAD"), workflow)
            product = Path(work, "product")
            self.assertEqual(git_fixture(product, "rev-parse", "HEAD"), source)
            self.assertEqual(git_fixture(product, "ls-files", "--others", "--exclude-standard"), "")
            self.assertEqual((product / "product.txt").read_text(encoding="utf-8"), "Tagged source")
            for name in ("release_transition.py", "tectrun_smoke_release.py"):
                self.assertFalse((product / ".github" / "scripts" / name).exists())
            self.assertEqual(helper.read_bytes(),
                             (product / ".github" / "scripts" / helper.name).read_bytes())

            bundle = product / "dist" / "tectrun"
            bundle.mkdir(parents=True)
            for name in ("install.sh", "install.ps1", "quick-install.sh", "quick-install.ps1", "release-plan.json"):
                (bundle / name).write_bytes(name.encode())
            release = {
                "tag_name": "v0.5.0", "immutable": True, "draft": False, "prerelease": False,
                "assets": [{"name": "tectrun-0.5.0-macos-aarch64", "state": "uploaded",
                            "digest": "sha256:" + "2" * 64, "size": 45}],
            }
            program = """
import json, runpy, sys
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0, str(Path(sys.argv[1]).parent))
with patch("subprocess.check_output", side_effect=[json.dumps(json.loads(sys.argv[2])),
                                                    json.dumps({"sha": sys.argv[3]})]):
    runpy.run_path(sys.argv[1], run_name="__main__")
"""
            subprocess.run([sys.executable, "-c", program, helper, json.dumps(release), ACTION_SHA],
                           cwd=product, env=dict(env, RUNNER_ARCH="ARM64"), check=True)
            evidence = json.loads((product / "dist/tectrun-qualification/builder.json").read_bytes())
            self.assertEqual((evidence["tag"], evidence["revision"]), ("v0.5.0", ACTION_SHA))
            self.assertFalse(Path(work, "dist").exists())

    def test_refuses_different_tectrun_pins_before_building_or_reusing_artifacts(self):
        script = Path(__file__).with_name("release_candidate.py").resolve()
        for mismatch in (PACKAGE.replace("v0.5.0", "v0.4.1"), PACKAGE.replace(ACTION_SHA, "3" * 40)):
            with self.subTest(mismatch=mismatch), tempfile.TemporaryDirectory() as work:
                package, _ = create_fixture(work)
                package.write_text(mismatch, encoding="utf-8")
                git_fixture(work, "add", ".github")
                git_fixture(work, "commit", "-qm", "Tagged source")
                git_fixture(work, "tag", "--no-sign", "v0.24.2")
                source = git_fixture(work, "rev-parse", "HEAD")

                package.write_text(PACKAGE, encoding="utf-8")
                git_fixture(work, "add", ".github")
                git_fixture(work, "commit", "-qm", "Reviewed workflow")
                workflow = git_fixture(work, "rev-parse", "HEAD")
                git_fixture(work, "update-ref", "refs/remotes/origin/main", workflow)
                output = Path(work, "output")
                env = dict(os.environ, TAG="v0.24.2", WORKFLOW_SHA=workflow, SOURCE_SHA=source,
                           GITHUB_EVENT_NAME="workflow_dispatch", GITHUB_SHA=workflow,
                           GITHUB_OUTPUT=str(output), GITHUB_STEP_SUMMARY=str(Path(work, "summary")))
                for args in ([], ["checkout-package-source", "product"]):
                    result = subprocess.run([sys.executable, script, *args], cwd=work, env=env,
                                            capture_output=True, text=True)
                    self.assertNotEqual(result.returncode, 0)
                    self.assertIn("require matching Tectrun pins", result.stderr)
                    self.assertEqual(git_fixture(work, "rev-parse", "HEAD"), workflow)
                    self.assertFalse(output.exists())
                    self.assertFalse(Path(work, "product").exists())

    def test_retained_run_compares_complete_reviewed_scripts_tree(self):
        script = Path(__file__).with_name("release_candidate.py").resolve()
        with tempfile.TemporaryDirectory() as work:
            package, helper = create_fixture(work)
            package.write_text(PACKAGE, encoding="utf-8")
            helper.write_text("# Evidence helper uses release_transition.\n", encoding="utf-8")
            transition = helper.with_name("release_transition.py")
            transition.write_text("# Prior qualification logic.\n", encoding="utf-8")
            git_fixture(work, "add", ".github")
            git_fixture(work, "commit", "-qm", "Prior qualification")
            prior = git_fixture(work, "rev-parse", "HEAD")
            git_fixture(work, "commit", "--allow-empty", "-qm", "Release workflow retry")
            unchanged = git_fixture(work, "rev-parse", "HEAD")
            transition.write_text("# Changed qualification logic.\n", encoding="utf-8")
            git_fixture(work, "add", str(transition))
            git_fixture(work, "commit", "-qm", "Updated qualification")
            changed = git_fixture(work, "rev-parse", "HEAD")
            statement = ("import sys; sys.path.insert(0, sys.argv[1]); "
                         "from release_candidate import require_same_qualification; "
                         "require_same_qualification(*sys.argv[2:])")
            command = [sys.executable, "-c", statement, script.parent, prior]
            subprocess.run([*command, unchanged], cwd=work, check=True)
            result = subprocess.run([*command, changed], cwd=work, capture_output=True, text=True)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("Qualification workflows or scripts changed", result.stderr)
