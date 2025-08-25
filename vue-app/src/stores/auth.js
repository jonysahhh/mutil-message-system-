import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '@/utils/request'

export const useAuthStore = defineStore('auth', () => {
  // 状态
  const loading = ref(false)
  const token = ref(localStorage.getItem('token') || '')
  const refreshToken = ref(localStorage.getItem('refreshToken') || '')
  const userInfo = ref(null)
  const permissions = ref([])
  const roles = ref([])

  // 计算属性
  const isAuthenticated = computed(() => !!token.value)
  const isAdmin = computed(() => roles.value.includes('admin'))

  // 方法
  const login = async (credentials) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.post('/api/v1/auth/login', credentials)
      
      // 保存token和用户信息
      token.value = data.token
      refreshToken.value = data.refreshToken
      userInfo.value = data.user
      permissions.value = data.permissions || []
      roles.value = data.roles || []
      
      // 保存到localStorage
      localStorage.setItem('token', data.token)
      localStorage.setItem('refreshToken', data.refreshToken)
      localStorage.setItem('userInfo', JSON.stringify(data.user))
      
      return data
    } catch (error) {
      console.error('登录失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const logout = async () => {
    loading.value = true
    try {
      // 实际API调用
      await request.post('/api/v1/auth/logout')
      
      // 清除本地状态
      clearAuthData()
      
      return { success: true }
    } catch (error) {
      console.error('登出失败:', error)
      // 即使API调用失败，也要清除本地数据
      clearAuthData()
      throw error
    } finally {
      loading.value = false
    }
  }

  const refreshTokens = async () => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/auth/refresh', {
        refreshToken: refreshToken.value
      })
      
      // 更新token
      token.value = data.token
      refreshToken.value = data.refreshToken
      
      // 更新localStorage
      localStorage.setItem('token', data.token)
      localStorage.setItem('refreshToken', data.refreshToken)
      
      return data
    } catch (error) {
      console.error('刷新token失败:', error)
      // 刷新失败，清除认证信息
      clearAuthData()
      throw error
    }
  }

  const getUserInfo = async () => {
    try {
      // 实际API调用
      const data = await request.get('/api/v1/users/profile')
      
      userInfo.value = data
      permissions.value = data.permissions || []
      roles.value = data.roles || []
      
      // 更新localStorage
      localStorage.setItem('userInfo', JSON.stringify(data))
      
      return data
    } catch (error) {
      console.error('获取用户信息失败:', error)
      throw error
    }
  }

  const clearAuthData = () => {
    token.value = ''
    refreshToken.value = ''
    userInfo.value = null
    permissions.value = []
    roles.value = []
    
    // 清除localStorage
    localStorage.removeItem('token')
    localStorage.removeItem('refreshToken')
    localStorage.removeItem('userInfo')
  }

  const hasPermission = (resource, action) => {
    if (isAdmin.value) return true
    
    return permissions.value.some(permission => {
      return permission.resource === resource && permission.action === action
    })
  }

  const hasRole = (role) => {
    return roles.value.includes(role)
  }

  const initializeAuth = () => {
    // 从localStorage恢复用户信息
    const savedUserInfo = localStorage.getItem('userInfo')
    if (savedUserInfo) {
      try {
        const user = JSON.parse(savedUserInfo)
        userInfo.value = user
        permissions.value = user.permissions || []
        roles.value = user.roles || []
      } catch (error) {
        console.error('解析用户信息失败:', error)
        clearAuthData()
      }
    }
  }

  return {
    // 状态
    loading,
    token,
    refreshToken,
    userInfo,
    permissions,
    roles,
    
    // 计算属性
    isAuthenticated,
    isAdmin,
    
    // 方法
    login,
    logout,
    refreshTokens,
    getUserInfo,
    clearAuthData,
    hasPermission,
    hasRole,
    initializeAuth
  }
})
