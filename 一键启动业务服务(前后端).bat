@echo off
chcp 65001 > nul
echo ========================================================
echo  Starting All Business Services (Backend + Frontend)
echo ========================================================

echo.
echo [1/5] Starting Auth Service (port 8081)...
cd backend\auth-service
start "Auth Service" cmd /k "auth-service.exe"

echo [2/5] Starting Proposal Service (port 8082)...
cd ..\proposal-service
start "Proposal Service" cmd /k "proposal-service.exe"

echo [3/5] Starting Chain Interact Service (port 8083)...
cd ..\chain-interact-service
start "Chain Interact Service" cmd /k "chain-interact-service.exe"

echo Waiting for services to register to Nacos (3s)...
ping 127.0.0.1 -n 4 > nul

echo [4/5] Starting Gateway Service (port 8080)...
cd ..\gateway-service
start "Gateway Service" cmd /k "gateway-service.exe"

echo Waiting for Gateway to bind port (2s)...
ping 127.0.0.1 -n 3 > nul

echo [5/5] Starting Frontend...
cd ..\..\frontend
start "Vue Frontend" cmd /k "npm run dev"

echo.
echo ========================================================
echo  All services launched!
echo  Frontend: http://localhost:5173
echo  Admin: admin / 123456
echo  Users: user1~user9 / 123456
echo ========================================================
