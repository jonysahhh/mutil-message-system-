<template>
  <div class="app-layout" :class="{ 'sidebar-collapsed': systemStore.sidebarCollapsed }">
    <!-- 侧边栏 -->
    <aside class="sidebar">
      <div class="sidebar-header">
        <div class="logo">
          <el-icon v-if="!systemStore.sidebarCollapsed" size="24" color="#1890ff">
            <Message />
          </el-icon>
          <span v-if="!systemStore.sidebarCollapsed" class="logo-text">消息转发系统</span>
        </div>
      </div>
      
      <nav class="sidebar-nav">
        <el-menu
          :default-active="$route.path"
          :collapse="systemStore.sidebarCollapsed"
          :unique-opened="true"
          router
          class="sidebar-menu"
        >
          <template v-for="route in menuRoutes" :key="route.path">  
            <el-menu-item
              v-if="!route.meta?.hidden"
              :index="'/' + route.path"
              :class="{ 'is-active': $route.path === route.path }"
            >
              <el-icon>
                <component :is="route.meta?.icon || 'Document'" />
              </el-icon>
              <template #title>{{ route.meta?.title }}</template>
            </el-menu-item>
          </template>
        </el-menu>
      </nav>
    </aside>
    
    <!-- 主内容区 -->
    <div class="main-container">
      <!-- 顶部导航 -->
      <header class="app-header">
        <div class="header-left">
          <el-button
            type="text"
            @click="systemStore.toggleSidebar"
            class="sidebar-toggle"
          >
            <el-icon size="18">
              <Fold v-if="!systemStore.sidebarCollapsed" />
              <Expand v-else />
            </el-icon>
          </el-button>
          
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="currentRoute.meta?.title">
              {{ currentRoute.meta.title }}
            </el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        
        <div class="header-right">
          <el-button
            type="text"
            @click="systemStore.toggleTheme"
            class="theme-toggle"
          >
            <el-icon size="18">
              <Sunny v-if="systemStore.isDark" />
              <Moon v-else />
            </el-icon>
          </el-button>
          
          <el-dropdown trigger="click">
            <div class="user-info">
              <el-avatar :size="32" :src="systemStore.userInfo.avatar">
                {{ systemStore.userInfo.nickname?.charAt(0) }}
              </el-avatar>
              <span class="username">{{ systemStore.userInfo.nickname }}</span>
              <el-icon><ArrowDown /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="handleSystemSettings">
                  <el-icon><Setting /></el-icon>
                  系统设置
                </el-dropdown-item>
                <el-dropdown-item divided @click="handleLogout">
                  <el-icon><SwitchButton /></el-icon>
                  退出登录
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </header>
      
      <!-- 页面内容 -->
      <main class="app-main">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </main>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useSystemStore } from '@/stores/system'
import { useAuthStore } from '@/stores/auth'
import {
  Message, Fold, Expand, Sunny, Moon, ArrowDown,
  House, Guide, Connection, Document, Monitor, Setting, SwitchButton
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const systemStore = useSystemStore()
const authStore = useAuthStore()

// 当前路由
const currentRoute = computed(() => route)

// 菜单路由
const menuRoutes = computed(() => {
  return router.getRoutes().find(r => r.path === '/')?.children || []
})

// 处理系统设置
const handleSystemSettings = () => {
  ElMessage.info('系统设置功能开发中...')
  // 可以跳转到系统设置页面
  // router.push('/system/settings')
}

// 处理退出登录
const handleLogout = async () => {
  try {
    await ElMessageBox.confirm(
      '确定要退出登录吗？',
      '退出确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    
    // 调用退出登录
    await authStore.logout()
    
    ElMessage.success('已退出登录')
    
    // 跳转到登录页
    router.push('/login')
    
  } catch (error) {
    if (error !== 'cancel') {
      console.error('退出登录失败:', error)
      ElMessage.error('退出登录失败，请重试')
    }
  }
}
</script>

<style lang="scss" scoped>
.app-layout {
  display: flex;
  height: 100vh;
  background: var(--el-bg-color-page);
}

.sidebar {
  width: var(--sidebar-width);
  background: var(--el-bg-color);
  border-right: 1px solid var(--el-border-color-lighter);
  transition: width 0.3s ease;
  overflow: hidden;
  
  .sidebar-collapsed & {
    width: var(--sidebar-collapsed-width);
  }
}

.sidebar-header {
  height: var(--header-height);
  display: flex;
  align-items: center;
  padding: 0 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  
  .logo {
    display: flex;
    align-items: center;
    gap: 12px;
    
    .logo-text {
      font-size: 18px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }
}

.sidebar-nav {
  height: calc(100vh - var(--header-height));
  overflow-y: auto;
}

.sidebar-menu {
  border: none;
  
  :deep(.el-menu-item) {
    height: 48px;
    line-height: 48px;
    
    &.is-active {
      background-color: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      border-right: 3px solid var(--el-color-primary);
    }
  }
}

.main-container {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.app-header {
  height: var(--header-height);
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-lighter);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.sidebar-toggle {
  padding: 8px;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.theme-toggle {
  padding: 8px;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px;
  border-radius: 6px;
  cursor: pointer;
  
  &:hover {
    background-color: var(--el-fill-color-light);
  }
  
  .username {
    font-size: 14px;
    color: var(--el-text-color-primary);
  }
}

.app-main {
  flex: 1;
  padding: 20px;
  overflow-y: auto;
  background: var(--el-bg-color-page);
}

// 下拉菜单项样式增强
:deep(.el-dropdown-menu__item) {
  display: flex;
  align-items: center;
  gap: 8px;
  
  .el-icon {
    font-size: 16px;
  }
}

// 响应式设计
@media (max-width: 768px) {
  .app-layout {
    flex-direction: column;
  }
  
  .sidebar {
    width: 100%;
    height: auto;
    order: 2;
    
    .sidebar-collapsed & {
      width: 100%;
    }
  }
  
  .main-container {
    order: 1;
  }
  
  .app-header {
    .header-left {
      .el-breadcrumb {
        display: none;
      }
    }
  }
}
</style>