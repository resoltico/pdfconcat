# SPDX-License-Identifier: AGPL-3.0-only
"""Resolve the product source and reviewed smoke code for an exact release tag."""

import os
from pathlib import Path
import re
import subprocess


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


if __name__ == "__main__":
    try:
        candidate = resolve_candidate(os.environ["TAG"], os.environ["WORKFLOW_SHA"])
    except (ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(str(error)) from error
    with Path(os.environ["GITHUB_OUTPUT"]).open("a", encoding="utf-8") as output:
        for key, value in candidate.items():
            print(f"{key}={value}", file=output)
    with Path(os.environ["GITHUB_STEP_SUMMARY"]).open("a", encoding="utf-8") as summary:
        print(f"Release `{candidate['tag']}` from `{candidate['sha']}` with public smoke code "
              f"from `{candidate['smoke_sha']}`.", file=summary)
