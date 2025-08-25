import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/utils/request'

export const useUserStore = defineStore('user', () => {
  // 状态
  const loading = ref(false)
  const users = ref([])
  const selectedUser = ref(null)
  const pagination = ref({
    currentPage: 1,
    pageSize: 20,
    total: 0
  })

  // 方法
  const getUsers = async (params = {}) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/users', { params })
      
      users.value = data.list || data
      pagination.value.total = data.total || data.length
      
      return data
    } catch (error) {
      console.error('获取用户列表失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const getUser = async (userId) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/users/${userId}`)
      
      selectedUser.value = data
      
      return data
    } catch (error) {
      console.error('获取用户详情失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const createUser = async (userData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/users', userData)
      
      // 添加到本地列表
      users.value.unshift(data)
      
      return data
    } catch (error) {
      console.error('创建用户失败:', error)
      throw error
    }
  }

  const updateUser = async (userId, updates) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/users/${userId}`, updates)
      
      // 更新本地列表
      const index = users.value.findIndex(user => user.id === userId)
      if (index !== -1) {
        users.value[index] = { ...users.value[index], ...data }
      }
      
      // 更新选中的用户
      if (selectedUser.value?.id === userId) {
        selectedUser.value = { ...selectedUser.value, ...data }
      }
      
      return data
    } catch (error) {
      console.error('更新用户失败:', error)
      throw error
    }
  }

  const deleteUser = async (userId) => {
    try {
      // 实际API调用
      await request.delete(`/api/v1/users/${userId}`)
      
      // 从本地列表移除
      users.value = users.value.filter(user => user.id !== userId)
      
      // 清除选中的用户
      if (selectedUser.value?.id === userId) {
        selectedUser.value = null
      }
      
      return { success: true }
    } catch (error) {
      console.error('删除用户失败:', error)
      throw error
    }
  }

  const getProfile = async () => {
    try {
      // 实际API调用
      const data = await request.get('/api/v1/users/profile')
      
      return data
    } catch (error) {
      console.error('获取个人资料失败:', error)
      throw error
    }
  }

  const updateProfile = async (profileData) => {
    try {
      // 实际API调用
      const data = await request.put('/api/v1/users/profile', profileData)
      
      return data
    } catch (error) {
      console.error('更新个人资料失败:', error)
      throw error
    }
  }

  const changePassword = async (passwordData) => {
    try {
      // 实际API调用
      const data = await request.put('/api/v1/users/password', passwordData)
      
      return data
    } catch (error) {
      console.error('修改密码失败:', error)
      throw error
    }
  }

  const resetUserPassword = async (userId, newPassword) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/users/${userId}/password`, {
        newPassword
      })
      
      return data
    } catch (error) {
      console.error('重置用户密码失败:', error)
      throw error
    }
  }

  const toggleUserStatus = async (userId, enabled) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/users/${userId}/status`, {
        enabled
      })
      
      // 更新本地列表
      const index = users.value.findIndex(user => user.id === userId)
      if (index !== -1) {
        users.value[index].enabled = enabled
      }
      
      return data
    } catch (error) {
      console.error('切换用户状态失败:', error)
      throw error
    }
  }

  const assignRoles = async (userId, roleIds) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/users/${userId}/roles`, {
        roleIds
      })
      
      // 更新本地列表
      const index = users.value.findIndex(user => user.id === userId)
      if (index !== -1) {
        users.value[index].roles = data.roles
      }
      
      return data
    } catch (error) {
      console.error('分配角色失败:', error)
      throw error
    }
  }

  const getUserRoles = async (userId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/users/${userId}/roles`)
      
      return data
    } catch (error) {
      console.error('获取用户角色失败:', error)
      throw error
    }
  }

  const getUserPermissions = async (userId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/users/${userId}/permissions`)
      
      return data
    } catch (error) {
      console.error('获取用户权限失败:', error)
      throw error
    }
  }

  return {
    // 状态
    loading,
    users,
    selectedUser,
    pagination,
    
    // 方法
    getUsers,
    getUser,
    createUser,
    updateUser,
    deleteUser,
    getProfile,
    updateProfile,
    changePassword,
    resetUserPassword,
    toggleUserStatus,
    assignRoles,
    getUserRoles,
    getUserPermissions
  }
})
