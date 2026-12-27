@echo off
setlocal
cd /d "%~dp0"
start "" /wait "bin\MacroPadStudio.exe" --uninstall
if errorlevel 1 pause
