$ErrorActionPreference = "Stop"

Write-Host "== Text report =="
go run ./cmd/nli testdata/access.log

Write-Host ""
Write-Host "== JSON report from multi-file glob =="
go run ./cmd/nli --format json --top 3 "testdata/multi/access-*.log"

Write-Host ""
Write-Host "== Filtered 5xx API report =="
go run ./cmd/nli --status 5xx --path /api testdata/access.log

Write-Host ""
Write-Host "== Malformed diagnostics =="
$diagFile = New-TemporaryFile
$malformedReport = go run ./cmd/nli --show-malformed testdata/malformed.log 2> $diagFile
Get-Content $diagFile | ForEach-Object { Write-Host $_ }
$malformedReport | ForEach-Object { Write-Host $_ }
Remove-Item -LiteralPath $diagFile -Force

Write-Host ""
Write-Host "== Strict mode expected failure =="
$strictOutput = go run ./cmd/nli --strict testdata/malformed.log 2>&1
$strictCode = $LASTEXITCODE
$strictOutput | ForEach-Object { Write-Host $_ }
if ($strictCode -eq 0) {
    throw "strict mode unexpectedly succeeded"
}
Write-Host "strict mode failed as expected (go run wrapper exit code: $strictCode)"
exit 0
