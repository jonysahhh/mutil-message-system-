import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/utils/request'

export const useRoutingStore = defineStore('routing', () => {
  // 状态
  const loading = ref(false)
  const rules = ref([])
  const selectedRule = ref(null)
  
  // 方法
  const getRules = async (params = {}) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/routing/rules', { params })

      rules.value = data.list || data
      return data
    } catch (error) {
      console.error('获取路由规则失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }
  
  const getRule = async (ruleId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/routing/rules/${ruleId}`)

      selectedRule.value = data
      return data
    } catch (error) {
      console.error('获取规则详情失败:', error)
      throw error
    }
  }

  const createRule = async (ruleData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/routing/rules', ruleData)

      // 添加到本地列表
      rules.value.unshift(data)

      return data
    } catch (error) {
      console.error('创建规则失败:', error)
      throw error
    }
  }

  const updateRule = async (ruleId, updates) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/routing/rules/${ruleId}`, updates)

      // 更新本地列表
      const index = rules.value.findIndex(r => r.id === ruleId)
      if (index !== -1) {
        rules.value[index] = { ...rules.value[index], ...data }
      }

      // 更新选中的规则
      if (selectedRule.value?.id === ruleId) {
        selectedRule.value = { ...selectedRule.value, ...data }
      }

      return data
    } catch (error) {
      console.error('更新规则失败:', error)
      throw error
    }
  }

  const deleteRule = async (ruleId) => {
    try {
      // 实际API调用
      await request.delete(`/api/v1/routing/rules/${ruleId}`)

      // 从本地列表移除
      rules.value = rules.value.filter(r => r.id !== ruleId)

      // 清除选中的规则
      if (selectedRule.value?.id === ruleId) {
        selectedRule.value = null
      }

      return { success: true }
    } catch (error) {
      console.error('删除规则失败:', error)
      throw error
    }
  }

  const enableRule = async (ruleId) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/routing/rules/${ruleId}/enable`)

      // 更新本地状态
      const index = rules.value.findIndex(r => r.id === ruleId)
      if (index !== -1) {
        rules.value[index].enabled = true
      }

      if (selectedRule.value?.id === ruleId) {
        selectedRule.value.enabled = true
      }

      return data
    } catch (error) {
      console.error('启用规则失败:', error)
      throw error
    }
  }

  const disableRule = async (ruleId) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/routing/rules/${ruleId}/disable`)

      // 更新本地状态
      const index = rules.value.findIndex(r => r.id === ruleId)
      if (index !== -1) {
        rules.value[index].enabled = false
      }

      if (selectedRule.value?.id === ruleId) {
        selectedRule.value.enabled = false
      }

      return data
    } catch (error) {
      console.error('禁用规则失败:', error)
      throw error
    }
  }
  
  const testRule = async (ruleData, testData) => {
    try {
      // 实际API调用
      const result = await request.post('/api/v1/routing/rules/test', {
        rule: ruleData,
        testData
      })

      return result
    } catch (error) {
      console.error('测试规则失败:', error)
      throw error
    }
  }
  
  return {
    // 状态
    loading,
    rules,
    selectedRule,

    // 方法
    getRules,
    getRule,
    createRule,
    updateRule,
    deleteRule,
    enableRule,
    disableRule,
    testRule
  }
})
