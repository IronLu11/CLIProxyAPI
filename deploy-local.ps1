[CmdletBinding()]
param(
    [string]$InstallRoot = (Join-Path $env:USERPROFILE '.cli-proxy-api'),
    [switch]$NoRestart
)

$ErrorActionPreference = 'Stop'

$repoRoot = $PSScriptRoot
$binaryDir = Join-Path $InstallRoot 'bin'
$downloadsDir = Join-Path $InstallRoot 'downloads'
$targetBinary = Join-Path $binaryDir 'cli-proxy-api.exe'
$configPath = Join-Path $InstallRoot 'config.yaml'

if (-not (Test-Path -LiteralPath $configPath)) {
    throw "CLIProxyAPI config not found: $configPath"
}

New-Item -ItemType Directory -Force -Path $binaryDir, $downloadsDir | Out-Null

$commit = (git -C $repoRoot rev-parse HEAD).Trim()
$version = (git -C $repoRoot describe --tags --always --dirty).Trim()
$buildDate = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
$stagedBinary = Join-Path $downloadsDir "cli-proxy-api-$($commit.Substring(0, 12)).exe"
$ldflags = "-X main.Version=$version -X main.Commit=$commit -X main.BuildDate=$buildDate"

Write-Host "Building CLIProxyAPI $version ($($commit.Substring(0, 12)))"
& go build -trimpath -ldflags $ldflags -o $stagedBinary ./cmd/server
if ($LASTEXITCODE -ne 0) {
    throw "go build failed with exit code $LASTEXITCODE"
}

if (Test-Path -LiteralPath $targetBinary) {
    $targetPath = (Get-Item -LiteralPath $targetBinary).FullName
    $running = Get-CimInstance Win32_Process | Where-Object {
        $_.ExecutablePath -and $_.ExecutablePath.Equals($targetPath, [StringComparison]::OrdinalIgnoreCase)
    }
    foreach ($process in $running) {
        Stop-Process -Id $process.ProcessId -Force
        Wait-Process -Id $process.ProcessId -ErrorAction SilentlyContinue
    }

    $timestamp = Get-Date -Format 'yyyyMMdd-HHmmss'
    $backupBinary = "$targetBinary.bak-git-$timestamp"
    Move-Item -LiteralPath $targetBinary -Destination $backupBinary
    Write-Host "Previous binary backed up to $backupBinary"
}

Move-Item -LiteralPath $stagedBinary -Destination $targetBinary
Write-Host "Installed Git build at $targetBinary"

if (-not $NoRestart) {
    Start-Process -FilePath $targetBinary `
        -ArgumentList @('-config', $configPath, '--local-model') `
        -WorkingDirectory $InstallRoot `
        -WindowStyle Hidden
    Write-Host 'CLIProxyAPI restarted with --local-model'
}
