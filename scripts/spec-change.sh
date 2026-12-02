#!/usr/bin/env bash
# Decides whether a hush-hush spec move can change the generated client.
#
#   spec-change.sh BEFORE.yaml AFTER.yaml
#
# Prints one word on stdout:
#   none          the two files are byte-identical
#   version-only  they differ only in info.version
#   changed       anything else
#
# Every hush-hush release bumps info.version, so comparing the raw files calls
# each release a spec change. codegen.yml would then open a "fix:" pull request
# for a client that didn't change, and release-please would cut a patch release
# of it. Only "changed" is worth a pull request.
#
# The comparison drops the one `version:` line directly under the top-level
# `info:` key and diffs the rest. Anything deeper (a schema property called
# version) or later in the file is kept.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 BEFORE.yaml AFTER.yaml" >&2
  exit 2
fi

without_info_version() {
  awk '
    /^info:/ { in_info = 1; print; next }
    in_info && /^[^[:space:]#]/ { in_info = 0 }
    in_info && /^  version:/ { next }
    { print }
  ' "$1"
}

if cmp -s "$1" "$2"; then
  echo none
elif [ "$(without_info_version "$1")" = "$(without_info_version "$2")" ]; then
  echo version-only
else
  echo changed
fi
