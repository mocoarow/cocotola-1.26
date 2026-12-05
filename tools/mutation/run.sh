#!/usr/bin/env bash
set -euo pipefail

: "${GREMLINS:?GREMLINS is required}"

root="$(git rev-parse --show-toplevel)"
cd "${root}"
worksum_before="$(git hash-object go.work.sum)"

out="${root}/.mutation"
tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

rm -rf "${out}"
mkdir -p "${out}/raw" "${out}/logs" "${tmp}/bin"

GOWORK=off GOTOOLCHAIN=auto GOBIN="${tmp}/bin" go install "${GREMLINS}"

# Workspace modules are resolved by replace because gremlins copies the module
# out of the workspace, and a copy cannot see go.work.
declare -A mod_path
work_json="$(go work edit -json)"
mapfile -t workspace_dirs < <(jq -r '.Use[].DiskPath' <<<"${work_json}")
for d in "${workspace_dirs[@]}"; do
  abs="$(cd "${d}" && pwd)"
  mod_path["${abs}"]="$(go mod edit -json "${abs}/go.mod" | jq -r '.Module.Path')"
done

# Packages are directories under the unit holding tracked non-test Go files.
unit_packages() {
  git ls-files -- "$1" \
    | { grep -E '\.go$' | grep -vE '_test\.go$|(^|/)testdata/' || true; } \
    | while read -r f; do dirname "${f}"; done \
    | sort -u | jq -R . | jq -sc .
}

record() {
  local unit="$1" packages="$2" status="$3" error="$4" report="$5"
  local report_args=(--argjson report null)
  if [ -n "${report}" ]; then
    report_args=(--slurpfile report "${report}")
  fi
  jq -nc --arg unit "${unit}" --argjson packages "${packages}" \
    --arg status "${status}" --arg error "${error}" "${report_args[@]}" \
    '{unit: $unit, packages: $packages, status: $status,
      error: (if $error == "" then null else $error end),
      report: (if ($report | type) == "array" then $report[0] else $report end)}' \
    >>"${tmp}/units.ndjson"
}

last_line() {
  grep -v '^[[:space:]]*$' "$1" | tail -n 1 || true
}

# Called as an if condition, where set -e does not apply, so each step returns.
prepare_modfile() {
  local mod="$1" modfile="$2"
  mkdir -p "$(dirname "${modfile}")" || return 1
  cp "${mod}/go.mod" "${modfile}" || return 1
  cp "${mod}/go.sum" "${modfile%.mod}.sum" || return 1
  local self
  self="${mod_path[${mod}]}"
  for d in "${!mod_path[@]}"; do
    if [ "${mod_path[${d}]}" != "${self}" ]; then
      go mod edit -modfile="${modfile}" -replace "${mod_path[${d}]}=${d}" || return 1
    fi
  done
  (cd "${mod}" && GOWORK=off go mod tidy -modfile="${modfile}") || return 1
}

# gremlins exits 0 without writing the report both when there are no mutants
# and when the report file cannot be written.
run_unit() {
  local unit="$1" packages="$2" mod="$3" target="$4" modfile="$5" raw="$6" log="$7"
  if ! (cd "${mod}" && GOWORK=off GOFLAGS="-modfile=${modfile}" \
    "${tmp}/bin/gremlins" unleash --output "${raw}" "${target}") >"${log}" 2>&1; then
    record "${unit}" "${packages}" error "gremlins: $(last_line "${log}")" ""
  elif [ -f "${raw}" ]; then
    if jq -se 'length == 1 and (.[0] | type) == "object"' "${raw}" >/dev/null 2>&1; then
      record "${unit}" "${packages}" ok "" "${raw}"
    else
      record "${unit}" "${packages}" error "gremlins: invalid report" ""
    fi
  elif grep -q 'No results to report' "${log}"; then
    record "${unit}" "${packages}" ok "" ""
  else
    record "${unit}" "${packages}" error "gremlins: no report: $(last_line "${log}")" ""
  fi
}

touch "${tmp}/units.ndjson"
for mod in "${!mod_path[@]}"; do
  name="$(basename "${mod}")"
  case "${name}" in cocotola-*) ;; *) continue ;; esac
  [ -d "${mod}/domain" ] || [ -d "${mod}/usecase" ] || continue

  modfile="${tmp}/mod/${name}/go.mod"
  prepared=true
  prepare_log="${out}/logs/prepare-${name}.log"
  if ! prepare_modfile "${mod}" "${modfile}" >"${prepare_log}" 2>&1; then
    prepared=false
  fi

  for kind in domain usecase; do
    [ -d "${mod}/${kind}" ] || continue
    unit="${name}/${kind}"
    packages="$(unit_packages "${unit}")"
    [ "${packages}" != "[]" ] || continue

    if [ "${prepared}" = false ]; then
      record "${unit}" "${packages}" error "prepare module: $(last_line "${prepare_log}")" ""
      continue
    fi

    raw="${out}/raw/${unit//\//_}.json"
    log="${out}/logs/${unit//\//_}.log"
    echo "== ${unit}"
    run_unit "${unit}" "${packages}" "${mod}" "${mod}/${kind}" "${modfile}" "${raw}" "${log}"
  done
done

jq -s . "${tmp}/units.ndjson" >"${tmp}/units.json"
jq -f tools/mutation/summarize.jq --arg commit "$(git rev-parse HEAD)" \
  "${tmp}/units.json" >"${out}/summary.json"
jq -r -f tools/mutation/summary-md.jq "${out}/summary.json" >"${out}/summary.md"

if [ "$(git hash-object go.work.sum)" != "${worksum_before}" ]; then
  echo "go.work.sum was modified by the mutation run" >&2
  exit 1
fi
