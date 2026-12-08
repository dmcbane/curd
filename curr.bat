@echo off
rem 'curd get' treats the argument as a keyword even when it names a curd
rem command (curr ls). Change directory only when curd succeeds.
curd get %* > "%TEMP%\vv.tmp" || exit /b 1
set "VV="
set /p VV=<"%TEMP%\vv.tmp"
if not defined VV exit /b 1
cd /D "%VV%"

