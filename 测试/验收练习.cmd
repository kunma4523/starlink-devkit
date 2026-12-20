@echo off
setlocal
pushd "%~dp0..\..\order-practice" || exit /b 2
findstr /x /c:"order-query-v1" .aih-practice >nul || exit /b 2
set "out=%TEMP%\starlink-java-%RANDOM%-%RANDOM%"
mkdir "%out%" || exit /b 2
set "accept="
for /r "%~dp0" %%f in (Acceptance.java) do if exist "%%f" set "accept=%%f"
if not defined accept goto fail
javac -encoding UTF-8 -proc:none -d "%out%" src\main\java\demo\Order.java src\main\java\demo\OrderStatus.java src\main\java\demo\OrderQuery.java src\test\java\demo\OrderQueryTest.java "%accept%" || goto fail
java -cp "%out%" demo.OrderQueryTest || goto fail
java -cp "%out%" check.Acceptance || goto fail
echo PASS
set "rc=0"
goto done
:fail
echo FAILED
set "rc=1"
:done
popd
pause
exit /b %rc%
