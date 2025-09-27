@echo off
REM CodeRoulette Backend 启动脚本 (Windows)

echo 🚀 启动 CodeRoulette Backend 服务...

REM 检查 Go 环境
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo ❌ Go 未安装，请先安装 Go 1.22+
    pause
    exit /b 1
)

REM 检查依赖
echo 📦 安装依赖...
go mod tidy

REM 构建所有服务
echo 🔨 构建所有服务...
go build -o bin/user.exe ./cmd/user
go build -o bin/match.exe ./cmd/match
go build -o bin/battle.exe ./cmd/battle
go build -o bin/problem.exe ./cmd/problem
go build -o bin/report.exe ./cmd/report
go build -o bin/spectator.exe ./cmd/spectator
go build -o bin/gateway.exe ./cmd/gateway

echo ✅ 构建完成

REM 启动服务
echo 🎯 启动服务...

REM 启动网关服务
echo 启动网关服务 (端口 8080)...
start "Gateway" bin/gateway.exe

REM 启动用户服务
echo 启动用户服务 (端口 8001)...
start "User" bin/user.exe

REM 启动匹配服务
echo 启动匹配服务 (端口 8002)...
start "Match" bin/match.exe

REM 启动对战服务
echo 启动对战服务 (端口 8003)...
start "Battle" bin/battle.exe

REM 启动题目服务
echo 启动题目服务 (端口 8004)...
start "Problem" bin/problem.exe

REM 启动战报服务
echo 启动战报服务 (端口 8005)...
start "Report" bin/report.exe

REM 启动观战服务
echo 启动观战服务 (端口 8006)...
start "Spectator" bin/spectator.exe

echo 🎉 所有服务已启动！
echo.
echo 服务地址：
echo   网关服务: http://localhost:8080
echo   用户服务: http://localhost:8001
echo   匹配服务: http://localhost:8002
echo   对战服务: http://localhost:8003
echo   题目服务: http://localhost:8004
echo   战报服务: http://localhost:8005
echo   观战服务: http://localhost:8006
echo.
echo 按任意键停止所有服务
pause >nul

REM 停止所有服务
echo 🛑 停止所有服务...
taskkill /f /im gateway.exe >nul 2>nul
taskkill /f /im user.exe >nul 2>nul
taskkill /f /im match.exe >nul 2>nul
taskkill /f /im battle.exe >nul 2>nul
taskkill /f /im problem.exe >nul 2>nul
taskkill /f /im report.exe >nul 2>nul
taskkill /f /im spectator.exe >nul 2>nul

echo 所有服务已停止
pause









