@echo off
setlocal
pushd "%~dp0" || exit /b 1
"%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -File "%CD%\kit\install.ps1" %*
set "rc=%errorlevel%"
popd
if "%~1"=="" pause
exit /b %rc%
