#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""
HTML页面转图片工具
将HTML页面转换为PNG图片
"""

import os
import time
from selenium import webdriver
from selenium.webdriver.chrome.options import Options
from selenium.webdriver.chrome.service import Service
from selenium.webdriver.common.by import By
from selenium.webdriver.support.ui import WebDriverWait
from selenium.webdriver.support import expected_conditions as EC
import logging

# 配置日志
logging.basicConfig(level=logging.INFO, format='%(asctime)s - %(levelname)s - %(message)s')
logger = logging.getLogger(__name__)

class HTMLToImageConverter:
    def __init__(self):
        self.driver = None
        self.setup_driver()
    
    def setup_driver(self):
        """设置Chrome浏览器驱动"""
        try:
            chrome_options = Options()
            chrome_options.add_argument('--headless')  # 无头模式
            chrome_options.add_argument('--no-sandbox')
            chrome_options.add_argument('--disable-dev-shm-usage')
            chrome_options.add_argument('--disable-gpu')
            chrome_options.add_argument('--window-size=1920,1080')  # 设置窗口大小
            chrome_options.add_argument('--force-device-scale-factor=1')  # 设置缩放比例
            chrome_options.add_argument('--high-dpi-support=1')
            chrome_options.add_argument('--device-scale-factor=1')
            
            # 尝试自动查找Chrome驱动
            self.driver = webdriver.Chrome(options=chrome_options)
            logger.info("Chrome驱动初始化成功")
            
        except Exception as e:
            logger.error(f"Chrome驱动初始化失败: {e}")
            logger.info("请确保已安装Chrome浏览器和ChromeDriver")
            raise
    
    def capture_page(self, html_file, output_file, wait_time=3):
        """
        捕获HTML页面截图
        
        Args:
            html_file: HTML文件路径
            output_file: 输出图片文件路径
            wait_time: 等待页面加载时间（秒）
        """
        try:
            # 获取绝对路径
            html_path = os.path.abspath(html_file)
            file_url = f"file:///{html_path.replace(os.sep, '/')}"
            
            logger.info(f"正在加载页面: {html_file}")
            self.driver.get(file_url)
            
            # 等待页面加载
            time.sleep(wait_time)
            
            # 等待页面完全加载
            WebDriverWait(self.driver, 10).until(
                EC.presence_of_element_located((By.TAG_NAME, "body"))
            )
            
            # 执行JavaScript来确保页面完全渲染
            self.driver.execute_script("return document.readyState") == "complete"
            
            # 获取页面总高度
            total_height = self.driver.execute_script("return document.body.scrollHeight")
            
            # 设置窗口大小为页面实际大小
            self.driver.set_window_size(1920, total_height)
            
            # 再次等待确保页面调整完成
            time.sleep(2)
            
            # 截图
            logger.info(f"正在截图保存到: {output_file}")
            self.driver.save_screenshot(output_file)
            
            logger.info(f"截图完成: {output_file}")
            return True
            
        except Exception as e:
            logger.error(f"截图失败 {html_file}: {e}")
            return False
    
    def convert_all_pages(self):
        """转换所有HTML页面为图片"""
        # 定义要转换的HTML文件
        html_files = [
            ('index.html', 'index.png'),
            ('dashboard.html', 'dashboard.png'),
            ('messages.html', 'messages.png'),
            ('routing.html', 'routing.png'),
            ('channels.html', 'channels.png'),
            ('templates.html', 'templates.png'),
            ('monitoring.html', 'monitoring.png')
        ]
        
        # 确保images目录存在
        images_dir = 'images'
        if not os.path.exists(images_dir):
            os.makedirs(images_dir)
            logger.info(f"创建目录: {images_dir}")
        
        success_count = 0
        total_count = len(html_files)
        
        for html_file, image_file in html_files:
            if os.path.exists(html_file):
                output_path = os.path.join(images_dir, image_file)
                if self.capture_page(html_file, output_path):
                    success_count += 1
                else:
                    logger.warning(f"跳过文件: {html_file}")
            else:
                logger.warning(f"文件不存在: {html_file}")
        
        logger.info(f"转换完成: {success_count}/{total_count} 个文件成功")
        return success_count == total_count
    
    def close(self):
        """关闭浏览器驱动"""
        if self.driver:
            self.driver.quit()
            logger.info("浏览器驱动已关闭")

def main():
    """主函数"""
    converter = None
    try:
        logger.info("开始HTML转图片任务")
        converter = HTMLToImageConverter()
        
        # 转换所有页面
        success = converter.convert_all_pages()
        
        if success:
            logger.info("所有页面转换完成！")
        else:
            logger.warning("部分页面转换失败，请检查日志")
            
    except Exception as e:
        logger.error(f"程序执行失败: {e}")
        
    finally:
        if converter:
            converter.close()

if __name__ == "__main__":
    main()
