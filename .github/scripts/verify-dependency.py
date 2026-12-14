#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright (c) 2026 Ervins Strauhmanis
"""Verify the canonical local reader patch and the exact source vendoring uses."""
import hashlib
import json
from pathlib import Path, PurePosixPath
import re
import subprocess
import sys
import tempfile


MODULE = 'github.com/pdfcpu/pdfcpu'
LOCAL = './third_party/pdfcpu'
SHA256 = re.compile(r'[0-9a-f]{64}')


def dependency_version(root):
    # go mod edit -json parses the local file without resolving any dependencies.
    result = subprocess.run(['go', 'mod', 'edit', '-json', 'go.mod'],
                            cwd=root, check=True, stdout=subprocess.PIPE)
    manifest = json.loads(result.stdout)
    replacements = [r for r in manifest.get('Replace') or [] if r['Old']['Path'] == MODULE]
    if replacements != [{'Old': {'Path': MODULE}, 'New': {'Path': LOCAL}}]:
        raise RuntimeError('Missing exact local pdfcpu replacement; upstream cannot substitute for the reader patch.')
    versions = [r['Version'] for r in manifest.get('Require') or [] if r['Path'] == MODULE]
    if len(versions) != 1:
        raise RuntimeError('The root must require exactly one pdfcpu version.')
    return versions[0]


def valid_hash(value):
    return isinstance(value, str) and SHA256.fullmatch(value) is not None


def vendored_packages(vendor):
    """Return the pdfcpu packages `go mod vendor` copied, or None without a listing."""
    listing = Path(vendor) / 'modules.txt'
    if not listing.is_file():
        return None
    packages, inside = set(), False
    for line in listing.read_text(encoding='utf-8').splitlines():
        if line.startswith('# '):
            inside = line.split()[1] == MODULE
        elif inside and line and not line.startswith('##'):
            packages.add(line.strip())
    return packages


def verify(root, vendor=None):
    root = Path(root)
    version = dependency_version(root)
    fork = root / LOCAL
    record_bytes = (fork / 'PDFCONCAT-PATCH.json').read_bytes()
    record = json.loads(record_bytes)
    if (not isinstance(record, dict) or record.get('modified') is not True
            or record.get('module') != MODULE or record.get('upstream_version') != version
            or not isinstance(record.get('upstream_module_sum'), str)
            or not re.fullmatch(r'h1:[A-Za-z0-9+/]{43}=', record['upstream_module_sum'])):
        raise RuntimeError('Local pdfcpu patch provenance is inconsistent.')
    if not isinstance(record.get('files'), list) or not record['files']:
        raise RuntimeError('The pdfcpu patch manifest must declare changed files.')
    packages = vendored_packages(vendor) if vendor is not None else None
    seen = set()
    for entry in record['files']:
        if (not isinstance(entry, dict) or not isinstance(entry.get('path'), str)
                or not valid_hash(entry.get('sha256')) or 'upstream_sha256' not in entry
                or (entry['upstream_sha256'] is not None and not valid_hash(entry['upstream_sha256']))
                or entry['upstream_sha256'] == entry['sha256']):
            raise RuntimeError('Malformed pdfcpu changed-file declaration.')
        relative = PurePosixPath(entry['path'])
        if (not relative.parts or relative.is_absolute() or '..' in relative.parts
                or str(relative) != entry['path'] or '\\' in entry['path'] or relative in seen):
            raise RuntimeError('Unsafe or duplicate dependency provenance path.')
        seen.add(relative)
        path = fork / relative
        if not path.is_file() or path.resolve() != fork.resolve() / relative or hashlib.sha256(path.read_bytes()).hexdigest() != entry['sha256']:
            raise RuntimeError(f'Canonical pdfcpu patch source differs: {relative}')
        # go mod vendor ships the sources of packages the root module imports,
        # under every build tag. Standalone module metadata, tests and packages
        # nothing imports (the fork's own CLI) stay in the canonical fork in the
        # source archive. Without a modules.txt listing every package counts.
        package = MODULE if str(relative.parent) == '.' else f'{MODULE}/{relative.parent}'
        canonical_only = (str(relative) in ('go.mod', 'go.sum') or relative.name.endswith('_test.go')
                          or (packages is not None and package not in packages))
        if vendor is not None and not canonical_only:
            shipped = Path(vendor) / MODULE / relative
            if not shipped.is_file() or shipped.read_bytes() != path.read_bytes():
                raise RuntimeError(f'Vendored pdfcpu lost the canonical patch: {relative}')
    if not (fork / 'LICENSE.txt').is_file() or not (fork / 'PROVENANCE.md').is_file():
        raise RuntimeError('Missing dependency license or provenance.')
    return record, hashlib.sha256(record_bytes).hexdigest()


OWN_FILES = {'PDFCONCAT-PATCH.json', 'PROVENANCE.md'}


def tree_hashes(directory):
    directory = Path(directory)
    return {p.relative_to(directory).as_posix(): hashlib.sha256(p.read_bytes()).hexdigest()
            for p in directory.rglob('*') if p.is_file()}


def verify_complete(fork, upstream, record):
    """Require the manifest to list exactly the fork files that differ from upstream."""
    fork_files, upstream_files = tree_hashes(fork), tree_hashes(upstream)
    removed = sorted(set(upstream_files) - set(fork_files))
    if removed:
        raise RuntimeError(f'The pdfcpu fork removes upstream files the manifest cannot record: {removed[:5]}')
    changed = {path for path, digest in fork_files.items()
               if path not in OWN_FILES and upstream_files.get(path) != digest}
    listed = {entry['path']: entry for entry in record['files']}
    if set(listed) != changed:
        raise RuntimeError('The pdfcpu patch manifest does not list exactly the changed files: '
                           f'unlisted {sorted(changed - set(listed))[:5]}, unchanged {sorted(set(listed) - changed)[:5]}')
    for path, entry in listed.items():
        if entry['upstream_sha256'] != upstream_files.get(path):
            raise RuntimeError(f'Recorded upstream hash differs from the upstream module: {path}')


def download_upstream(version):
    """Fetch the released module through the checksum database and return its directory and sum."""
    with tempfile.TemporaryDirectory() as outside:
        result = subprocess.run(['go', 'mod', 'download', '-json', f'{MODULE}@{version}'],
                                cwd=outside, check=True, stdout=subprocess.PIPE)
    module = json.loads(result.stdout)
    if module.get('Error'):
        raise RuntimeError(f'Cannot download upstream pdfcpu: {module["Error"]}')
    return Path(module['Dir']), module['Sum']


if __name__ == '__main__':
    root = Path(__file__).resolve().parents[2]
    record, _ = verify(root)
    if sys.argv[1:] == ['--complete']:
        upstream, module_sum = download_upstream(dependency_version(root))
        if module_sum != record['upstream_module_sum']:
            raise RuntimeError('Recorded upstream module sum differs from the downloaded module.')
        verify_complete(root / LOCAL, upstream, record)
    elif sys.argv[1:]:
        raise SystemExit('usage: verify-dependency.py [--complete]')
