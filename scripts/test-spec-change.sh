#!/usr/bin/env bash
# scripts/spec-change.sh against small specs: no change, a version-only bump,
# and the changes that must still open a pull request.
set -euo pipefail
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

spec() { # spec VERSION [EXTRA_PATH] [PROPERTY_VERSION]
  cat <<YAML
openapi: 3.1.0

info:
  title: Hush Hush
  description: |
    Notes mention the version in prose.
      version: not a key
  version: $1

paths:
  /health:
    get:
      operationId: health
${2:+  $2:
    get:
      operationId: extra
}components:
  schemas:
    Build:
      type: object
      properties:
        version:
          type: ${3:-string}
servers:
  - url: https://example.test
YAML
}

fail=0
check() { # check NAME EXPECTED BEFORE AFTER
  local got
  got=$(./scripts/spec-change.sh "$3" "$4")
  if [ "$got" != "$2" ]; then
    echo "FAIL: $1: want $2, got $got" >&2
    fail=1
  fi
}

spec 3.38.7 >"$tmp/a.yaml"
spec 3.38.7 >"$tmp/same.yaml"
spec 3.38.8 >"$tmp/bumped.yaml"
spec 3.38.8 /secrets >"$tmp/path.yaml"
spec 3.38.7 "" integer >"$tmp/prop.yaml"
sed 's/^  version: 3.38.7$/  version: "3.38.8"/' "$tmp/a.yaml" >"$tmp/quoted.yaml"
sed 's/^  - url: .*/  - url: https:\/\/other.test/' "$tmp/a.yaml" >"$tmp/after-info.yaml"
sed 's/^  title: .*/  title: Renamed/' "$tmp/a.yaml" >"$tmp/title.yaml"

check "no change" none "$tmp/a.yaml" "$tmp/same.yaml"
check "version only" version-only "$tmp/a.yaml" "$tmp/bumped.yaml"
check "version only, quoted" version-only "$tmp/a.yaml" "$tmp/quoted.yaml"
check "version and a new path" changed "$tmp/a.yaml" "$tmp/path.yaml"
check "a schema property named version" changed "$tmp/a.yaml" "$tmp/prop.yaml"
check "a key after info" changed "$tmp/a.yaml" "$tmp/after-info.yaml"
check "another info key" changed "$tmp/a.yaml" "$tmp/title.yaml"

if ./scripts/spec-change.sh "$tmp/a.yaml" 2>/dev/null; then
  echo "FAIL: one argument should be a usage error" >&2
  fail=1
fi

[ "$fail" -eq 0 ] || exit 1
echo "ok: spec-change.sh"
