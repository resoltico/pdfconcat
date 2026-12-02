# SPDX-License-Identifier: AGPL-3.0-only
# Copyright (c) 2026 Ervins Strauhmanis
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location('switch_ports', Path(__file__).with_name('switch-ubuntu-ports.py'))
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


PORTS = b'http://ports.ubuntu.com/ubuntu-ports'
MIT = b'https://mirrors.mit.edu/ubuntu-ports'
SUITES_AND_KEY = (b'Suites: noble noble-security\nComponents: main universe\n'
                  b'Signed-By: /usr/share/keyrings/ubuntu-archive-keyring.gpg\n')


class UbuntuPortsTest(unittest.TestCase):
    def test_folded_case_variant_uris_preserve_other_fields(self):
        stanza = b'Types: deb\nuRiS:\n  ' + PORTS + b'/\n# retain comment\n\t' + PORTS + b'\n' + SUITES_AND_KEY
        self.assertEqual(module.switch_ports(stanza), stanza.replace(PORTS, MIT))

    def test_every_adjacent_exact_uri_is_switched(self):
        other = b'https://ports.ubuntu.com/ubuntu-ports-scratch/'
        source = b'URIs: ' + PORTS + b'/ ' + PORTS + b' https://ports.ubuntu.com/ubuntu-ports/ ' + other + b'\n'
        want = b'URIs: ' + MIT + b'/ ' + MIT + b' ' + MIT + b'/ ' + other + b'\n'
        self.assertEqual(module.switch_ports(source), want)

    def test_disabled_stanza_is_unchanged(self):
        for value in (b'no', b'FALSE', b'0', b'0x0', b'Off'):
            with self.subTest(value=value):
                disabled = b'URIs: ' + PORTS + b'\nenabled:\n  ' + value + b'\n' + SUITES_AND_KEY
                self.assertEqual(module.switch_ports(disabled), disabled)
                active = b'URIs: ' + PORTS + b'\nEnabled: yes\n' + SUITES_AND_KEY
                self.assertEqual(module.switch_ports(disabled + b'\n' + active),
                                 disabled + b'\n' + active.replace(PORTS, MIT))

    def test_field_names_ignore_trailing_horizontal_blanks(self):
        active = b'Types: deb\nUris \t: ' + PORTS + b'/\n' + SUITES_AND_KEY
        disabled = b'Types: deb\nURIs: ' + PORTS + b'/\nEnabled \t: no\n' + SUITES_AND_KEY
        source = disabled + b'\n' + active
        self.assertEqual(module.switch_ports(source), disabled + b'\n' + active.replace(PORTS, MIT))

    def test_equivalent_ports_endpoint_spellings(self):
        for uri in (b'http://Ports.Ubuntu.COM/ubuntu-ports/',
                    b'http://ports.ubuntu.com:80/ubuntu-ports/',
                    b'https://ports.ubuntu.com:443/ubuntu-ports/',
                    b'https://PORTS.UBUNTU.COM:0443/ubuntu-ports/'):
            with self.subTest(uri=uri):
                source = b'URIs: ' + uri + b'\n' + SUITES_AND_KEY
                self.assertEqual(module.switch_ports(source), b'URIs: ' + MIT + b'/\n' + SUITES_AND_KEY)

    def test_other_endpoint_spellings_keep_their_bytes(self):
        source = (b'URIs: http://ports.ubuntu.com:443/ubuntu-ports/'
                  b' https://ports.ubuntu.com:80/ubuntu-ports/'
                  b' http://ports.ubuntu.com/Ubuntu-Ports/'
                  b' http://ports.ubuntu.com/ubuntu-ports/extra/'
                  b' http://ports.ubuntu.com.example.invalid/ubuntu-ports/'
                  b' http://placeholder@ports.ubuntu.com/ubuntu-ports/'
                  b' http://ports.ubuntu.com/ubuntu-ports/?x=1'
                  b' http://ports.ubuntu.com/ubuntu-ports/#fragment'
                  b' HTTP://ports.ubuntu.com/ubuntu-ports/\n')
        self.assertEqual(module.switch_ports(source), source)

    def test_comments_and_unrelated_fields_do_not_count(self):
        source = b'# URIs: ' + PORTS + b'\nX-Note: ' + PORTS + b'\nURIs: https://example.invalid/ubuntu\n'
        self.assertEqual(module.switch_ports(source), source)

    def test_preserves_crlf_and_unterminated_final_line(self):
        source = b'URIs:\r\n\t' + PORTS + b'/\r\n\r\nURIs: ' + PORTS
        self.assertEqual(module.switch_ports(source), source.replace(PORTS, MIT))

    def test_duplicate_relevant_fields_are_ambiguous(self):
        with self.assertRaisesRegex(ValueError, 'Duplicate deb822 field'):
            module.switch_ports(b'URIs \t: ' + PORTS + b'\nurIs: https://example.invalid/ubuntu\n')
