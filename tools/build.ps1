# Run in PowerShell with Go and an x64 MinGW-w64 gcc on PATH.
param([switch]$OpenGL)
$ErrorActionPreference = "Stop"
Set-Location (Split-Path -Parent $PSScriptRoot)
$env:CGO_ENABLED = "1"
New-Item -ItemType Directory -Force build,server/build | Out-Null
function Check-Go { if ($LASTEXITCODE -ne 0) { throw "Go command failed: $LASTEXITCODE" } }
go vet ./...
Check-Go
if ($OpenGL) {
    go build -o "build/Shaiya GX.exe" ./cmd/shaiya
    Check-Go
} else {
    $msys = if ($env:GX_MSYS2_ROOT) { $env:GX_MSYS2_ROOT } else { "C:\msys64" }
    $launcher = Join-Path $msys "msys2_shell.cmd"
    if (-not (Test-Path $launcher)) { throw "Install MSYS2 UCRT64 or set GX_MSYS2_ROOT to its installation directory." }
    $env:GX_BGFX_OUTPUT = "build/client"
    & $launcher -defterm -no-start -here -use-full-path -ucrt64 -c "./tools/build-bgfx-probe.sh --client"
    Check-Go
}
foreach ($program in @("shaiyacli", "assets")) {
    go build -o "build/$program.exe" "./cmd/$program"
    Check-Go
}
Push-Location .
try {
    & ./server/tools/build.ps1
    Check-Go
} finally {
    Pop-Location
}
go test ./...
Check-Go
