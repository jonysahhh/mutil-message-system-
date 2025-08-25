#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
简化版HTML页面转图片工具
使用playwright库进行截图
"""

import os
import asyncio
import logging
from pathlib import Path

# 配置日志
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

async def capture_html_to_image():
    """使用playwright捕获HTML页面为图片"""
    try:
        from playwright.async_api import async_playwright
        
        # 定义要转换的HTML文件
        html_files = [
            ('index.html', 'index.png'),
            ('dashboard.html', 'dashboard.png'),
            ('messages.html', 'messages.png'),
            ('routing.html', 'routing.html'),
            ('channels.html', 'channels.png'),
            ('templates.html', 'templates.png'),
            ('monitoring.html', 'monitoring.png')
        ]
        
        # 确保images目录存在
        images_dir = Path('images')
        images_dir.mkdir(exist_ok=True)
        
        async with async_playwright() as p:
            # 启动浏览器
            browser = await p.chromium.launch(headless=True)
            page = await browser.new_page()
            
            # 设置视口大小
            await page.set_viewport_size({"width": 1920, "height": 1080})
            
            success_count = 0
            
            for html_file, image_file in html_files:
                if os.path.exists(html_file):
                    try:
                        # 获取绝对路径
                        html_path = Path(html_file).absolute()
                        file_url = f"file:///{html_path.as_posix()}"
                        
                        logger.info(f"正在处理: {html_file}")
                        
                        # 加载页面
                        await page.goto(file_url, wait_until='networkidle')
                        
                        # 等待页面完全加载
                        await page.wait_for_timeout(3000)
                        
                        # 截图
                        output_path = images_dir / image_file
                        await page.screenshot(path=str(output_path), full_page=True)
                        
                        logger.info(f"截图完成: {output_path}")
                        success_count += 1
                        
                    except Exception as e:
                        logger.error(f"处理 {html_file} 时出错: {e}")
                else:
                    logger.warning(f"文件不存在: {html_file}")
            
            await browser.close()
            logger.info(f"转换完成: {success_count}/{len(html_files)} 个文件成功")
            
    except ImportError:
        logger.error("请先安装playwright: pip install playwright")
        logger.error("然后运行: playwright install chromium")
        return False
    except Exception as e:
        logger.error(f"截图过程出错: {e}")
        return False
    
    return True

def install_playwright():
    """安装playwright依赖"""
    import subprocess
    import sys
    
    try:
        logger.info("正在安装playwright...")
        subprocess.check_call([sys.executable, "-m", "pip", "install", "playwright"])
        subprocess.check_call([sys.executable, "-m", "playwright", "install", "chromium"])
        logger.info("playwright安装完成")
        return True
    except Exception as e:
        logger.error(f"安装playwright失败: {e}")
        return False

def main():
    """主函数"""
    try:
        # 尝试导入playwright
        try:
            import playwright
        except ImportError:
            logger.info("playwright未安装，正在自动安装...")
            if not install_playwright():
                return
        
        # 运行截图任务
        asyncio.run(capture_html_to_image())
        
    except Exception as e:
        logger.error(f"程序执行失败: {e}")

if __name__ == "__main__":
    main()
