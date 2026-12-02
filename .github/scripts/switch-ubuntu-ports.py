#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright (c) 2026 Ervins Strauhmanis
"""Switch active Ubuntu Ports URI tokens in the runner's deb822 sources."""
import re
import sys
from pathlib import Path


PORTS = re.compile(rb"(?P<scheme>https?)://(?i:ports\.ubuntu\.com)(?::(?P<port>[0-9]+))?/ubuntu-ports(?P<slash>/?)")
DEFAULT_PORT = {b"http": b"80", b"https": b"443"}
DISABLED = {b"no", b"false", b"off", b"without", b"disable"}
ZERO = re.compile(rb"[+-]?(?:0+|0x0+)")


def _rewrite_stanza(lines, start, end):
    fields = {}
    field = None
    for index in range(start, end):
        line = lines[index]
        if line.startswith(b"#"):
            continue
        if line.startswith((b" ", b"\t")):
            if field in fields:
                fields[field].append((index, 0))
            continue
        name, separator, _ = line.partition(b":")
        field = name.rstrip(b" \t").lower() if separator else None
        if field in {b"uris", b"enabled"}:
            if field in fields:
                raise ValueError(f"Duplicate deb822 field: {field.decode('ascii')}")
            fields[field] = [(index, len(name) + 1)]

    enabled = b" ".join(lines[index][offset:].strip()
                        for index, offset in fields.get(b"enabled", [])).strip().lower()
    if enabled in DISABLED or ZERO.fullmatch(enabled):
        return

    def replace(token):
        match = PORTS.fullmatch(token[0])
        if not match:
            return token[0]
        port = match["port"]
        if port is not None and port.lstrip(b"0") != DEFAULT_PORT[match["scheme"]]:
            return token[0]
        return b"https://mirrors.mit.edu/ubuntu-ports" + match["slash"]

    for index, offset in fields.get(b"uris", []):
        line = lines[index]
        lines[index] = line[:offset] + re.sub(rb"\S+", replace, line[offset:])


def switch_ports(source):
    lines = source.splitlines(keepends=True)
    start = 0
    for index, line in enumerate(lines):
        if not line.rstrip(b"\r\n"):
            _rewrite_stanza(lines, start, index)
            start = index + 1
    _rewrite_stanza(lines, start, len(lines))
    return b"".join(lines)


if __name__ == "__main__":
    try:
        sys.stdout.buffer.write(switch_ports(Path(sys.argv[1]).read_bytes()))
    except (OSError, ValueError) as error:
        sys.exit(str(error))
