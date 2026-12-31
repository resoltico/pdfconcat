# SPDX-License-Identifier: AGPL-3.0-only
"""Stage and verify one immutable candidate before its smoke-gated promotion."""

import argparse
from concurrent.futures import ThreadPoolExecutor
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import time
import tomllib
from urllib.parse import urlsplit

from release_candidate import PACKAGE_WORKFLOW, package_pins, stable_version
from release_transition import (
    PLAN_ASSET, compatible_transition, platform_identity, release_identity, route, transition_identity,
    transition_outcomes,
)
from tectrun_compatible_fixture import build_fixture, fixture_receipt
from tectrun_release import (
    BUILDER_EVIDENCE, LAUNCHERS, REPOSITORY, require_bytes,
    verify_builder, verify_plan,
)
from tectrun_smoke_release import download, sha256


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True) + "\n", encoding="utf-8")


def prepare(qualified, payload, repo, tag, source, smoke):
    workflow = Path(__file__).resolve().parents[2] / PACKAGE_WORKFLOW
    pins = package_pins(workflow.read_text(encoding="utf-8"))
    profile = tomllib.loads(Path("tectrun.toml").read_text(encoding="utf-8"))
    builder = json.loads((qualified / BUILDER_EVIDENCE).read_bytes())
    verify_builder(builder, pins)
    bundle = qualified / "tectrun"
    plan = json.loads((bundle / PLAN_ASSET).read_bytes())
    archives, engines = verify_plan(plan, repo, tag, source, pins, profile["targets"])
    expected = {*LAUNCHERS, PLAN_ASSET, *engines}
    if expected != {path.name for path in bundle.iterdir()}:
        raise ValueError("The qualified Tectrun bundle has an unexpected inventory.")
    if set(builder["bundle"]) != {*LAUNCHERS, PLAN_ASSET}:
        raise ValueError("The Tectrun qualification has an unexpected launcher or plan inventory.")

    payload.mkdir()
    for asset, row in archives.items():
        shutil.copyfile(qualified / asset, payload / asset)
        require_bytes(payload / asset, {"size": row["archive_size"], "sha256": row["archive_sha256"]}, "archive")
        sbom = asset.removesuffix(".tar.gz").removesuffix(".zip") + ".cdx.json"
        shutil.copyfile(qualified / sbom, payload / sbom)
    shutil.copyfile(qualified / "SOURCE.tar.gz", payload / "SOURCE.tar.gz")
    for asset in expected:
        shutil.copyfile(bundle / asset, payload / asset)
        metadata = engines[asset] if asset in engines else builder["bundle"][asset]
        require_bytes(payload / asset, metadata, "engine" if asset in engines else "bundle")
    write_json(payload / "release-identity.json", {"tag": tag, "source_sha": source, "smoke_sha": smoke})
    with (payload / "checksums.txt").open("w", encoding="ascii", newline="\n") as checksums:
        for path in sorted(payload.iterdir()):
            if path.name != "checksums.txt":
                print(f"{sha256(path)}  {path.name}", file=checksums)


class GitHub:
    def __init__(self, repo):
        self.repo = repo

    def release(self, *args):
        return subprocess.check_output(["gh", "release", *args, "--repo", self.repo], timeout=300)

    def api(self, path, *args):
        raw = subprocess.check_output(["gh", "api", f"repos/{self.repo}/releases{path}", *args], timeout=60)
        return json.loads(raw)

    def listed(self, path):
        pages = self.api(path + "?per_page=100", "--paginate", "--slurp")
        return [row for page in pages for row in page]

    def by_tag(self, tag):
        matches = [release for release in self.listed("") if release["tag_name"] == tag]
        if len(matches) > 1:
            raise ValueError(f"Multiple releases use {tag}. Inspect the releases before retrying.")
        return matches[0] if matches else None

    def latest(self):
        return self.latest_release()["tag_name"]

    def latest_release(self):
        return self.api("/latest")

    def verify_tag(self, tag, source):
        ref = f"refs/tags/{tag}"
        peeled = ref + "^{}"
        lines = subprocess.check_output(["git", "ls-remote", "--tags", f"https://github.com/{self.repo}.git",
                                         ref, peeled], text=True, timeout=60).splitlines()
        refs = {name: sha for sha, name in (line.split() for line in lines)}
        if refs.get(peeled, refs.get(ref)) != source:
            raise ValueError(f"Remote {tag} does not resolve to qualified source {source}.")

    def create_draft(self, tag, source, notes, files):
        self.release("create", tag, "--verify-tag", "--draft", "--latest=false", "--target", source,
                     "--notes-file", notes)
        self.release("upload", tag, *files)
        return self.by_tag(tag)

    def get(self, release_id):
        return self.api(f"/{release_id}")

    def publish(self, release_id):
        self.api(f"/{release_id}", "--method", "PATCH", "-F", "draft=false", "-f", "make_latest=false")

    def promote(self, release_id):
        self.api(f"/{release_id}", "--method", "PATCH", "-f", "make_latest=true")

    def assets(self, release_id):
        return self.listed(f"/{release_id}/assets")

    def download_asset(self, asset, path):
        with path.open("wb") as body:
            subprocess.run(["gh", "api", f"repos/{self.repo}/releases/assets/{asset['id']}",
                            "-H", "Accept: application/octet-stream"], stdout=body, check=True, timeout=120)

    def release_attestation(self, tag):
        # A newly published release may take a short time to acquire its attestation.
        for attempt in range(5):
            try:
                verified = json.loads(self.release("verify", tag, "--format", "json"))
                return verified["verificationResult"]["statement"]
            except subprocess.CalledProcessError:
                if attempt == 4:
                    raise
                time.sleep(5)

    def latest_launcher(self, tag, name, path):
        url = f"https://github.com/{self.repo}/releases/latest/download/{name}"
        redirect_url = subprocess.check_output(
            ["curl", "-q", "--proto", "=https", "--tlsv1.2", "--fail", "--silent", "--show-error",
             "--output", os.devnull, "--write-out", "%{redirect_url}", "--max-time", "30", url],
            text=True, timeout=40,
        )
        route = urlsplit(redirect_url)
        if (route.scheme, route.netloc) != ("https", "github.com") or not route.path.lower().startswith(
                f"/{self.repo.lower()}/") or route.path.split("/", 3)[-1] != f"releases/download/{tag}/{name}":
            raise ValueError(f"Latest {name} did not redirect to {tag}.")
        download(redirect_url, path)


def verify_inventory(gh, release_id, digests):
    assets = gh.assets(release_id)
    observed = {asset["name"]: asset["digest"] for asset in assets if asset["state"] == "uploaded"}
    if len(assets) != len(digests) or observed != {name: f"sha256:{digest}" for name, digest in digests.items()}:
        raise ValueError(f"Release {release_id} inventory or asset hashes differ from the qualified candidate. "
                         "Inspect the existing release before retrying. No assets were overwritten.")
    return assets


def verify_remote_bytes(gh, release_id, digests):
    assets = verify_inventory(gh, release_id, digests)
    with tempfile.TemporaryDirectory(prefix="pdfconcat-assets-") as temp, ThreadPoolExecutor(max_workers=4) as pool:
        def verify(asset):
            path = Path(temp, asset["name"])
            gh.download_asset(asset, path)
            if sha256(path) != digests[asset["name"]]:
                raise ValueError(f"Downloaded release asset differs: {asset['name']}.")

        list(pool.map(verify, assets))


def require_release(release, tag, immutable=False):
    if release["tag_name"] != tag or release["prerelease"]:
        raise ValueError(f"Release {release['id']} does not match stable tag {tag}.")
    if immutable and (release["draft"] or release.get("immutable") is not True):
        raise ValueError(f"Release {release['id']} is not public and immutable. Latest remains gated.")


def require_latest(gh, expected):
    actual = gh.latest()
    if actual != expected:
        raise ValueError(f"Latest unexpectedly changed from {expected} to {actual}.")


def previous_plan(gh, release, tag):
    require_release(release, tag, immutable=True)
    release_id = release["id"]
    statement = gh.release_attestation(tag)
    predicate = statement["predicate"]
    if (predicate["tag"], str(predicate["databaseId"])) != (tag, str(release_id)):
        raise ValueError(f"The verified release attestation does not identify prior {tag}.")
    subjects = [item for item in statement["subject"] if "name" in item]
    digests = {item["name"]: item["digest"]["sha256"] for item in subjects}
    if len(subjects) != len(digests):
        raise ValueError(f"The verified prior release {tag} has duplicate asset names.")
    assets = verify_inventory(gh, release_id, digests)
    asset = next((asset for asset in assets if asset["name"] == PLAN_ASSET), None)
    if asset is None:
        raise ValueError(f"The verified previous release {tag} has no standalone Tectrun plan.")
    with tempfile.TemporaryDirectory(prefix="pdfconcat-prior-plan-") as temp:
        path = Path(temp, PLAN_ASSET)
        gh.download_asset(asset, path)
        if sha256(path) != digests[PLAN_ASSET]:
            raise ValueError(f"The previous release plan differs from the verified asset for {tag}.")
        plan = json.loads(path.read_bytes())
    gh.verify_tag(tag, plan["product_revision"])
    return plan, digests


def prepare_transition(gh, tag, source, payload, qualified, fixture):
    latest = gh.latest_release()
    previous = latest["tag_name"]
    if stable_version(tag) < stable_version(previous):
        raise ValueError(f"Refusing to retry older {tag} while Latest is {previous}.")
    gh.verify_tag(tag, source)
    digests = {path.name: sha256(path) for path in payload.iterdir()}
    transition = None
    compatible_fixture = None
    if tag != previous:
        prior_plan, prior_digests = previous_plan(gh, latest, previous)
        plan = json.loads((payload / PLAN_ASSET).read_bytes())
        transition = transition_identity(previous, prior_plan, prior_digests, tag, plan, digests)
        require_transition(transition, previous, tag, source, digests)
        if transition["route"] == "cutover":
            builder = json.loads((qualified / BUILDER_EVIDENCE).read_bytes())
            compatible_fixture = build_fixture(gh, GitHub(REPOSITORY), latest, prior_plan, prior_digests,
                                               transition, builder, fixture)
            compatible_transition(transition, compatible_fixture["release"])
    require_latest(gh, previous)
    return {
        "tag": tag, "source": source, "previous": previous, "digests": digests,
        "transition": transition, "compatible_fixture": compatible_fixture,
    }


def require_transition(transition, previous, tag, source, digests):
    if transition is None or (
            transition["previous"]["tag"], transition["candidate"]["tag"],
            transition["candidate"]["source"], transition["candidate"]["plan_sha256"]
    ) != (previous, tag, source, digests[PLAN_ASSET]):
        raise ValueError("Transition identity must match the candidate and previous Latest.")
    if transition["route"] != route(transition["previous"]["format"], transition["candidate"]["format"]):
        raise ValueError("The transition route conflicts with the verified plan formats.")


def stage(gh, tag, source, notes, payload, preflight, fixture):
    previous = preflight["previous"]
    require_latest(gh, previous)
    gh.verify_tag(tag, source)
    files = sorted(payload.iterdir())
    digests = {path.name: sha256(path) for path in files}
    if (tag, source, digests) != (preflight["tag"], preflight["source"], preflight["digests"]):
        raise ValueError("The candidate differs from the verified prepublication inputs.")
    transition = preflight["transition"]
    if tag != previous:
        require_transition(transition, previous, tag, source, digests)
        plan = json.loads((payload / PLAN_ASSET).read_bytes())
        if release_identity(tag, plan, digests) != transition["candidate"]:
            raise ValueError("The candidate plan differs from the verified transition identity.")
        if transition["route"] == "cutover":
            compatible_fixture = preflight["compatible_fixture"]
            compatible_transition(transition, compatible_fixture["release"] if compatible_fixture else None)
            if fixture_receipt(previous, fixture) != compatible_fixture:
                raise ValueError("The compatible fixture differs from the verified prepublication inputs.")
    release = gh.by_tag(tag)
    if release is None:
        release = gh.create_draft(tag, source, notes, files)
        if release is None or not release["draft"]:
            raise ValueError(f"Could not resolve the draft for {tag} after upload.")
    require_release(release, tag)
    release_id = release["id"]
    if release["draft"]:
        verify_remote_bytes(gh, release_id, digests)
        require_latest(gh, previous)
        gh.verify_tag(tag, source)
        gh.publish(release_id)
        release = gh.get(release_id)
    require_latest(gh, previous)
    require_release(release, tag, immutable=True)
    gh.verify_tag(tag, source)
    statement = gh.release_attestation(tag)
    predicate = statement["predicate"]
    if (predicate["tag"], str(predicate["databaseId"])) != (tag, str(release_id)):
        raise ValueError(f"The verified release attestation does not identify release {release_id} for {tag}.")
    subjects = [item for item in statement["subject"] if "name" in item]
    attested = {item["name"]: item["digest"]["sha256"] for item in subjects}
    if len(subjects) != len(digests) or attested != digests:
        raise ValueError(f"The verified release attestation asset set differs for {tag}.")
    verify_remote_bytes(gh, release_id, digests)
    require_latest(gh, previous)
    return release_id, previous, digests, transition


def require_evidence(transition, system, evidence, origin):
    expected = platform_identity(transition, system)
    expected["previous_origin"] = origin
    expected["transport"] = "public-github"
    expected["outcomes"] = transition_outcomes(transition["route"])
    if evidence != expected:
        raise ValueError(f"{system} {transition['route']} evidence must match the verified releases and outcomes.")


def promote(gh, tag, source, release_id, previous, digests, unix_smoke, windows_smoke,
            transition, linux_evidence, windows_evidence, compatible_fixture=None,
            linux_compatible_evidence=None, windows_compatible_evidence=None):
    if unix_smoke != tag or windows_smoke != tag:
        raise ValueError(f"Both public launcher smokes must explicitly pass for {tag}.")
    if stable_version(tag) < stable_version(previous):
        raise ValueError(f"Refusing to promote {tag} over newer {previous}.")
    require_release(gh.get(release_id), tag, immutable=True)
    verify_inventory(gh, release_id, digests)
    gh.verify_tag(tag, source)
    require_latest(gh, previous)
    if tag != previous:
        require_transition(transition, previous, tag, source, digests)
        for system, evidence in (("linux", linux_evidence), ("windows", windows_evidence)):
            require_evidence(transition, system, evidence, "release")
        if transition["route"] == "cutover":
            compatible = compatible_transition(transition, compatible_fixture)
            for system, evidence in (("linux", linux_compatible_evidence), ("windows", windows_compatible_evidence)):
                require_evidence(compatible, system, evidence, "mirror")
        gh.promote(release_id)
    require_latest(gh, tag)
    with tempfile.TemporaryDirectory(prefix="pdfconcat-latest-") as temp:
        for name in LAUNCHERS:
            path = Path(temp, name)
            gh.latest_launcher(tag, name, path)
            if sha256(path) != digests[name]:
                raise ValueError(f"Latest {name} differs from the promoted asset for {tag}.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("prepare", "preflight", "stage", "promote"))
    args = parser.parse_args()
    env = os.environ
    repo, tag = env["GITHUB_REPOSITORY"], env["TAG"]
    stable_version(tag)
    gh = GitHub(repo)
    source = env["SOURCE_SHA"]
    if args.phase == "prepare":
        prepare(Path("release"), Path("publish"), repo, tag, source, env["SMOKE_SHA"])
        return
    preflight_path = Path(env["RUNNER_TEMP"], "transition-preflight.json")
    fixture = Path("compatible-fixture").resolve()
    if args.phase == "preflight":
        preflight = prepare_transition(gh, tag, source, Path("publish"), Path("release"), fixture)
        write_json(preflight_path, preflight)
        receipt = preflight["compatible_fixture"]
        with Path(env["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
            print(f"compatible_fixture={json.dumps(receipt['release'] if receipt else None)}", file=output)
            print(f"fixture_required={'true' if receipt else 'false'}", file=output)
        return
    if args.phase == "stage":
        preflight = json.loads(preflight_path.read_bytes())
        if preflight["compatible_fixture"] and not env["FIXTURE_ARTIFACT_ID"]:
            raise ValueError("The verified compatible fixture must be retained before publishing.")
        release_id, previous, digests, transition = stage(
            gh, tag, source, Path(env["RUNNER_TEMP"], "release-notes.md"), Path("publish"), preflight, fixture)
        with Path(env["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
            print(f"release_id={release_id}\nprevious_latest={previous}\ndigests={json.dumps(digests)}"
                  f"\ntransition={json.dumps(transition)}", file=output)
        with Path(env["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
            print(f"Verified immutable `{tag}` (release {release_id}) against its release attestation "
                  f"and downloaded bytes. Latest is `{previous}`.\n\n```text", file=summary)
            for name, digest in digests.items():
                print(f"{digest}  {name}", file=summary)
            print("```", file=summary)
    else:
        previous = env["PREVIOUS_LATEST"]
        transition = json.loads(env["TRANSITION"])

        def evidence(system, file):
            path = Path("transition-evidence", f"transition-evidence-{system}", f"{file}.json")
            return json.loads(path.read_bytes()) if path.is_file() else None

        promote(gh, tag, source, env["RELEASE_ID"], previous, json.loads(env["DIGESTS"]),
                env["UNIX_SMOKE"], env["WINDOWS_SMOKE"], transition,
                evidence("linux", "published"), evidence("windows", "published"),
                json.loads(env["COMPATIBLE_FIXTURE"] or "null"),
                evidence("linux", "compatible"), evidence("windows", "compatible"))
        with Path(env["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
            if tag != previous:
                print(f"The {transition['route']} route passed on Linux and Windows from `{previous}` to `{tag}`.",
                      file=summary)
                if transition["route"] == "cutover":
                    print("Compatible installed-engine updates also passed from the repackaged starting point.",
                          file=summary)
            print(f"Both fresh-install smokes passed for `{tag}`. Verified Latest `{tag}` (before smoke `{previous}`) "
                  "and all four launcher routes.", file=summary)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
