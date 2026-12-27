@echo off
setlocal
cd /d "%~dp0.."
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
set "GOTOOLCHAIN=local"
go test -buildvcs=false -mod=vendor ./... || exit /b 1
go build -buildvcs=false -mod=vendor -trimpath -ldflags="-s -w -H windowsgui" -o bin/MacroPadStudio.exe . || exit /b 1
echo Built bin\MacroPadStudio.exe
