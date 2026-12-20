#!/bin/sh
set -eu
cd "$(dirname "$0")"
for svg in *.svg; do
  inkscape "$svg" --export-dpi=288 --export-filename="${svg%.svg}.png"
done
