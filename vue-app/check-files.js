#!/usr/bin/env node

const fs = require('fs');
const path = require('path');

// 需要检查的文件列表
const requiredFiles = [
  // 根目录文件
  'package.json',
  'vite.config.js',
  'index.html',
  '.npmrc',
  'pnpm-workspace.yaml',
  '.gitignore',
  
  // 源码文件
  'src/main.js',
  'src/App.vue',
  
  // 路由
  'src/router/index.js',
  
  // 状态管理
  'src/stores/system.js',
  'src/stores/dashboard.js',
  'src/stores/message.js',
  'src/stores/routing.js',
  'src/stores/channel.js',
  
  // 工具函数
  'src/utils/request.js',
  
  // 样式文件
  'src/styles/index.scss',
  'src/styles/variables.scss',
  'src/styles/mixins.scss',
  
  // 布局组件
  'src/layout/index.vue',
  
  // 通用组件
  'src/components/PageContainer.vue',
  'src/components/MetricCard.vue',
  'src/components/StatusIndicator.vue',
  'src/components/ChartContainer.vue',
  
  // 页面组件
  'src/views/dashboard/index.vue',
  'src/views/messages/index.vue',
  'src/views/messages/detail.vue',
  'src/views/routing/index.vue',
  'src/views/channels/index.vue',
  'src/views/templates/index.vue',
  'src/views/monitoring/index.vue',
  'src/views/settings/index.vue',
  'src/views/login/index.vue',
  'src/views/error/404.vue'
];

console.log('🔍 检查项目文件完整性...\n');

let missingFiles = [];
let existingFiles = [];

requiredFiles.forEach(file => {
  const filePath = path.join(__dirname, file);
  if (fs.existsSync(filePath)) {
    existingFiles.push(file);
    console.log(`✅ ${file}`);
  } else {
    missingFiles.push(file);
    console.log(`❌ ${file} - 文件不存在`);
  }
});

console.log('\n📊 检查结果:');
console.log(`✅ 存在的文件: ${existingFiles.length}`);
console.log(`❌ 缺失的文件: ${missingFiles.length}`);

if (missingFiles.length > 0) {
  console.log('\n🚨 缺失的文件列表:');
  missingFiles.forEach(file => {
    console.log(`   - ${file}`);
  });
  console.log('\n请创建这些缺失的文件后再次运行项目。');
  process.exit(1);
} else {
  console.log('\n🎉 所有必要文件都存在！项目应该可以正常运行。');
  process.exit(0);
}
