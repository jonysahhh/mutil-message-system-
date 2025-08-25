import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/utils/request'

export const useChannelStore = defineStore('channel', () => {
  // 状态
  const loading = ref(false)
  const channels = ref([])
  const selectedChannel = ref(null)
  
  // 方法
  const getChannels = async (params = {}) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/channels', { params })

      channels.value = data.list || data
      return data
    } catch (error) {
      console.error('获取渠道列表失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const getChannelsByType = async (type) => {
    try {
      // 实际API调用
      const data = await request.get('/api/v1/channels/types', {
        params: { type }
      })

      return data
    } catch (error) {
      console.error('按类型获取渠道失败:', error)
      throw error
    }
  }
  
  const getChannelDetail = async (channelId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/channels/${channelId}`)

      selectedChannel.value = data
      return data
    } catch (error) {
      console.error('获取渠道详情失败:', error)
      throw error
    }
  }

  const createChannel = async (channelData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/channels', channelData)

      // 添加到本地列表
      channels.value.unshift(data)

      return data
    } catch (error) {
      console.error('创建渠道失败:', error)
      throw error
    }
  }

  const updateChannel = async (channelId, updates) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/channels/${channelId}`, updates)

      // 更新本地列表
      const index = channels.value.findIndex(c => c.id === channelId)
      if (index !== -1) {
        channels.value[index] = { ...channels.value[index], ...data }
      }

      // 更新选中的渠道
      if (selectedChannel.value?.id === channelId) {
        selectedChannel.value = { ...selectedChannel.value, ...data }
      }

      return data
    } catch (error) {
      console.error('更新渠道失败:', error)
      throw error
    }
  }

  const deleteChannel = async (channelId) => {
    try {
      // 实际API调用
      await request.delete(`/api/v1/channels/${channelId}`)

      // 从本地列表移除
      channels.value = channels.value.filter(c => c.id !== channelId)

      // 清除选中的渠道
      if (selectedChannel.value?.id === channelId) {
        selectedChannel.value = null
      }

      return { success: true }
    } catch (error) {
      console.error('删除渠道失败:', error)
      throw error
    }
  }
  
  const testChannel = async (channelId, testData) => {
    try {
      // 实际API调用
      const result = await request.post(`/api/v1/channels/${channelId}/test`, testData)

      return result
    } catch (error) {
      console.error('测试渠道失败:', error)
      throw error
    }
  }
  

  
  return {
    // 状态
    loading,
    channels,
    selectedChannel,

    // 方法
    getChannels,
    getChannelsByType,
    getChannelDetail,
    createChannel,
    updateChannel,
    deleteChannel,
    testChannel
  }
})
