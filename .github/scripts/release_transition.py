# SPDX-License-Identifier: AGPL-3.0-only
"""Select the supported transition and bind its promotion evidence to release assets."""

PLAN_FORMAT = "tectrun-plan-2"
LEGACY_PLAN_FORMAT = "tectrun-plan-1"
PLAN_ASSET = "release-plan.json"
PLATFORMS = ("linux", "windows")


def route(previous_format, candidate_format):
    if candidate_format != PLAN_FORMAT:
        raise ValueError(f"Unsupported candidate Tectrun plan format: {candidate_format!r}.")
    if previous_format == LEGACY_PLAN_FORMAT:
        return "cutover"
    if previous_format == PLAN_FORMAT:
        return "compatible"
    raise ValueError(f"Unsupported previous Tectrun plan format: {previous_format!r}.")


def transition_outcomes(mode):
    return {
        "cutover": ["old-update-refused", "saved-installer-cutover", "offline-uninstall-reinstall",
                    "data-preserved", "path-restored", "shared-directory-preserved"],
        "compatible": ["installed-engine-update", "offline-uninstall", "data-preserved",
                       "path-restored", "shared-directory-preserved"],
    }[mode]


def compatible_transition(transition, fixture):
    prior, candidate = transition["previous"], transition["candidate"]
    if fixture is None or (fixture["tag"], fixture["source"], fixture["format"]) != (
            prior["tag"], prior["source"], candidate["format"]):
        raise ValueError("The compatible fixture must preserve the previous product identity and use the candidate protocol.")
    return {"route": route(fixture["format"], candidate["format"]), "previous": fixture, "candidate": candidate}


def engine_asset(version, system, arch):
    suffix = ".exe" if system == "windows" else ""
    return f"tectrun-engine-{version}-{system}-{arch}{suffix}"


def transition_identity(previous_tag, previous_plan, previous_digests, tag, plan, digests):
    return {
        "route": route(previous_plan["format"], plan["format"]),
        "previous": release_identity(previous_tag, previous_plan, previous_digests),
        "candidate": release_identity(tag, plan, digests),
    }


def release_identity(tag, plan, digests):
    if plan["product_tag"] != tag:
        raise ValueError(f"The Tectrun plan does not identify {tag}.")
    platforms = {}
    for system in PLATFORMS:
        launcher = "install.ps1" if system == "windows" else "install.sh"
        platforms[system] = {
            "launcher_sha256": digests[launcher],
            "engine_sha256": digests[engine_asset(plan["tectrun_version"], system, "x86_64")],
        }
    return {
        "tag": tag, "source": plan["product_revision"], "format": plan["format"],
        "plan_sha256": digests[PLAN_ASSET], "platforms": platforms,
    }


def platform_identity(transition, system):
    identity = {"route": transition["route"], "system": system, "arch": "x86_64"}
    for side in ("previous", "candidate"):
        release = transition[side]
        for field in ("tag", "source", "format", "plan_sha256"):
            identity[f"{side}_{field}"] = release[field]
        for field, value in release["platforms"][system].items():
            identity[f"{side}_{field}"] = value
    return identity
