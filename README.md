# nmc-log-inspector

`nli` parses Apache Common Log Format access logs for the NMC platform and
produces text or JSON summary reports with filtering and aggregate statistics.

## Features

- Stream Apache CLF logs from files, glob patterns, gzip files, or stdin.
- Filter by time range, status code/class, method, path substring, and path regex.
- Count parsed and malformed lines, status classes, error rate, Top-N paths/IPs,
  response bytes, and time buckets.
- Process multiple files with bounded concurrency and merge deterministic stats.
- Support `--strict` and `--show-malformed` diagnostics.

## Build

```powershell
go build ./...
go build -o .\bin\nli.exe .\cmd\nli
```

## Usage

```powershell
# Text report from one file
go run ./cmd/nli testdata/access.log

# JSON report from multiple files
go run ./cmd/nli --format json "testdata/multi/access-*.log"

# Filter 5xx API traffic
go run ./cmd/nli --status 5xx --path /api testdata/access.log

# Show malformed diagnostics without failing the run
go run ./cmd/nli --show-malformed testdata/malformed.log

# Fail when a malformed line is encountered
go run ./cmd/nli --strict testdata/malformed.log
```

## Verification

Latest verification record: `docs/ai-collab/verify-2026-06-17.md`.

Summary:

- `go build ./...`: pass
- `gofmt`: pass
- `go vet ./...`: pass
- `go test ./...`: pass
- total statement coverage: `81.2%`
- `golangci-lint`: not installed in the current environment

## Demo

Run the PowerShell demo script:

```powershell
.\scripts\demo.ps1
```
