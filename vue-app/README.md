# 多渠道消息转发系统 - Vue3前端

基于Vue3 + Element Plus + Pinia + Vue Router构建的现代化前端界面。

## 技术栈

- **Vue 3.4** - 渐进式JavaScript框架
- **Element Plus 2.4** - Vue 3组件库
- **Pinia 2.1** - Vue状态管理
- **Vue Router 4.2** - Vue路由管理
- **Axios 1.6** - HTTP请求库
- **ECharts 5.4** - 数据可视化图表
- **Vite 5.0** - 前端构建工具
- **SCSS** - CSS预处理器

## 功能特性

### 🏠 仪表盘
- 核心指标卡片展示
- 实时监控图表
- 快捷操作面板
- 最近活动记录

### 📨 消息管理
- 多维度筛选查询
- 消息列表和详情
- 批量操作功能
- 数据导出功能

### 🎯 路由配置
- 可视化规则配置
- 拖拽排序支持
- 规则测试功能
- 条件逻辑配置

### 📡 渠道管理
- 渠道状态监控
- 配置管理界面
- 渠道测试功能
- 实时状态更新

### 📋 模板管理
- 模板分类管理
- 实时预览功能
- 变量插入支持
- 测试发送功能

### 📊 监控中心
- 实时监控图表
- 告警管理列表
- 性能分析面板
- 系统健康检查

## 项目结构

```
src/
├── components/          # 通用组件
│   ├── PageContainer.vue    # 页面容器
│   ├── MetricCard.vue       # 指标卡片
│   ├── StatusIndicator.vue  # 状态指示器
│   └── ChartContainer.vue   # 图表容器
├── layout/             # 布局组件
│   └── index.vue           # 主布局
├── stores/             # Pinia状态管理
│   ├── system.js           # 系统状态
│   ├── dashboard.js        # 仪表盘状态
│   ├── message.js          # 消息管理状态
│   └── routing.js          # 路由配置状态
├── views/              # 页面组件
│   ├── dashboard/          # 仪表盘
│   ├── messages/           # 消息管理
│   ├── routing/            # 路由配置
│   ├── channels/           # 渠道管理
│   ├── templates/          # 模板管理
│   ├── monitoring/         # 监控中心
│   └── error/              # 错误页面
├── styles/             # 样式文件
│   ├── index.scss          # 全局样式
│   ├── variables.scss      # 样式变量
│   └── mixins.scss         # 样式混入
├── utils/              # 工具函数
│   └── request.js          # HTTP请求封装
├── router/             # 路由配置
│   └── index.js
├── App.vue             # 根组件
└── main.js             # 入口文件
```

## 快速开始

### 环境要求

- Node.js >= 16.0.0
- pnpm >= 7.0.0

### 安装pnpm

```bash
# 使用npm安装pnpm
npm install -g pnpm

# 或使用官方安装脚本
curl -fsSL https://get.pnpm.io/install.sh | sh -

# Windows用户可以使用PowerShell
iwr https://get.pnpm.io/install.ps1 -useb | iex
```

### 安装依赖

```bash
# 使用pnpm安装依赖
pnpm install

# 或简写
pnpm i
```

### 开发环境

```bash
# 启动开发服务器
pnpm dev

# 或使用完整命令
pnpm run dev
```

访问 http://localhost:3000

### 生产构建

```bash
# 构建生产版本
pnpm build

# 或使用完整命令
pnpm run build
```

### 预览构建结果

```bash
# 预览生产构建
pnpm preview

# 或使用完整命令
pnpm run preview
```

## 开发指南

### 组件开发

1. **通用组件**：放在 `src/components/` 目录下
2. **页面组件**：放在 `src/views/` 目录下
3. **布局组件**：放在 `src/layout/` 目录下

### 状态管理

使用Pinia进行状态管理，每个模块对应一个store文件：

```javascript
// 示例：创建新的store
import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useExampleStore = defineStore('example', () => {
  const data = ref([])
  
  const loadData = async () => {
    // 加载数据逻辑
  }
  
  return {
    data,
    loadData
  }
})
```

### 样式规范

1. 使用SCSS预处理器
2. 遵循BEM命名规范
3. 使用CSS变量定义主题色彩
4. 响应式设计优先

### API接口

所有API请求通过 `src/utils/request.js` 统一处理：

```javascript
import request from '@/utils/request'

// GET请求
const getData = () => request.get('/api/data')

// POST请求
const postData = (data) => request.post('/api/data', data)
```

### pnpm特性

本项目使用pnpm作为包管理器，享受以下优势：

- **磁盘空间效率** - 通过硬链接共享依赖，节省磁盘空间
- **安装速度快** - 并行安装和缓存机制
- **严格的依赖管理** - 避免幽灵依赖问题
- **Monorepo支持** - 原生支持工作空间

## 配置说明

### 环境变量

创建 `.env.local` 文件配置环境变量：

```bash
# API基础URL
VITE_API_BASE_URL=http://localhost:8080/api

# 应用标题
VITE_APP_TITLE=多渠道消息转发系统
```

### 代理配置

开发环境API代理配置在 `vite.config.js` 中：

```javascript
server: {
  proxy: {
    '/api': {
      target: 'http://localhost:8080',
      changeOrigin: true,
      rewrite: (path) => path.replace(/^\/api/, '')
    }
  }
}
```

## 部署说明

### Docker部署

```dockerfile
FROM nginx:alpine
COPY dist/ /usr/share/nginx/html/
COPY nginx.conf /etc/nginx/nginx.conf
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
```

### Nginx配置

```nginx
server {
    listen 80;
    server_name localhost;
    root /usr/share/nginx/html;
    index index.html;
    
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## 故障排除

### 常见问题

#### 1. 文件缺失错误
```bash
# 检查文件完整性
pnpm check-files

# 自动修复缺失文件
node fix-missing-files.js
```

#### 2. 依赖安装失败
```bash
# 清理并重新安装
pnpm clean
pnpm reinstall
```

#### 3. 端口被占用
修改 `vite.config.js` 中的端口配置

#### 4. pnpm 命令不存在
```bash
# 安装 pnpm
npm install -g pnpm
```

更多问题请查看 `README-TROUBLESHOOTING.md`

## 浏览器支持

- Chrome >= 87
- Firefox >= 78
- Safari >= 14
- Edge >= 88

## 许可证

MIT License

## 贡献指南

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 打开 Pull Request
