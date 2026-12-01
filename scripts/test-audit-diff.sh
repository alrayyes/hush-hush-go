#!/usr/bin/env bash
# The govulncheck job's diff step, run against a stub `git`. In an `if` pipeline a
# failed `git diff` reads as "nothing changed", so the audit is skipped and its
# check passes.
set -euo pipefail
cd "$(dirname "$0")/.."

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# The step's script, as ci.yml has it.
script=$(awk '/- id: deps$/ { step = 1; next }
  step && /run: \|$/ { body = 1; next }
  body && !/^( {10}|$)/ { exit }
  body { sub(/^ {10}/, ""); print }' .github/workflows/ci.yml)
[[ $script == *'git diff'* ]] || { echo "no diff step found in ci.yml" >&2; exit 1; }

# Runs the step as GitHub would, with `bash -e`.
run_step() {
  printf '#!/bin/sh\n%s\n' "$1" >"$tmp/git"
  chmod +x "$tmp/git"
  : >"$tmp/output"
  EVENT=pull_request BASE=base HEAD=head PATH="$tmp:$PATH" GITHUB_OUTPUT="$tmp/output" \
    bash -e -c "$script"
}

if run_step '[ "$1" != diff ]'; then
  echo "FAIL: a failed git diff didn't fail the step" >&2
  exit 1
fi

for case in go.mod:true README.md:false; do
  run_step "[ \"\$1\" != diff ] || echo ${case%:*}"
  grep -qx "run=${case#*:}" "$tmp/output" || {
    echo "FAIL: ${case%:*} should give run=${case#*:}" >&2
    exit 1
  }
done
echo "ok: the govulncheck job's diff step"
