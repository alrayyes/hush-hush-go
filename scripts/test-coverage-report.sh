#!/usr/bin/env bash
# The coverage page is ReportGenerator's, not `go tool cover -html`'s, which
# opens on the first file with no total and a legend over its first line.
# The action stays pinned to a commit.
set -euo pipefail

cd "$(dirname "$0")/.."
workflow=.github/workflows/ci.yml
failed=0

if grep -q 'go tool cover -html' "$workflow"; then
  echo "FAIL: $workflow still writes the stock go tool cover page"
  failed=1
fi
if ! grep -qE 'uses: danielpalme/ReportGenerator-GitHub-Action@[0-9a-f]{40} # ' "$workflow"; then
  echo "FAIL: $workflow: want ReportGenerator-GitHub-Action pinned to a commit SHA"
  failed=1
fi
if ! grep -q 'reporttypes: Html_Light' "$workflow"; then
  echo "FAIL: $workflow: want 'reporttypes: Html_Light'"
  failed=1
fi
if ! grep -q 'viewport' "$workflow"; then
  echo "FAIL: $workflow: want a step that checks the page has a viewport tag"
  failed=1
fi

# The page links back to the reports page. ReportGenerator has no such link, so
# the assembly adds one after it runs.
fixture=$(mktemp)
trap 'rm -f "$fixture"' EXIT
printf '<!DOCTYPE html>\n<html><head><meta name="viewport" content="width=device-width"></head>\n<body class="x"><h1>Summary</h1></body></html>\n' >"$fixture"
if ! scripts/link-coverage-back.sh "$fixture" || ! grep -q 'href="../"' "$fixture"; then
  echo "FAIL: scripts/link-coverage-back.sh did not add a link to ../"
  failed=1
fi
if ! grep -q 'scripts/link-coverage-back.sh' "$workflow"; then
  echo "FAIL: $workflow: want a step that runs scripts/link-coverage-back.sh"
  failed=1
fi

exit "$failed"
