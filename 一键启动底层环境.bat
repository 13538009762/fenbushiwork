@echo off
chcp 65001 > nul
echo Starting Docker Infrastructure...
cd infrastructure
docker-compose up -d
echo.
echo Docker components started! You can now start the Go backend.
