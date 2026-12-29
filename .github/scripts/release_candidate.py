# SPDX-License-Identifier: AGPL-3.0-only
"""Resolve the product source and reviewed smoke code for an exact release tag."""

import os
from pathlib import Path
import re
import subprocess
import sys


def stable_version(tag):
    # The pinned Tectrun builder accepts three canonical decimal components of at most nine digits.
    component = r"(0|[1-9][0-9]{0,8})"
    match = re.fullmatch(rf"v{component}\.{component}\.{component}", tag)
    if not match:
        raise ValueError(f"Expected a canonical stable release tag, got {tag!r}.")
    return tuple(map(int, match.groups()))


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def resolve_candidate(tag, workflow_sha):
    stable_version(tag)
    if git("rev-parse", "HEAD") != workflow_sha:
        raise ValueError("The checkout differs from the release workflow revision.")
    source_sha = git("rev-parse", "--verify", f"refs/tags/{tag}^{{commit}}")
    for sha in (source_sha, workflow_sha):
        subprocess.run(["git", "merge-base", "--is-ancestor", sha, "origin/main"], check=True)
    return {"tag": tag, "sha": source_sha, "smoke_sha": workflow_sha}


def checkout_package_source(source_sha, event, event_sha):
    if not re.fullmatch(r"[a-f0-9]{40}(?:[a-f0-9]{24})?", source_sha):
        raise ValueError("Packaging requires a full commit SHA.")
    if event == "pull_request":
        if source_sha != event_sha or git("rev-parse", "HEAD") != source_sha:
            raise ValueError("Packaging must use the GitHub pull request merge candidate.")
        return
    subprocess.run(["git", "merge-base", "--is-ancestor", source_sha, "origin/main"], check=True)
    if git("rev-parse", "HEAD") != source_sha:
        subprocess.run(["git", "switch", "--quiet", "--detach", source_sha], check=True)


if __name__ == "__main__":
    try:
        if sys.argv[1:] == ["checkout-package-source"]:
            checkout_package_source(os.environ["SOURCE_SHA"], os.environ["GITHUB_EVENT_NAME"],
                                    os.environ["GITHUB_SHA"])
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
