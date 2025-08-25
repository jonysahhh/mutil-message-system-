@echo off
chcp 65001 >nul
echo ========================================
echo 多渠道消息转发系统 HTML转图片工具
echo ========================================
echo.

echo 正在检查Python环境...
python --version >nul 2>&1
if errorlevel 1 (
    echo 错误: 未找到Python环境，请先安装Python
    pause
    exit /b 1
)

echo Python环境检查通过
echo.

echo 正在安装依赖包...
pip install playwright >nul 2>&1
if errorlevel 1 (
    echo 警告: pip安装可能失败，尝试继续...
)

echo 正在安装浏览器...
python -m playwright install chromium >nul 2>&1
if errorlevel 1 (
    echo 警告: 浏览器安装可能失败，尝试继续...
)

echo.
echo 开始转换HTML页面为图片...
echo.

python simple_html_to_image.py

echo.
echo 转换完成！请查看images目录下的图片文件。
echo.
pause
