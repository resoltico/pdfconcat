# SPDX-License-Identifier: AGPL-3.0-only
"""Verify the Tectrun inputs that PDFConcat carries into its release."""

import json
import os
from pathlib import Path
import re
import subprocess

from release_candidate import PACKAGE_WORKFLOW, package_pins
from release_transition import PLAN_ASSET, PLAN_FORMAT, engine_asset
from tectrun_smoke_release import sha256


REPOSITORY = "resoltico/tectrun"
SIGNER_WORKFLOW = f"{REPOSITORY}/.github/workflows/release-qualification.yml"
LAUNCHERS = ("install.sh", "install.ps1", "quick-install.sh", "quick-install.ps1")
BUILDER_EVIDENCE = Path("tectrun-qualification", "builder.json")


def asset_bytes(path):
    return {"size": path.stat().st_size, "sha256": sha256(path)}


def require_bytes(path, expected, kind):
    if type(expected["size"]) is not int or expected["size"] != path.stat().st_size:
        raise ValueError(f"Tectrun {kind} size differs for {path.name}.")
    if sha256(path) != expected["sha256"]:
        raise ValueError(f"Tectrun {kind} digest differs for {path.name}.")


def verify_builder(record, pins):
    tag, revision = pins
    expected = (tag, revision, f"refs/tags/{tag}", SIGNER_WORKFLOW)
    actual = (record["tag"], record["revision"], record["source_ref"], record["signer_workflow"])
    if actual != expected:
        raise ValueError("The qualified Tectrun builder does not match the reviewed release pins.")
    # Packaging runs on macOS, where GoReleaser ad hoc signs the product executables.
    if (record["asset"] not in {f"tectrun-{tag[1:]}-macos-{arch}" for arch in ("aarch64", "x86_64")}
            or type(record["size"]) is not int or record["size"] <= 0
            or not re.fullmatch(r"[a-f0-9]{64}", record["sha256"])):
        raise ValueError("The qualified Tectrun builder has invalid asset metadata.")


def verify_plan(plan, repo, tag, source, pins, targets):
    if plan.get("format") != PLAN_FORMAT:
        raise ValueError(f"The qualified Tectrun plan must use {PLAN_FORMAT}.")
    owner, name = repo.lower().split("/")
    actual = (plan["product_tag"], plan["product_revision"], plan["tectrun_revision"],
              plan["tectrun_version"], plan["repository"])
    builder_tag, revision = pins
    if actual != (tag, source, revision, builder_tag[1:], {"owner": owner, "name": name}):
        raise ValueError("The qualified Tectrun plan does not match the candidate identity and reviewed release pins.")
    archives = {row["asset"]: row for row in plan["targets"]}
    wanted = {row["asset"]: (row["os"], row["arch"]) for row in targets}
    actual = {asset: (row["os"], row["arch"]) for asset, row in archives.items()}
    if actual != wanted or len(plan["targets"]) != len(wanted):
        raise ValueError("The Tectrun plan does not cover the configured archive targets.")
    engines = {(row["os"], row["arch"]): row for row in plan["engines"]}
    if set(engines) != set(wanted.values()) or len(plan["engines"]) != len(engines):
        raise ValueError("The Tectrun plan does not cover the configured engine targets.")
    return archives, {engine_asset(builder_tag[1:], *platform): row for platform, row in engines.items()}


def record_verified_builder(dist, workflow, runner_arch, github):
    """Run after the pinned Action verifies the publisher and bundle."""
    tag, revision = package_pins(workflow)
    source_ref = f"refs/tags/{tag}"
    release = github(f"releases/tags/{tag}")
    if (release["tag_name"] != tag or release["immutable"] is not True
            or release["draft"] or release["prerelease"] or github(f"commits/{source_ref}")["sha"] != revision):
        raise ValueError("The verified Tectrun publisher and Action must come from the same immutable release.")
    arch = {"ARM64": "aarch64", "X64": "x86_64"}[runner_arch]
    asset = f"tectrun-{tag[1:]}-macos-{arch}"
    matches = [row for row in release["assets"] if row["name"] == asset and row["state"] == "uploaded"]
    if len(matches) != 1 or not matches[0]["digest"].startswith("sha256:"):
        raise ValueError("The immutable Tectrun release must contain one verified publisher asset.")
    record = {
        "tag": tag, "revision": revision, "asset": asset,
        "sha256": matches[0]["digest"][7:], "size": matches[0]["size"],
        "signer_workflow": SIGNER_WORKFLOW, "source_ref": source_ref,
        "bundle": {name: asset_bytes(dist / "tectrun" / name) for name in (*LAUNCHERS, PLAN_ASSET)},
    }
    verify_builder(record, (tag, revision))
    path = dist / BUILDER_EVIDENCE
    path.parent.mkdir()
    path.write_text(json.dumps(record, sort_keys=True) + "\n", encoding="utf-8")


if __name__ == "__main__":
    def api(route):
        return json.loads(subprocess.check_output(["gh", "api", f"repos/{REPOSITORY}/{route}"], timeout=60))

    try:
        workflow = (Path(__file__).resolve().parents[2] / PACKAGE_WORKFLOW).read_text(encoding="utf-8")
        record_verified_builder(Path("dist"), workflow, os.environ["RUNNER_ARCH"], api)
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
