@echo off
chcp 65001 >nul
echo ========================================
echo 多渠道消息转发系统 HTML转图片工具
echo ========================================
echo.

echo 正在检查Node.js环境...
node --version >nul 2>&1
if errorlevel 1 (
    echo ❌ 错误: 未找到Node.js环境
    echo.
    echo 💡 请先安装Node.js:
    echo    1. 访问 https://nodejs.org/
    echo    2. 下载并安装LTS版本
    echo    3. 重新运行此脚本
    echo.
    pause
    exit /b 1
)

echo ✅ Node.js环境检查通过
node --version
echo.

echo 正在检查npm...
npm --version >nul 2>&1
if errorlevel 1 (
    echo ❌ 错误: npm不可用
    pause
    exit /b 1
)

echo ✅ npm检查通过
npm --version
echo.

echo 正在安装依赖包 puppeteer...
echo 注意: 首次安装可能需要几分钟时间下载Chromium
npm install puppeteer
if errorlevel 1 (
    echo ❌ 依赖安装失败
    pause
    exit /b 1
)

echo.
echo ✅ 依赖安装完成
echo.

echo 开始转换HTML页面为图片...
echo.

node html_to_image.js

echo.
if errorlevel 1 (
    echo ❌ 转换过程中出现错误
) else (
    echo ✅ 转换完成！
    echo 📁 请查看 images 目录下的图片文件
)

echo.
pause
