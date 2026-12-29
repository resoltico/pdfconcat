#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-only
# Copyright (c) 2026 Ervins Strauhmanis
#
# Exercises staged publication on a FAT32 or exFAT image (issue #81): the
# files-level stage test, then real builds with and without replacement.
# Usage: removable-media.sh exfat|fat32   (macOS: hdiutil; Linux: loop mount via sudo)
set -euo pipefail

fs=${1:?usage: removable-media.sh exfat|fat32}
work=$(mktemp -d "${RUNNER_TEMP:-/tmp}/pdfconcat-media.XXXXXX")
mount="$work/mnt"
mkdir "$mount"

case "$(uname -s)" in
Darwin)
  case $fs in
  exfat) format=ExFAT ;;
  fat32) format="MS-DOS FAT32" ;;
  *) echo "unknown filesystem: $fs" >&2; exit 2 ;;
  esac
  hdiutil create -size 64m -fs "$format" -volname PDFMEDIA "$work/media.dmg"
  hdiutil attach -nobrowse -mountpoint "$mount" "$work/media.dmg"
  detach() { hdiutil detach "$mount" || hdiutil detach -force "$mount"; }
  ;;
Linux)
  truncate -s 64M "$work/media.img"
  case $fs in
  exfat) mkfs.exfat "$work/media.img" ;;
  fat32) mkfs.vfat -F 32 "$work/media.img" ;;
  *) echo "unknown filesystem: $fs" >&2; exit 2 ;;
  esac
  sudo mount -o "loop,uid=$(id -u),gid=$(id -g)" "$work/media.img" "$mount"
  detach() { sudo umount "$mount"; }
  ;;
*)
  echo "unsupported host: $(uname -s)" >&2
  exit 2
  ;;
esac
trap detach EXIT
mount | grep -F "$mount"

PDFCONCAT_STAGE_VOLUME="$mount" go test -count=1 -v -run '^TestStagePublicationOnMountedVolume$' ./internal/files | tee "$work/stage-test.log"
grep -q -- '--- PASS: TestStagePublicationOnMountedVolume' "$work/stage-test.log"

go build -o "$work/pdfconcat" ./cmd/pdfconcat
"$work/pdfconcat" build --fit-to A4 -o "$mount/packet.pdf" --blank --blank
"$work/pdfconcat" build --overwrite --fit-to A4 -o "$mount/packet.pdf" --blank
"$work/pdfconcat" check "$mount/packet.pdf" | tee "$work/check.log"
grep -qx 'Pages: 1' "$work/check.log"

leftovers=$(find "$mount" \( -name '.pdfconcat.*.tmp' -o -name '._.pdfconcat.*.tmp' \) -print)
if [ -n "$leftovers" ]; then
  echo "temporary names left behind:" >&2
  echo "$leftovers" >&2
  exit 1
fi
