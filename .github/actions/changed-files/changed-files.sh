#!/usr/bin/env bash
set -euo pipefail

out="${GITHUB_OUTPUT:-/dev/stdout}"

# Without a usable base, run everything rather than skip silently.
if [[ -z "${BASE_SHA:-}" || "${BASE_SHA}" =~ ^0+$ ]] || ! git cat-file -e "${BASE_SHA}^{commit}" 2>/dev/null; then
  echo "any_modified=true" >>"${out}"
  exit 0
fi

specs=()
while IFS= read -r pattern; do
  if [[ -n "${pattern}" ]]; then
    specs+=(":(glob)${pattern}")
  fi
done <<<"${FILES:-}"
while IFS= read -r pattern; do
  if [[ -n "${pattern}" ]]; then
    specs+=(":(glob,exclude)${pattern}")
  fi
done <<<"${FILES_IGNORE:-}"

changed="$(git diff --name-only --no-renames "${BASE_SHA}" HEAD -- "${specs[@]}")"
if [[ -n "${changed}" ]]; then
  echo "any_modified=true" >>"${out}"
else
  echo "any_modified=false" >>"${out}"
fi
