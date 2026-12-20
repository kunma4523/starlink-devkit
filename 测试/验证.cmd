@echo off
setlocal
pushd "%~dp0.." || exit /b 1
set "XDG_CONFIG_HOME=%TEMP%\starlink-test-%RANDOM%-%RANDOM%"
if exist "%XDG_CONFIG_HOME%" exit /b 2
set "run=%XDG_CONFIG_HOME%\aih\starlink\starlink.cmd"
set "installer=%CD%\kit\install.ps1"
set "ps=%SystemRoot%\System32\WindowsPowerShell\v1.0\powershell.exe"
"%ps%" -NoProfile -File "%installer%" preview || goto fail
if exist "%XDG_CONFIG_HOME%" goto fail
"%ps%" -NoProfile -File "%installer%" install || goto fail
"%ps%" -NoProfile -File "%installer%" check || goto fail
"%ps%" -NoProfile -File "%installer%" install || goto fail
call "%run%" mine > "%XDG_CONFIG_HOME%\tasks.txt" || goto fail
findstr "SAT-M101" "%XDG_CONFIG_HOME%\tasks.txt" >nul || goto fail
findstr "SAT-M107 SAT-M108" "%XDG_CONFIG_HOME%\tasks.txt" >nul && goto fail
call "%run%" context bugfix || goto fail
call "%run%" role reviewer || goto fail
call "%run%" version || goto fail
call "%run%" start 1 || goto fail
"%ps%" -NoProfile -File "%installer%" rollback || goto fail
if exist "%run%" goto fail
echo PASS
popd
pause
exit /b 0
:fail
echo FAILED. Check %XDG_CONFIG_HOME%
popd
pause
exit /b 1
