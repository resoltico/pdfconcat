# SPDX-License-Identifier: AGPL-3.0-only
# Copyright (c) 2026 Ervins Strauhmanis
import importlib.util
import json
from pathlib import Path, PurePosixPath
import shutil
import tempfile
import unittest

spec = importlib.util.spec_from_file_location('verify_dependency', Path(__file__).with_name('verify-dependency.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
ROOT = Path(__file__).resolve().parents[2]


class DependencySourceTest(unittest.TestCase):
    def test_canonical_source(self):
        module.verify(ROOT)

    def test_missing_replacement_and_unpatched_vendor_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            shutil.copyfile(ROOT / 'go.mod', root / 'go.mod')
            shutil.copytree(ROOT / 'third_party/pdfcpu', root / 'third_party/pdfcpu')
            (root / 'go.mod').write_text('module synthetic\n')
            with self.assertRaisesRegex(RuntimeError, 'exact local pdfcpu replacement'):
                module.verify(root)
            shutil.copyfile(ROOT / 'go.mod', root / 'go.mod')
            with self.assertRaisesRegex(RuntimeError, 'lost the canonical patch'):
                module.verify(root, root / 'vendor')
            (root / 'third_party/pdfcpu/pkg/pdfcpu/read.go').write_text('// removed patch\n')
            with self.assertRaisesRegex(RuntimeError, 'Canonical pdfcpu patch source differs'):
                module.verify(root)

    def test_inconsistent_version_and_malformed_file_declarations_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            fork = root / 'third_party/pdfcpu'
            fork.mkdir(parents=True)
            record_path = fork / 'PDFCONCAT-PATCH.json'
            record = json.loads((ROOT / 'third_party/pdfcpu/PDFCONCAT-PATCH.json').read_bytes())
            record_path.write_text(json.dumps(record))
            go_mod = (ROOT / 'go.mod').read_text()
            (root / 'go.mod').write_text(go_mod.replace('pdfcpu v0.16.4', 'pdfcpu v0.16.3'))
            with self.assertRaisesRegex(RuntimeError, 'provenance is inconsistent'):
                module.verify(root)
            (root / 'go.mod').write_text(go_mod)
            for files, reason in (([], 'must declare changed files'),
                                  ([{'path': 'read.go'}], 'Malformed pdfcpu changed-file declaration')):
                with self.subTest(files=files):
                    record_path.write_text(json.dumps({**record, 'files': files}))
                    with self.assertRaisesRegex(RuntimeError, reason):
                        module.verify(root)

    def test_vendor_check_covers_exactly_the_vendored_packages(self):
        record = json.loads((ROOT / 'third_party/pdfcpu/PDFCONCAT-PATCH.json').read_bytes())
        sources = [PurePosixPath(e['path']) for e in record['files']
                   if not e['path'].endswith('_test.go') and e['path'] not in ('go.mod', 'go.sum')]
        unvendored = PurePosixPath('pkg/cli')
        self.assertTrue(any(path.parent == unvendored for path in sources), 'no patched file outside vendored packages')
        with tempfile.TemporaryDirectory() as directory:
            vendor = Path(directory)
            packages = set()
            for path in sources:
                if path.parent == unvendored:
                    continue
                packages.add(f'{module.MODULE}/{path.parent}')
                shipped = vendor / module.MODULE / path
                shipped.parent.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(ROOT / 'third_party/pdfcpu' / path, shipped)
            listing = f'# {module.MODULE} v0.16.4 => ./third_party/pdfcpu\n## explicit\n' + '\n'.join(sorted(packages)) + '\n'
            (vendor / 'modules.txt').write_text(listing)
            module.verify(ROOT, vendor)
            # A listed package must ship its patched sources.
            (vendor / 'modules.txt').write_text(listing + f'{module.MODULE}/{unvendored}\n')
            with self.assertRaisesRegex(RuntimeError, 'lost the canonical patch: pkg/cli/'):
                module.verify(ROOT, vendor)
