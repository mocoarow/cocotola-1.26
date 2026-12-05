#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
failed=0

# A testdata dir containing a "markdown" file runs the query on the rendered Markdown text.
for dir in "$here"/testdata/*/; do
  name="$(basename "$dir")"
  got="$(jq --arg commit test -f "$here/summarize.jq" "$dir/input.json" 2>&1)" || got="summarize failed: $got"
  if [[ -f "$dir/markdown" ]]; then
    got="$(jq -r -f "$here/summary-md.jq" <<<"$got" 2>&1 | jq -R -s -S -f "$dir/query.jq" 2>&1)" || got="query failed: $got"
  else
    got="$(jq -S -f "$dir/query.jq" <<<"$got" 2>&1)" || got="query failed: $got"
  fi
  want="$(jq -S . "$dir/want.json" 2>&1)" || want="want.json invalid: $want"
  if [[ -n "$want" && "$got" == "$want" ]]; then
    echo "PASS $name"
  else
    echo "FAIL $name"
    diff <(echo "$want") <(echo "$got") || true
    failed=1
  fi
done

exit "$failed"
