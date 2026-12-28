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
from urllib.parse import urlsplit

from release_candidate import stable_version
from tectrun_smoke import download, sha256


LAUNCHERS = ("install.sh", "install.ps1", "quick-install.sh", "quick-install.ps1")
TECTRUN_REVISION = "4f4057bed4e07af9e92dc93a24f0e66f06a50a07"


def write_json(path, value):
    path.write_text(json.dumps(value, sort_keys=True) + "\n", encoding="utf-8")


def prepare(qualified, payload, repo, tag, source, smoke):
    archives = {path.name for path in qualified.iterdir() if path.name.startswith("pdfconcat_")
                and path.name.endswith((".tar.gz", ".zip"))}
    bundle = qualified / "tectrun"
    plan = json.loads((bundle / "release-plan.json").read_bytes())
    owner, name = repo.lower().split("/")
    if (plan["product_tag"], plan["product_revision"], plan["tectrun_revision"], plan["repository"]) != (
            tag, source, TECTRUN_REVISION, {"owner": owner, "name": name}):
        raise ValueError("The qualified Tectrun plan does not match the candidate identity.")
    targets = {target["asset"]: target["archive_sha256"] for target in plan["targets"]}
    if len(archives) != 6 or len(plan["targets"]) != 6 or archives != targets.keys():
        raise ValueError("The Tectrun plan does not cover the six qualified archives.")
    for asset, digest in targets.items():
        if sha256(qualified / asset) != digest:
            raise ValueError(f"Tectrun plan archive digest differs for {asset}.")
    engines = {f"tectrun-engine-{plan['tectrun_version']}-{row['os']}-{row['arch']}"
               + (".exe" if row["os"] == "windows" else ""): row["sha256"] for row in plan["engines"]}
    expected = {*LAUNCHERS, "release-plan.json", *engines}
    if len(engines) != 6 or expected != {path.name for path in bundle.iterdir()}:
        raise ValueError("The qualified Tectrun bundle has an unexpected inventory.")
    for asset, digest in engines.items():
        if sha256(bundle / asset) != digest:
            raise ValueError(f"Tectrun plan engine digest differs for {asset}.")

    payload.mkdir()
    for archive in (*archives, "SOURCE.tar.gz", *(path.name for path in qualified.glob("*.cdx.json"))):
        shutil.copyfile(qualified / archive, payload / archive)
    for asset in expected:
        shutil.copyfile(bundle / asset, payload / asset)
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


def update_required(gh, tag, previous):
    if tag == previous:
        return False
    latest = gh.latest_release()
    require_release(latest, previous)
    return latest.get("immutable") is not True or not any(
        asset["name"] == "release-plan.json" and asset["state"] == "uploaded"
        for asset in gh.assets(latest["id"])
    )


def staging_plan(gh, tag):
    previous = gh.latest()
    if stable_version(tag) < stable_version(previous):
        raise ValueError(f"Refusing to retry older {tag} while Latest is {previous}.")
    return previous, update_required(gh, tag, previous)


def stage(gh, tag, source, notes, payload, expected_latest, verified_fixture_id):
    previous, rehearsal = staging_plan(gh, tag)
    if previous != expected_latest:
        raise ValueError(f"Latest unexpectedly changed from {expected_latest} to {previous}.")
    if rehearsal and not (verified_fixture_id.isascii() and verified_fixture_id.isdecimal()
                          and int(verified_fixture_id) > 0):
        raise ValueError(f"A verified installed-engine update fixture is required before staging {tag}.")
    gh.verify_tag(tag, source)
    files = sorted(payload.iterdir())
    digests = {path.name: sha256(path) for path in files}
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
    return release_id, previous, digests, rehearsal


def promote(gh, tag, source, release_id, previous, digests, unix_smoke, windows_smoke, update_evidence):
    if unix_smoke != tag or windows_smoke != tag:
        raise ValueError(f"Both public launcher smokes must explicitly pass for {tag}.")
    if stable_version(tag) < stable_version(previous):
        raise ValueError(f"Refusing to promote {tag} over newer {previous}.")
    require_release(gh.get(release_id), tag, immutable=True)
    verify_inventory(gh, release_id, digests)
    gh.verify_tag(tag, source)
    require_latest(gh, previous)
    if update_required(gh, tag, previous) and update_evidence != f"{tag}/{source}/{digests['install.sh']}":
        raise ValueError(f"Installed-engine update evidence must match the staged {tag}, source and launcher digest.")
    if tag != previous:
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
    parser.add_argument("phase", choices=("preflight", "prepare", "stage", "promote"))
    args = parser.parse_args()
    env = os.environ
    repo, tag = env["GITHUB_REPOSITORY"], env["TAG"]
    stable_version(tag)
    gh = GitHub(repo)
    if args.phase == "preflight":
        previous, rehearsal = staging_plan(gh, tag)
        with Path(env["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
            print(f"previous_latest={previous}\nupdate_required={str(rehearsal).lower()}", file=output)
        return
    source = env["SOURCE_SHA"]
    if args.phase == "prepare":
        prepare(Path("release"), Path("publish"), repo, tag, source, env["SMOKE_SHA"])
        return
    if args.phase == "stage":
        release_id, previous, digests, rehearsal = stage(
            gh, tag, source, Path(env["RUNNER_TEMP"], "release-notes.md"), Path("publish"),
            env["PREVIOUS_LATEST"], env["VERIFIED_FIXTURE_ID"],
        )
        with Path(env["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
            print(f"release_id={release_id}\nprevious_latest={previous}\nupdate_required={str(rehearsal).lower()}"
                  f"\ndigests={json.dumps(digests)}", file=output)
        with Path(env["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
            print(f"Verified immutable `{tag}` (release {release_id}) against its release attestation "
                  f"and downloaded bytes. Latest is `{previous}`.\n\n```text", file=summary)
            for name, digest in digests.items():
                print(f"{digest}  {name}", file=summary)
            print("```", file=summary)
            if rehearsal:
                print(f"Verified older update fixture artifact `{env['VERIFIED_FIXTURE_ID']}` before staging.",
                      file=summary)
    else:
        previous = env["PREVIOUS_LATEST"]
        promote(gh, tag, source, env["RELEASE_ID"], previous, json.loads(env["DIGESTS"]),
                env["UNIX_SMOKE"], env["WINDOWS_SMOKE"], env["UPDATE_EVIDENCE"])
        with Path(env["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
            print(f"Both smokes passed for `{tag}`. Verified Latest `{tag}` (before smoke `{previous}`) "
                  "and all four launcher routes.", file=summary)


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, OSError, subprocess.SubprocessError) as error:
        raise SystemExit(str(error)) from error
