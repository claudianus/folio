$ErrorActionPreference = "Stop"
$root = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)
Set-Location $root

$env:PATH = "$env:LOCALAPPDATA\go-sdk\go\bin;$env:USERPROFILE\go\bin;$env:PATH"
$env:CGO_ENABLED = "0"

$key = -join ((1..24) | ForEach-Object { '{0:x}' -f (Get-Random -Max 16) })
if ($env:FOLIO_KEY) { $key = $env:FOLIO_KEY }

go run ./tools/cloak -in packs/macos -out internal/packs/cloaked
go run ./tools/cloak -in packs/windows -out internal/packs/cloaked-win

$ld = "-s -w -X github.com/claudianus/folio/internal/cover.Name=Folio -X github.com/claudianus/folio/internal/cover.Version=3.5.0 -X github.com/claudianus/folio/internal/packs.Key=$key"
New-Item -ItemType Directory -Force -Path dist | Out-Null

function Build($goos, $goarch, $out) {
    $env:GOOS = $goos
    $env:GOARCH = $goarch
    go build -trimpath -ldflags $ld -o $out ./cmd/folio
    Write-Host "wrote $out"
}

Build "windows" "amd64" "dist\Folio.exe"
Build "darwin" "arm64" "dist\Folio-darwin-arm64"
Build "darwin" "amd64" "dist\Folio-darwin-amd64"

Write-Host "single native binaries in dist/ (no runtime, no unpack)"
