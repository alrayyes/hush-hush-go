#!/usr/bin/env bash
# Atomic coverage counters look like synchronization to the race detector, so a
# -race run that also collects coverage misses races. CI keeps them apart.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/ci.yml
failed=0

# One line per step of the `test` job, without comments and step names.
steps=$(awk '
/^  test:$/ { job = 1; next }
job && /^  [A-Za-z0-9_-]+:$/ { job = 0 }
!job || /^ *#/ { next }
/^      - / { if (step != "") print step; step = "" }
/^ *(- )?name:/ { next }
{ step = step " " $0 }
END { if (step != "") print step }
' "$workflow")

race=$(grep -E -- ' -race( |$)' <<<"$steps" || true)
if [ -z "$race" ]; then
  echo "FAIL: $workflow: the test job has no -race run"
  failed=1
elif grep -qE -- '-cover' <<<"$race"; then
  echo "FAIL: $workflow: the -race run collects coverage, which hides races"
  failed=1
fi

plain=$(grep -vE -- ' -race( |$)' <<<"$steps" || true)
if ! grep -qE -- '-coverprofile=coverage\.out' <<<"$plain"; then
  echo "FAIL: $workflow: no run without -race writes coverage.out"
  failed=1
fi

exit "$failed"
