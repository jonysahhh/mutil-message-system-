@echo off
echo ========================================
echo 多渠道消息转发系统 - Vue3前端 (pnpm快速启动)
echo ========================================
echo.

REM 检查是否已安装pnpm
pnpm --version >nul 2>&1
if %errorlevel% neq 0 (
    echo 正在安装pnpm...
    npm install -g pnpm
    if %errorlevel% neq 0 (
        echo 错误: pnpm安装失败
        pause
        exit /b 1
    )
)

echo pnpm版本: 
pnpm --version

echo.
echo 快速安装依赖并启动...
pnpm install && pnpm dev

pause
