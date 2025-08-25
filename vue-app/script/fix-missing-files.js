#!/usr/bin/env node

const fs = require('fs');
const path = require('path');

console.log('🔧 修复缺失文件...\n');

// 创建目录的辅助函数
function ensureDir(dirPath) {
  if (!fs.existsSync(dirPath)) {
    fs.mkdirSync(dirPath, { recursive: true });
    console.log(`📁 创建目录: ${dirPath}`);
  }
}

// 创建文件的辅助函数
function createFile(filePath, content) {
  const dir = path.dirname(filePath);
  ensureDir(dir);
  
  if (!fs.existsSync(filePath)) {
    fs.writeFileSync(filePath, content, 'utf8');
    console.log(`📄 创建文件: ${filePath}`);
    return true;
  }
  return false;
}

// 确保所有必要的目录存在
const directories = [
  'src',
  'src/components',
  'src/views',
  'src/views/dashboard',
  'src/views/messages',
  'src/views/routing',
  'src/views/channels',
  'src/views/templates',
  'src/views/monitoring',
  'src/views/settings',
  'src/views/login',
  'src/views/error',
  'src/stores',
  'src/utils',
  'src/styles',
  'src/layout',
  'src/router',
  'public'
];

directories.forEach(dir => {
  ensureDir(path.join(__dirname, dir));
});

// 创建可能缺失的基础文件
const basicFiles = {
  'public/vite.svg': `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" aria-hidden="true" role="img" class="iconify iconify--logos" width="31.88" height="32" preserveAspectRatio="xMidYMid meet" viewBox="0 0 256 257"><defs><linearGradient id="IconifyId1813088fe1fbc01fb466" x1="-.828%" x2="57.636%" y1="7.652%" y2="78.411%"><stop offset="0%" stop-color="#41D1FF"></stop><stop offset="100%" stop-color="#BD34FE"></stop></linearGradient><linearGradient id="IconifyId1813088fe1fbc01fb467" x1="43.376%" x2="50.316%" y1="2.242%" y2="89.03%"><stop offset="0%" stop-color="#FFEA83"></stop><stop offset="8.333%" stop-color="#FFDD35"></stop><stop offset="100%" stop-color="#FFA800"></stop></linearGradient></defs><path fill="url(#IconifyId1813088fe1fbc01fb466)" d="M255.153 37.938L134.897 252.976c-2.483 4.44-8.862 4.466-11.382.048L.875 37.958c-2.746-4.814 1.371-10.646 6.827-9.67l120.385 21.517a6.537 6.537 0 0 0 2.322-.004l117.867-21.483c5.438-.991 9.574 4.796 6.877 9.62Z"></path><path fill="url(#IconifyId1813088fe1fbc01fb467)" d="M185.432.063L96.44 17.501a3.268 3.268 0 0 0-2.634 3.014l-5.474 92.456a3.268 3.268 0 0 0 3.997 3.378l24.777-5.718c2.318-.535 4.413 1.507 3.936 3.838l-7.361 36.047c-.495 2.426 1.782 4.5 4.151 3.78l15.304-4.649c2.372-.72 4.652 1.36 4.15 3.788l-11.698 56.621c-.732 3.542 3.979 5.473 5.943 2.437l1.313-2.028l72.516-144.72c1.215-2.423-.88-5.186-3.54-4.672l-25.505 4.922c-2.396.462-4.435-1.77-3.759-4.114l16.646-57.705c.677-2.35-1.37-4.583-3.769-4.113Z"></path></svg>`,
  
  'src/assets/.gitkeep': '# 静态资源目录\n',
  
  '.env.example': `# 环境变量示例文件
# 复制此文件为 .env.local 并修改相应配置

# API基础URL
VITE_API_BASE_URL=http://localhost:8080/api

# 应用标题
VITE_APP_TITLE=多渠道消息转发系统

# 应用版本
VITE_APP_VERSION=1.0.0

# 是否启用Mock数据
VITE_USE_MOCK=true
`,

  'README-TROUBLESHOOTING.md': `# 故障排除指南

## 常见问题解决方案

### 1. 文件缺失错误
如果遇到文件缺失错误，请运行：
\`\`\`bash
node check-files.js
node fix-missing-files.js
\`\`\`

### 2. 依赖安装失败
\`\`\`bash
# 清理并重新安装
pnpm clean
pnpm install
\`\`\`

### 3. 端口被占用
修改 vite.config.js 中的端口配置：
\`\`\`javascript
server: {
  port: 3001, // 修改为其他端口
}
\`\`\`

### 4. 路由404错误
确保所有页面文件都存在于正确的路径下。

### 5. 样式不生效
检查 src/styles/ 目录下的样式文件是否完整。
`
};

let createdCount = 0;
Object.entries(basicFiles).forEach(([filePath, content]) => {
  if (createFile(path.join(__dirname, filePath), content)) {
    createdCount++;
  }
});

console.log(`\n✅ 修复完成！创建了 ${createdCount} 个文件。`);

if (createdCount > 0) {
  console.log('\n🎉 现在可以尝试重新启动项目了！');
} else {
  console.log('\n✨ 所有文件都已存在，无需修复。');
}
