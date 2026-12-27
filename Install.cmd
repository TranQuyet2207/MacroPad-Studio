@echo off
setlocal
cd /d "%~dp0"
start "" /wait "bin\MacroPadStudio.exe" --install
if errorlevel 1 pause
