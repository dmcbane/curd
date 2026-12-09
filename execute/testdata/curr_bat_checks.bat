@echo off
set "USERPROFILE=Z:\work\profile"
set "PATH=Z:\work;%PATH%"
mkdir "Z:\work\profile" "Z:\work\with space" "Z:\work\home"
curd save ls --dir "Z:\work\with space" || (echo FAIL: save ls & exit /b 1)
curd save --dir "Z:\work\home" || (echo FAIL: save default & exit /b 1)
cd /D Z:\work
call curr ls
if errorlevel 1 (echo FAIL: curr ls status & exit /b 1)
if /I not "%CD%"=="Z:\work\with space" (echo FAIL: curr ls went to %CD% & exit /b 1)
call curr
if errorlevel 1 (echo FAIL: curr status & exit /b 1)
if /I not "%CD%"=="Z:\work\home" (echo FAIL: curr went to %CD% & exit /b 1)
call curr missing 2> Z:\work\msg.txt
if not errorlevel 1 (echo FAIL: curr missing succeeded & exit /b 1)
findstr /C:"does not exist in" Z:\work\msg.txt > nul || (echo FAIL: curr missing message & type Z:\work\msg.txt & exit /b 1)
findstr /C:missing Z:\work\msg.txt > nul || (echo FAIL: curr missing message does not name the keyword & type Z:\work\msg.txt & exit /b 1)
if /I not "%CD%"=="Z:\work\home" (echo FAIL: failed lookup moved to %CD% & exit /b 1)
echo PASS
