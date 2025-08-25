@echo off
chcp 65001 >nul
echo ========================================
echo 多渠道消息转发系统 - 批量打开页面
echo ========================================
echo.

echo 正在打开所有HTML页面，请依次截图保存到images目录...
echo.

echo 📋 截图清单：
echo 1. index.html → images/index.png
echo 2. dashboard.html → images/dashboard.png  
echo 3. messages.html → images/messages.png
echo 4. routing.html → images/routing.png
echo 5. channels.html → images/channels.png
echo 6. templates.html → images/templates.png
echo 7. monitoring.html → images/monitoring.png
echo.

echo 💡 截图方法：
echo - Chrome/Edge: F12 → Ctrl+Shift+P → 输入"screenshot" → 选择"Capture full size screenshot"
echo - Firefox: F12 → 点击"..." → "Take a screenshot" → "Save full page"
echo.

echo 正在打开页面...
timeout /t 3 /nobreak >nul

start "" "index.html"
timeout /t 2 /nobreak >nul

start "" "dashboard.html"
timeout /t 2 /nobreak >nul

start "" "messages.html"
timeout /t 2 /nobreak >nul

start "" "routing.html"
timeout /t 2 /nobreak >nul

start "" "channels.html"
timeout /t 2 /nobreak >nul

start "" "templates.html"
timeout /t 2 /nobreak >nul

start "" "monitoring.html"

echo.
echo ✅ 所有页面已在浏览器中打开
echo 📸 请依次对每个页面进行全页面截图
echo 💾 将截图保存到 images 目录，按照上述命名规范
echo.
echo 📖 详细截图指南请查看：手动截图指南.md
echo.
pause
