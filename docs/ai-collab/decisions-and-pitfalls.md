# Decisions And Pitfalls

## Decisions

- Parser uses a hand-written CLF splitter for production and a regex implementation only as a test oracle.
- Source reading exposes `Line{File, No, Text}` so parser errors can be reported with location.
- CLI uses per-input local `stats.Accumulator` values and merges snapshots with `stats.Merge`.
- JSON reports use a stable DTO instead of encoding `stats.Stats` directly.
- Time buckets are rebuilt from exact non-empty timestamp counts when stats are merged, so global span drives adaptive bucket size.

## Pitfalls Found

- `go run` does not preserve the child program's exit code directly on Windows; a temporary binary was used to verify exit code `2`.
- The first 8.1 CLI integration used a global accumulator. It was corrected to local per-input stats plus `Merge` to match the task.
- `go test -race ./...` exits with `0xc0000139` for every package in this environment, so no race report is available here.
- JSON `statusClasses` originally risked encoding `null` for empty stats; it now emits stable `1xx` through `5xx` keys.
