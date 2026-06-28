$ErrorActionPreference = "Stop"

$repoRoot = Resolve-Path (Join-Path $PSScriptRoot "..")
$tempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("nli-acceptance-" + [System.Guid]::NewGuid().ToString("N"))
$coverageProfile = Join-Path $tempDir "coverage.out"
$binaryPath = Join-Path $tempDir "nli.exe"

function Write-Step {
    param([string]$Name)
    Write-Host ""
    Write-Host "== $Name =="
}

function Invoke-Native {
    param(
        [string]$Name,
        [scriptblock]$Command,
        [int[]]$AllowedExitCodes = @(0)
    )

    Write-Step $Name
    & $Command
    $exitCode = $LASTEXITCODE
    if ($null -eq $exitCode) {
        $exitCode = 0
    }
    if ($AllowedExitCodes -notcontains $exitCode) {
        throw "$Name failed with exit code $exitCode"
    }
}

function Assert-NoOutput {
    param(
        [string]$Name,
        [scriptblock]$Command
    )

    Write-Step $Name
    $output = & $Command
    if ($LASTEXITCODE -ne 0) {
        throw "$Name failed with exit code $LASTEXITCODE"
    }
    if ($output) {
        $output | ForEach-Object { Write-Host $_ }
        throw "$Name produced output"
    }
    Write-Host "pass"
}

New-Item -ItemType Directory -Force -Path $tempDir | Out-Null

try {
    Set-Location $repoRoot

    Invoke-Native "Go version" { go version }

    if (Get-Command openspec -ErrorAction SilentlyContinue) {
        Invoke-Native "OpenSpec validate" { openspec validate nmc-log-inspector }
    } else {
        Write-Step "OpenSpec validate"
        Write-Host "skip: openspec not installed"
    }

    Assert-NoOutput "gofmt check" {
        $goFiles = Get-ChildItem -Recurse -Filter *.go | ForEach-Object { $_.FullName }
        if ($goFiles) {
            gofmt -l $goFiles
        }
    }

    if (Get-Command goimports -ErrorAction SilentlyContinue) {
        Assert-NoOutput "goimports check" {
            $goFiles = Get-ChildItem -Recurse -Filter *.go | ForEach-Object { $_.FullName }
            if ($goFiles) {
                goimports -l $goFiles
            }
        }
    } else {
        Write-Step "goimports check"
        Write-Host "skip: goimports not installed"
    }

    Invoke-Native "go build all packages" { go build ./... }
    Invoke-Native "go build CLI binary in temp dir" { go build -o $binaryPath ./cmd/nli }
    Invoke-Native "go vet" { go vet ./... }

    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
        Invoke-Native "golangci-lint" { golangci-lint run }
    } else {
        Write-Step "golangci-lint"
        Write-Host "skip: golangci-lint not installed"
    }

    Invoke-Native "go test with coverage" { go test ./... "-coverprofile=$coverageProfile" }

    Write-Step "total coverage"
    go tool cover -func $coverageProfile | Select-Object -Last 1
    if ($LASTEXITCODE -ne 0) {
        throw "go tool cover failed with exit code $LASTEXITCODE"
    }

    Write-Step "demo output"
    & (Join-Path $repoRoot "scripts\demo.ps1")
    if ($LASTEXITCODE -ne 0) {
        throw "demo failed with exit code $LASTEXITCODE"
    }

    Write-Step "workspace artifact check"
    $artifacts = Get-ChildItem -Recurse -File |
        Where-Object {
            $_.Name -match '\.(exe|test|out|prof)$' -or
            $_.FullName -match '\\bin\\|\\dist\\|\\build\\'
        } |
        Where-Object {
            $_.FullName -notlike "$tempDir*"
        }
    if ($artifacts) {
        $artifacts | Select-Object FullName, Length, LastWriteTime | Format-Table -AutoSize
        throw "workspace contains generated artifacts"
    }
    Write-Host "pass: no generated binaries or coverage files under the repository"

    Write-Step "screenshot cue"
    Write-Host "All checks above are done. Take a screenshot of this terminal for the training submission."
} finally {
    Set-Location $repoRoot
    if (Test-Path $tempDir) {
        Remove-Item -LiteralPath $tempDir -Recurse -Force
    }
}
