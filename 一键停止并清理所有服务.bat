@echo off
chcp 65001 > nul
echo ========================================================
echo Stopping All Services and Cleaning Up Environment
echo ========================================================

echo 1. Closing Frontend and Backend Windows...
taskkill /fi "WINDOWTITLE eq Gateway Service*" /t /f >nul 2>&1
taskkill /fi "WINDOWTITLE eq Auth Service*" /t /f >nul 2>&1
taskkill /fi "WINDOWTITLE eq Proposal Service*" /t /f >nul 2>&1
taskkill /fi "WINDOWTITLE eq Chain Interact Service*" /t /f >nul 2>&1
taskkill /fi "WINDOWTITLE eq Vue Frontend*" /t /f >nul 2>&1

:: Forcefully close any remaining service executables and node
taskkill /f /im auth-service.exe /im proposal-service.exe /im chain-interact-service.exe /im gateway-service.exe /im node.exe >nul 2>&1
taskkill /im "go.exe" /t /f >nul 2>&1

echo 2. Shutting down Docker Infrastructure...
cd infrastructure
docker-compose down

echo.
echo ========================================================
echo All services stopped, memory and ports released!
echo ========================================================
