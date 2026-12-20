@echo off
setlocal
pushd "%~dp0" || exit /b 1
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -File "%CD%\kit\install.ps1" demo
if errorlevel 1 goto end
cd /d "..\order-practice" || goto end
where opencode >nul 2>&1 || goto end
call opencode
:end
pause
popd
