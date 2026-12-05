def cell: if . == null then "-" else tostring end;

"# Mutation testing summary\n\nCommit: `\(.commit)`\n\n"
+ "| package | status | score | killed | lived | not_covered |\n"
+ "| --- | --- | --- | --- | --- | --- |\n"
+ ([.packages[]
    | "| \(.package) | \(.status) | \(.score | cell) | \(.killed | cell) | \(.lived | cell) | \(.not_covered | cell) |"]
   | join("\n"))
