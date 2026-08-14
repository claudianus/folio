@echo off
setlocal
set PATH=%LOCALAPPDATA%\go-sdk\go\bin;%USERPROFILE%\go\bin;%PATH%
set CGO_ENABLED=0
cd /d %~dp0\..
go run ./tools/cloak -in packs/macos -out internal/packs/cloaked
go run ./tools/cloak -in packs/windows -out internal/packs/cloaked-win
if not exist dist mkdir dist
set ld=-s -w -X github.com/claudianus/folio/internal/cover.Name=Folio -X github.com/claudianus/folio/internal/cover.Version=3.5.0
go build -trimpath -ldflags "%ld%" -o dist\Folio.exe .\cmd\folio
set GOOS=darwin
set GOARCH=arm64
go build -trimpath -ldflags "%ld%" -o dist\Folio-darwin-arm64 .\cmd\folio
set GOARCH=amd64
go build -trimpath -ldflags "%ld%" -o dist\Folio-darwin-amd64 .\cmd\folio
echo built dist\
dir dist
