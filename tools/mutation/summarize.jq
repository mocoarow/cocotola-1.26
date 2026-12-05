def dir: if test("/") then sub("/[^/]*$"; "") else "" end;
def join_path($unit): if . == "" then $unit else $unit + "/" + . end;
def round2: (. * 100 | round) / 100;
def count($ms; $s): $ms | map(select(.status == $s)) | length;

def ok_rows:
  select(.status == "ok" and .report != null)
  | .unit as $unit
  | .report.files
  | group_by(.file_name | dir)
  | map(
      . as $files
      | ($files[0].file_name | dir | join_path($unit)) as $pkg
      | ($files | map(.mutations) | add) as $ms
      | count($ms; "KILLED") as $k
      | count($ms; "LIVED") as $l
      | count($ms; "NOT COVERED") as $nc
      | ($k + $l + $nc) as $denom
      | { package: $pkg, status: "ok",
          score: (if $denom == 0 then null else ($k / $denom * 100 | round2) end),
          killed: $k, lived: $l, not_covered: $nc,
          timed_out: count($ms; "TIMED OUT"),
          not_viable: count($ms; "NOT VIABLE") }
    )[];

def error_rows:
  select(.status == "error")
  | (.error // "unknown error") as $err
  | .packages[]
  | { package: ., status: "error", error: $err, score: null,
      killed: null, lived: null, not_covered: null, timed_out: null, not_viable: null };

def sort_key:
  [ (if .status == "error" then 0 elif .score == null then 2 else 1 end),
    (.score // 0), .package ];

def survivors:
  select(.status == "ok" and .report != null)
  | .unit as $unit
  | .report.files[]
  | .file_name as $f
  | .mutations[]
  | select(.status == "LIVED" or .status == "NOT COVERED")
  | { file: ($f | join_path($unit)), line: .line, column: .column, type: .type,
      status: (if .status == "LIVED" then "lived" else "not_covered" end) };

{
  commit: $commit,
  packages: ([.[] | (ok_rows, error_rows)] | sort_by(sort_key)),
  survivors: ([.[] | survivors] | sort_by([.file, .line, .column, .type, .status]))
}
