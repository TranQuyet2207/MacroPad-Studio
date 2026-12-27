@echo off
setlocal
cd /d "%~dp0.."
arduino-cli compile --fqbn esp32:esp32:esp32c3:CDCOnBoot=cdc --output-dir firmware/build firmware/MacroPad_USB
