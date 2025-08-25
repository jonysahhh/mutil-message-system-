@echo off
echo ========================================
echo 多渠道消息转发系统 - Vue3前端 (pnpm)
echo ========================================
echo.

echo 检查Node.js环境...
node --version >nul 2>&1
if %errorlevel% neq 0 (
    echo 错误: 未找到Node.js，请先安装Node.js
    echo 下载地址: https://nodejs.org/
    pause
    exit /b 1
)

echo Node.js版本:
node --version

echo.
echo 检查pnpm环境...
pnpm --version >nul 2>&1
if %errorlevel% neq 0 (
    echo 警告: 未找到pnpm，正在安装...
    npm install -g pnpm
    if %errorlevel% neq 0 (
        echo 错误: pnpm安装失败
        echo 请手动安装: npm install -g pnpm
        pause
        exit /b 1
    )
)

echo pnpm版本:
pnpm --version

echo.
echo 检查项目文件完整性...
node check-files.js

if %errorlevel% neq 0 (
    echo 错误: 项目文件不完整
    pause
    exit /b 1
)

echo.
echo 安装依赖包...
pnpm install

if %errorlevel% neq 0 (
    echo 错误: 依赖包安装失败
    pause
    exit /b 1
)

echo.
echo 启动开发服务器...
echo 访问地址: http://localhost:3000
echo 按 Ctrl+C 停止服务器
echo.

pnpm dev

pause
