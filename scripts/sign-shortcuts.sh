#!/bin/sh
# Run on a Mac with Shortcuts installed. Signing does not replace device testing.
set -eu
cd "$(dirname "$0")/.."
python3 tools/generate_shortcuts.py
mkdir -p shortcuts/signed
sh scripts/prepare-shortcuts.command
