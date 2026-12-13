#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
failed=0

work="$(mktemp -d)"
trap 'rm -rf "${work}"' EXIT

repo="${work}/repo"
git init -q "${repo}"
git -C "${repo}" config user.email test@example.com
git -C "${repo}" config user.name test
git -C "${repo}" config commit.gpgsign false
mkdir -p "${repo}/app" "${repo}/docs"
echo one >"${repo}/app/main.go"
echo one >"${repo}/docs/readme.md"
git -C "${repo}" add -A
git -C "${repo}" commit -q -m base
base="$(git -C "${repo}" rev-parse HEAD)"

# run_case NAME WANT BASE FILES FILES_IGNORE
run_case() {
  local name="$1" want="$2" base_sha="$3" files="$4" ignore="$5" got
  got="$(cd "${repo}" && BASE_SHA="${base_sha}" FILES="${files}" FILES_IGNORE="${ignore}" GITHUB_OUTPUT=/dev/stdout bash "${here}/changed-files.sh" 2>&1)" || got="script failed: ${got}"
  if [[ "${got}" == "any_modified=${want}" ]]; then
    echo "PASS ${name}"
  else
    echo "FAIL ${name}: want any_modified=${want}, got: ${got}"
    failed=1
  fi
}

echo two >"${repo}/app/main.go"
git -C "${repo}" commit -q -am "change go"
run_case matching_file_changed true "${base}" "app/**" ""
run_case non_matching_change false "${base}" "docs/**" ""

echo two >"${repo}/docs/readme.md"
git -C "${repo}" commit -q -am "change md"
run_case only_ignored_change false "${base}" "docs/**" "**/*.md"

seq 1 50 >"${repo}/app/long.go"
git -C "${repo}" add -A
git -C "${repo}" commit -q -m "add long file"
before_move="$(git -C "${repo}" rev-parse HEAD)"
git -C "${repo}" mv app/long.go moved.go
git -C "${repo}" commit -q -m "move go"
run_case rename_source_matches true "${before_move}" "app/**" ""

# commit_file PATH: commits a new file and prints the commit before it.
commit_file() {
  local prev
  prev="$(git -C "${repo}" rev-parse HEAD)"
  mkdir -p "$(dirname "${repo}/$1")"
  echo content >"${repo}/$1"
  git -C "${repo}" add -A
  git -C "${repo}" commit -q -m "add $1"
  echo "${prev}"
}

prev="$(commit_file README.md)"
run_case root_markdown_ignored false "${prev}" "**" "**/*.md"
run_case ignore_on_second_line false "${prev}" "**" $'nothing/**\n**/*.md'
run_case match_on_second_line true "${base}" $'nothing/**\napp/**' ""

prev="$(commit_file .github/dependabot.yml)"
run_case github_yaml_matches true "${prev}" ".github/**/*.yml" ""

prev="$(commit_file pkgforbid.yml)"
run_case root_literal_file_matches true "${prev}" "pkgforbid.yml" ""

prev="$(commit_file sub/pkgforbid.yml)"
run_case nested_literal_file_not_matched false "${prev}" "pkgforbid.yml" ""

zeros="0000000000000000000000000000000000000000"
run_case base_all_zeros true "${zeros}" "nothing/**" ""
run_case base_commit_missing true "1111111111111111111111111111111111111111" "nothing/**" ""
run_case base_empty true "" "nothing/**" ""

exit "${failed}"
