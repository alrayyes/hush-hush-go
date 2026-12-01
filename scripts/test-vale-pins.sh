#!/usr/bin/env sh
# `vale sync` fetches the latest release of a bare package name, so an upstream
# rule change can fail CI on an unchanged tree. Every package in .vale.ini has
# to be a versioned release URL.
set -eu

cd "$(dirname "$0")/.."

# Exactly one line: Vale reads a later `Packages` over an earlier one.
if [ "$(grep -cE '^[[:space:]]*Packages[[:space:]]*=' .vale.ini)" -ne 1 ]; then
  echo "test-vale-pins: .vale.ini needs exactly one Packages line" >&2
  exit 1
fi

packages="$(sed -n 's/^[[:space:]]*Packages[[:space:]]*=//p' .vale.ini | tr ',' ' ')"
if [ -z "$(printf '%s' "$packages" | tr -d '[:space:]')" ]; then
  echo "test-vale-pins: the Packages line in .vale.ini is empty" >&2
  exit 1
fi

fail=0
for package in $packages; do
  if ! printf '%s' "$package" |
    grep -Eq '^https://.+/releases/download/v[0-9]+\.[0-9]+\.[0-9]+/[A-Za-z-]+\.zip$'; then
    echo "test-vale-pins: $package is not pinned to a versioned release URL" >&2
    fail=1
  fi
done

exit "$fail"
