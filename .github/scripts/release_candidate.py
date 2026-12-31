# SPDX-License-Identifier: AGPL-3.0-only
"""Resolve the product source and reviewed smoke code for an exact release tag."""

import os
from pathlib import Path
import re
import subprocess
import sys


PACKAGE_WORKFLOW = Path(".github", "workflows", "package.yml")
QUALIFICATION_DEFINITION = (PACKAGE_WORKFLOW.as_posix(), ".github/workflows/ci.yml", ".github/scripts")


def stable_version(tag):
    # The pinned Tectrun builder accepts three canonical decimal components of at most nine digits.
    component = r"(0|[1-9][0-9]{0,8})"
    match = re.fullmatch(rf"v{component}\.{component}\.{component}", tag)
    if not match:
        raise ValueError(f"Expected a canonical stable release tag, got {tag!r}.")
    return tuple(map(int, match.groups()))


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def package_pins(workflow):
    revisions = re.findall(r"^\s*uses: resoltico/tectrun@([a-f0-9]{40})(?: +#.*)? *$", workflow, re.M)
    tags = re.findall(r"^\s*tectrun-tag: (\S+)(?: +#.*)? *$", workflow, re.M)
    if len(revisions) != 1 or len(tags) != 1:
        raise ValueError("The package workflow requires one literal Tectrun Action SHA and builder tag.")
    stable_version(tags[0])
    return tags[0], revisions[0]


def require_product_pins(source_sha, workflow_sha):
    path = PACKAGE_WORKFLOW.as_posix()
    if package_pins(git("show", f"{source_sha}:{path}")) != package_pins(git("show", f"{workflow_sha}:{path}")):
        raise ValueError(f"Source revision {source_sha} and workflow {workflow_sha} require matching Tectrun pins. "
                         "Run a reviewed Release workflow with the Tectrun pins from the tag.")


def require_same_qualification(previous_sha, workflow_sha):
    # Compare the committed scripts tree as a whole, including imports and helpers.
    workflow = git("ls-tree", workflow_sha, "--", *QUALIFICATION_DEFINITION).splitlines()
    previous = git("ls-tree", previous_sha, "--", *QUALIFICATION_DEFINITION).splitlines()
    if len(workflow) != len(QUALIFICATION_DEFINITION) or previous != workflow:
        raise ValueError("Qualification workflows or scripts changed. Complete fresh qualification.")


def resolve_candidate(tag, workflow_sha):
    stable_version(tag)
    if git("rev-parse", "HEAD") != workflow_sha:
        raise ValueError("The checkout differs from the release workflow revision.")
    source_sha = git("rev-parse", "--verify", f"refs/tags/{tag}^{{commit}}")
    for sha in (source_sha, workflow_sha):
        subprocess.run(["git", "merge-base", "--is-ancestor", sha, "origin/main"], check=True)
    require_product_pins(source_sha, workflow_sha)
    return {"tag": tag, "sha": source_sha, "smoke_sha": workflow_sha}


def checkout_package_source(source_sha, workflow_sha, event, event_sha, destination):
    if not re.fullmatch(r"[a-f0-9]{40}(?:[a-f0-9]{24})?", source_sha):
        raise ValueError("Packaging requires a full commit SHA.")
    if git("rev-parse", "HEAD") != workflow_sha:
        raise ValueError("The checkout differs from the release workflow revision.")
    if event == "pull_request":
        if source_sha != event_sha or workflow_sha != source_sha:
            raise ValueError("Packaging must use the GitHub pull request merge candidate.")
    else:
        subprocess.run(["git", "merge-base", "--is-ancestor", source_sha, "origin/main"], check=True)
    require_product_pins(source_sha, workflow_sha)
    subprocess.run(["git", "worktree", "add", "--quiet", "--detach", destination, source_sha], check=True)


if __name__ == "__main__":
    try:
        if len(sys.argv) == 3 and sys.argv[1] == "checkout-package-source":
            checkout_package_source(os.environ["SOURCE_SHA"], os.environ["WORKFLOW_SHA"],
                                    os.environ["GITHUB_EVENT_NAME"], os.environ["GITHUB_SHA"], sys.argv[2])
            raise SystemExit(0)
        candidate = resolve_candidate(os.environ["TAG"], os.environ["WORKFLOW_SHA"])
    except (ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(str(error)) from error
    with Path(os.environ["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
        for key, value in candidate.items():
            print(f"{key}={value}", file=output)
    with Path(os.environ["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
        print(f"Release `{candidate['tag']}` from `{candidate['sha']}` with public smoke code "
              f"from `{candidate['smoke_sha']}`.", file=summary)
