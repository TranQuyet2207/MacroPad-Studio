# User Setup source

Place this folder inside the original MacroPad-Studio V2.0 source tree. The original EXE and Arduino sketch are embedded byte-for-byte, with a SHA-256 integrity check on the application payload.

From project root run with Go 1.25.5 and the V2.0 vendored dependencies:
```powershell
go test -mod=vendor ./personal-setup
$env:GOOS = "windows"
$env:GOARCH = "amd64"
$env:CGO_ENABLED = "0"
go build -buildvcs=false -mod=vendor -trimpath -ldflags="-s -w -H windowsgui" -o MacroPad_Studio_Setup.exe ./personal-setup
```

The .syso contains icon and asInvoker/Common Controls v6 manifest, built with rsrc v0.10.2. For regeneration:
```
rsrc -arch amd64 -manifest personal-setup/manifest.xml -ico scripts/studio.ico -o personal-setup/setup_windows_amd64.syso
```
If replacing the application payload, update the expected SHA-256 in payload.go and test against the new bin/MacroPadStudio.exe.

Verified on Linux: all 3 setup tests, Windows x64 build/vet/test compilation, byte-for-byte payload check and ZIP integrity. Windows UI, setup flow, Chrome/Edge opening, clipboard and real installation require Windows verification. Task dialog has fallback MessageBox prompts. Core application is unchanged.
