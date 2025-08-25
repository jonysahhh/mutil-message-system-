# pnpm 使用指南

## 🚀 什么是 pnpm？

pnpm（performant npm）是一个快速、节省磁盘空间的包管理器。它通过硬链接和符号链接来共享依赖，避免重复存储相同的包。

## ✨ pnpm 的优势

### 1. 磁盘空间效率
- 所有版本的依赖都存储在一个全局存储中
- 通过硬链接共享，避免重复存储
- 通常比 npm/yarn 节省 50% 以上的磁盘空间

### 2. 安装速度快
- 并行安装依赖
- 智能缓存机制
- 通常比 npm 快 2-3 倍

### 3. 严格的依赖管理
- 避免幽灵依赖（phantom dependencies）
- 只有在 package.json 中声明的依赖才能被访问
- 更安全的依赖解析

### 4. Monorepo 支持
- 原生支持工作空间（workspaces）
- 高效的跨包依赖管理
- 支持过滤和并行执行

## 📦 安装 pnpm

### 使用 npm 安装
```bash
npm install -g pnpm
```

### 使用官方安装脚本
```bash
# Linux/Mac
curl -fsSL https://get.pnpm.io/install.sh | sh -

# Windows PowerShell
iwr https://get.pnpm.io/install.ps1 -useb | iex
```

### 使用 Homebrew (Mac)
```bash
brew install pnpm
```

### 使用 Chocolatey (Windows)
```bash
choco install pnpm
```

## 🛠 基本命令

### 安装依赖
```bash
# 安装所有依赖
pnpm install
# 或简写
pnpm i

# 安装生产依赖
pnpm add <package>

# 安装开发依赖
pnpm add -D <package>

# 安装全局包
pnpm add -g <package>
```

### 运行脚本
```bash
# 运行 package.json 中的脚本
pnpm run <script>
# 或简写（对于常用脚本）
pnpm <script>

# 例如
pnpm dev
pnpm build
pnpm test
```

### 更新依赖
```bash
# 更新所有依赖
pnpm update

# 更新特定包
pnpm update <package>

# 更新到最新版本
pnpm update --latest
```

### 移除依赖
```bash
# 移除依赖
pnpm remove <package>
# 或简写
pnpm rm <package>

# 移除全局包
pnpm remove -g <package>
```

## ⚙️ 配置文件

### .npmrc 配置
项目中的 `.npmrc` 文件包含了 pnpm 的配置选项：

```ini
# 严格的peer依赖检查
strict-peer-dependencies=false

# 自动安装peer依赖
auto-install-peers=true

# 使用符号链接
symlink=true

# 启用hoisting（提升依赖）
hoist=true

# 公共hoisting模式
public-hoist-pattern[]=*eslint*
public-hoist-pattern[]=*prettier*
```

### pnpm-workspace.yaml
工作空间配置文件，用于 monorepo 项目：

```yaml
packages:
  - '.'
  # 如果有子包
  # - 'packages/*'
  # - 'apps/*'
```

## 🔧 项目特定命令

### 开发环境
```bash
# 启动开发服务器
pnpm dev

# 等同于
pnpm run dev
```

### 构建项目
```bash
# 构建生产版本
pnpm build

# 预览构建结果
pnpm preview
```

### 代码检查
```bash
# 运行 ESLint
pnpm lint

# 类型检查（如果配置了 TypeScript）
pnpm type-check
```

### 清理和重装
```bash
# 清理缓存和依赖
pnpm clean

# 重新安装依赖
pnpm reinstall
```

## 🚀 快速启动脚本

项目提供了多个启动脚本：

### Windows
- `start.bat` - 完整的环境检查和启动
- `pnpm-start.bat` - 快速启动（假设环境已配置）

### Linux/Mac
- `start.sh` - 完整的环境检查和启动
- `pnpm-start.sh` - 快速启动（假设环境已配置）

## 📊 性能对比

| 操作 | npm | yarn | pnpm |
|------|-----|------|------|
| 安装速度 | 慢 | 快 | 最快 |
| 磁盘使用 | 高 | 高 | 低 |
| 依赖安全 | 中 | 中 | 高 |
| Monorepo | 差 | 好 | 最好 |

## 🔍 常见问题

### Q: pnpm 与 npm/yarn 兼容吗？
A: 是的，pnpm 完全兼容 npm 的 package.json 格式和大部分命令。

### Q: 如何迁移现有项目到 pnpm？
A: 删除 node_modules 和 lock 文件，然后运行 `pnpm install`。

### Q: pnpm 的存储在哪里？
A: 默认在 `~/.pnpm-store`，可以通过配置修改。

### Q: 如何解决依赖问题？
A: 使用 `pnpm why <package>` 查看依赖关系，使用 `pnpm audit` 检查安全问题。

## 📚 更多资源

- [pnpm 官方文档](https://pnpm.io/)
- [pnpm GitHub](https://github.com/pnpm/pnpm)
- [pnpm vs npm vs yarn 对比](https://pnpm.io/benchmarks)

## 💡 最佳实践

1. **使用 .npmrc 配置** - 为项目设置合适的配置
2. **定期更新** - 保持 pnpm 和依赖的最新版本
3. **使用工作空间** - 对于 monorepo 项目充分利用工作空间功能
4. **监控磁盘使用** - 定期清理不需要的包版本
5. **团队协作** - 确保团队成员都使用相同版本的 pnpm
