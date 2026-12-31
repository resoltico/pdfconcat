# SPDX-License-Identifier: AGPL-3.0-only
"""Rebundle the previous release's exact archives for a same-protocol update trial."""

from concurrent.futures import ThreadPoolExecutor
import json
from pathlib import Path
import shutil
import subprocess
import tempfile

from release_transition import PLAN_ASSET, engine_asset, release_identity
from tectrun_release import LAUNCHERS, REPOSITORY, SIGNER_WORKFLOW
from tectrun_smoke_release import SUFFIX, release_target, sha256


def build_fixture(gh, upstream, old_release, plan, digests, transition, builder, fixture):
    prior = transition["previous"]
    candidate = transition["candidate"]
    if transition["route"] != "cutover":
        raise ValueError("A repackaged starting point is only for the protocol cutover release.")
    if fixture.exists():
        raise ValueError("The compatible fixture output must be new.")
    tag = prior["tag"]
    archives = {row["asset"] for row in plan["targets"]}
    release_assets = {asset["name"]: asset for asset in gh.assets(old_release["id"])}
    with tempfile.TemporaryDirectory(prefix="pdfconcat-compatible-") as temp:
        inputs = Path(temp, "archives")
        inputs.mkdir()

        def fetch(name):
            path = inputs / name
            gh.download_asset(release_assets[name], path)
            if sha256(path) != digests[name]:
                raise ValueError(f"The prior PDFConcat archive differs from its release attestation: {name}.")

        with ThreadPoolExecutor(max_workers=4) as pool:
            list(pool.map(fetch, archives))

        system, arch = release_target()
        publisher = Path(temp, f"tectrun-{builder['tag'][1:]}-{system}-{arch}{SUFFIX}")
        upstream.release("verify", builder["tag"])
        upstream.release("download", builder["tag"], "--pattern", publisher.name, "--dir", temp)
        upstream.release("verify-asset", builder["tag"], publisher)
        subprocess.run(["gh", "attestation", "verify", publisher, "--repo", REPOSITORY,
                        "--signer-workflow", SIGNER_WORKFLOW, "--source-ref", builder["source_ref"],
                        "--source-digest", builder["revision"], "--deny-self-hosted-runners"],
                       timeout=120, check=True)
        publisher.chmod(0o700)
        for verb in ("build", "verify"):
            subprocess.run([publisher, verb, "--profile", "tectrun.toml", "--tag", tag,
                            "--product-revision", prior["source"], "--archives", inputs,
                            "--output", fixture], timeout=120, check=True)
        for name in archives:
            shutil.copyfile(inputs / name, fixture / name)
    receipt = fixture_receipt(tag, fixture)
    if (receipt["release"]["format"], receipt["tectrun_revision"]) != (candidate["format"], builder["revision"]):
        raise ValueError("The compatible fixture did not use the candidate protocol and pinned publisher.")
    return receipt


def fixture_receipt(tag, fixture):
    plan_path = fixture / PLAN_ASSET
    if plan_path.is_symlink() or not plan_path.is_file():
        raise ValueError("The compatible fixture has no regular release-plan file.")
    plan = json.loads(plan_path.read_bytes())
    engines = {engine_asset(plan["tectrun_version"], row["os"], row["arch"]): (row["size"], row["sha256"])
               for row in plan["engines"]}
    archives = {row["asset"]: (row["archive_size"], row["archive_sha256"]) for row in plan["targets"]}
    expected = {*LAUNCHERS, PLAN_ASSET, *engines, *archives}
    files = {path.name: path for path in fixture.iterdir()}
    if files.keys() != expected or any(path.is_symlink() or not path.is_file() for path in files.values()):
        raise ValueError("The compatible fixture has an unexpected file inventory.")

    digests = {name: sha256(path) for name, path in files.items()}
    for name, (size, digest) in (engines | archives).items():
        if (files[name].stat().st_size, digests[name]) != (size, digest):
            raise ValueError(f"The compatible fixture asset differs from the verified plan: {name}.")
    return {"release": release_identity(tag, plan, digests), "digests": digests,
            "tectrun_revision": plan["tectrun_revision"]}
