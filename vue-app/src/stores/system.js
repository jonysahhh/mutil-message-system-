import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '@/utils/request'

export const useSystemStore = defineStore('system', () => {
  // 系统状态
  const loading = ref(false)
  const theme = ref('light')
  const sidebarCollapsed = ref(false)

  // 系统信息
  const systemInfo = ref({
    version: '1.0.0',
    buildTime: '2024-12-12',
    environment: 'development'
  })

  // 用户信息
  const userInfo = ref({
    id: 1,
    username: 'admin',
    nickname: '系统管理员',
    avatar: '',
    roles: ['admin'],
    permissions: ['*']
  })

  // 系统统计
  const stats = ref({})
  const health = ref({})
  const queues = ref([])
  const config = ref({})

  // 计算属性
  const isDark = computed(() => theme.value === 'dark')
  const isAdmin = computed(() => userInfo.value.roles.includes('admin'))
  
  // 方法
  const initializeSystem = async () => {
    isLoading.value = true
    try {
      // 模拟初始化过程
      await new Promise(resolve => setTimeout(resolve, 1000))
      
      // 从localStorage恢复设置
      const savedTheme = localStorage.getItem('theme')
      if (savedTheme) {
        theme.value = savedTheme
      }
      
      const savedSidebarState = localStorage.getItem('sidebarCollapsed')
      if (savedSidebarState !== null) {
        sidebarCollapsed.value = JSON.parse(savedSidebarState)
      }
      
    } catch (error) {
      console.error('系统初始化失败:', error)
    } finally {
      isLoading.value = false
    }
  }
  
  const toggleTheme = () => {
    theme.value = theme.value === 'light' ? 'dark' : 'light'
    localStorage.setItem('theme', theme.value)
    
    // 切换Element Plus主题
    if (theme.value === 'dark') {
      document.documentElement.classList.add('dark')
    } else {
      document.documentElement.classList.remove('dark')
    }
  }
  
  const toggleSidebar = () => {
    sidebarCollapsed.value = !sidebarCollapsed.value
    localStorage.setItem('sidebarCollapsed', JSON.stringify(sidebarCollapsed.value))
  }
  
  const updateUserInfo = (info) => {
    userInfo.value = { ...userInfo.value, ...info }
  }

  // 系统监控方法
  const getStats = async () => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/system/stats')

      stats.value = data
      return data
    } catch (error) {
      console.error('获取系统统计失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const getHealth = async () => {
    try {
      // 实际API调用
      const data = await request.get('/api/v1/system/health')

      health.value = data
      return data
    } catch (error) {
      console.error('获取系统健康状态失败:', error)
      throw error
    }
  }

  const getQueues = async (queueName = null) => {
    try {
      // 实际API调用
      const url = queueName
        ? `/api/v1/system/queues/${queueName}`
        : '/api/v1/system/queues'
      const data = await request.get(url)

      queues.value = data.list || data
      return data
    } catch (error) {
      console.error('获取队列信息失败:', error)
      throw error
    }
  }

  // 配置管理方法
  const getConfig = async (key = null) => {
    try {
      // 实际API调用
      const url = key
        ? `/api/v1/system/config/${key}`
        : '/api/v1/system/config'
      const data = await request.get(url)

      if (key) {
        config.value[key] = data
      } else {
        config.value = data
      }

      return data
    } catch (error) {
      console.error('获取配置失败:', error)
      throw error
    }
  }

  const updateConfig = async (key, value) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/system/config/${key}`, { value })

      // 更新本地配置
      config.value[key] = value

      return data
    } catch (error) {
      console.error('更新配置失败:', error)
      throw error
    }
  }

  return {
    // 状态
    loading,
    theme,
    sidebarCollapsed,
    systemInfo,
    userInfo,
    stats,
    health,
    queues,
    config,

    // 计算属性
    isDark,
    isAdmin,

    // 方法
    initializeSystem,
    toggleTheme,
    toggleSidebar,
    updateUserInfo,
    getStats,
    getHealth,
    getQueues,
    getConfig,
    updateConfig
  }
})
