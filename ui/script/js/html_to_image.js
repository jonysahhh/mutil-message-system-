const puppeteer = require('puppeteer');
const fs = require('fs');
const path = require('path');

/**
 * HTML页面转图片工具 - Node.js版本
 */
class HTMLToImageConverter {
    constructor() {
        this.browser = null;
    }

    async init() {
        console.log('正在启动浏览器...');
        this.browser = await puppeteer.launch({
            headless: true,
            args: [
                '--no-sandbox',
                '--disable-setuid-sandbox',
                '--disable-dev-shm-usage',
                '--disable-gpu'
            ]
        });
        console.log('浏览器启动成功');
    }

    async captureHTML(htmlFile, outputFile) {
        try {
            const page = await this.browser.newPage();
            
            // 设置视口大小
            await page.setViewport({
                width: 1920,
                height: 1080,
                deviceScaleFactor: 1
            });

            // 获取HTML文件的绝对路径
            const htmlPath = path.resolve(htmlFile);
            const fileUrl = `file://${htmlPath}`;

            console.log(`正在加载页面: ${htmlFile}`);
            
            // 加载页面
            await page.goto(fileUrl, {
                waitUntil: 'networkidle0',
                timeout: 30000
            });

            // 等待页面完全渲染
            await page.waitForTimeout(3000);

            // 截图
            console.log(`正在截图: ${outputFile}`);
            await page.screenshot({
                path: outputFile,
                fullPage: true,
                type: 'png'
            });

            await page.close();
            console.log(`截图完成: ${outputFile}`);
            return true;

        } catch (error) {
            console.error(`截图失败 ${htmlFile}:`, error.message);
            return false;
        }
    }

    async convertAllPages() {
        // 定义要转换的HTML文件
        const htmlFiles = [
            { html: 'index.html', image: 'index.png' },
            { html: 'dashboard.html', image: 'dashboard.png' },
            { html: 'messages.html', image: 'messages.png' },
            { html: 'routing.html', image: 'routing.png' },
            { html: 'channels.html', image: 'channels.png' },
            { html: 'templates.html', image: 'templates.png' },
            { html: 'monitoring.html', image: 'monitoring.png' }
        ];

        // 确保images目录存在
        const imagesDir = 'images';
        if (!fs.existsSync(imagesDir)) {
            fs.mkdirSync(imagesDir);
            console.log(`创建目录: ${imagesDir}`);
        }

        let successCount = 0;
        const totalCount = htmlFiles.length;

        for (const { html, image } of htmlFiles) {
            if (fs.existsSync(html)) {
                const outputPath = path.join(imagesDir, image);
                const success = await this.captureHTML(html, outputPath);
                if (success) {
                    successCount++;
                }
            } else {
                console.warn(`文件不存在: ${html}`);
            }
        }

        console.log(`\n转换完成: ${successCount}/${totalCount} 个文件成功`);
        return successCount === totalCount;
    }

    async close() {
        if (this.browser) {
            await this.browser.close();
            console.log('浏览器已关闭');
        }
    }
}

async function main() {
    const converter = new HTMLToImageConverter();
    
    try {
        console.log('========================================');
        console.log('多渠道消息转发系统 HTML转图片工具');
        console.log('========================================\n');

        await converter.init();
        const success = await converter.convertAllPages();
        
        if (success) {
            console.log('\n✅ 所有页面转换完成！');
            console.log('📁 图片已保存到 images 目录');
        } else {
            console.log('\n⚠️  部分页面转换失败，请检查日志');
        }

    } catch (error) {
        console.error('程序执行失败:', error.message);
        
        if (error.message.includes('puppeteer')) {
            console.log('\n💡 解决方案:');
            console.log('1. 安装Node.js: https://nodejs.org/');
            console.log('2. 运行: npm install puppeteer');
            console.log('3. 重新运行此脚本');
        }
        
    } finally {
        await converter.close();
    }
}

// 检查依赖
try {
    require('puppeteer');
    main();
} catch (error) {
    console.log('========================================');
    console.log('多渠道消息转发系统 HTML转图片工具');
    console.log('========================================\n');
    console.error('❌ 缺少依赖: puppeteer');
    console.log('\n💡 请先安装依赖:');
    console.log('npm install puppeteer');
    console.log('\n然后重新运行: node html_to_image.js');
}
