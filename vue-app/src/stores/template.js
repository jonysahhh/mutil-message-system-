import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/utils/request'

export const useTemplateStore = defineStore('template', () => {
  // 状态
  const loading = ref(false)
  const templates = ref([])
  const selectedTemplate = ref(null)
  const previewData = ref(null)
  const pagination = ref({
    currentPage: 1,
    pageSize: 20,
    total: 0
  })

  // 方法
  const getTemplates = async (params = {}) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/templates', { params })
      
      templates.value = data.list || data
      pagination.value.total = data.total || data.length
      
      return data
    } catch (error) {
      console.error('获取模板列表失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const getTemplate = async (templateId) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/templates/${templateId}`)
      
      selectedTemplate.value = data
      
      return data
    } catch (error) {
      console.error('获取模板详情失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const createTemplate = async (templateData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/templates', templateData)
      
      // 添加到本地列表
      templates.value.unshift(data)
      
      return data
    } catch (error) {
      console.error('创建模板失败:', error)
      throw error
    }
  }

  const updateTemplate = async (templateId, updates) => {
    try {
      // 实际API调用
      const data = await request.put(`/api/v1/templates/${templateId}`, updates)
      
      // 更新本地列表
      const index = templates.value.findIndex(template => template.id === templateId)
      if (index !== -1) {
        templates.value[index] = { ...templates.value[index], ...data }
      }
      
      // 更新选中的模板
      if (selectedTemplate.value?.id === templateId) {
        selectedTemplate.value = { ...selectedTemplate.value, ...data }
      }
      
      return data
    } catch (error) {
      console.error('更新模板失败:', error)
      throw error
    }
  }

  const deleteTemplate = async (templateId) => {
    try {
      // 实际API调用
      await request.delete(`/api/v1/templates/${templateId}`)
      
      // 从本地列表移除
      templates.value = templates.value.filter(template => template.id !== templateId)
      
      // 清除选中的模板
      if (selectedTemplate.value?.id === templateId) {
        selectedTemplate.value = null
      }
      
      return { success: true }
    } catch (error) {
      console.error('删除模板失败:', error)
      throw error
    }
  }

  const cloneTemplate = async (templateId, newName) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/templates/${templateId}/clone`, {
        name: newName
      })
      
      // 添加到本地列表
      templates.value.unshift(data)
      
      return data
    } catch (error) {
      console.error('克隆模板失败:', error)
      throw error
    }
  }

  const activateTemplate = async (templateId) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/templates/${templateId}/activate`)
      
      // 更新本地状态
      const index = templates.value.findIndex(template => template.id === templateId)
      if (index !== -1) {
        templates.value[index].status = 'active'
      }
      
      if (selectedTemplate.value?.id === templateId) {
        selectedTemplate.value.status = 'active'
      }
      
      return data
    } catch (error) {
      console.error('激活模板失败:', error)
      throw error
    }
  }

  const deactivateTemplate = async (templateId) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/templates/${templateId}/deactivate`)
      
      // 更新本地状态
      const index = templates.value.findIndex(template => template.id === templateId)
      if (index !== -1) {
        templates.value[index].status = 'inactive'
      }
      
      if (selectedTemplate.value?.id === templateId) {
        selectedTemplate.value.status = 'inactive'
      }
      
      return data
    } catch (error) {
      console.error('停用模板失败:', error)
      throw error
    }
  }

  const previewTemplate = async (templateData, variables = {}) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/templates/preview', {
        template: templateData,
        variables
      })
      
      previewData.value = data
      
      return data
    } catch (error) {
      console.error('预览模板失败:', error)
      throw error
    }
  }

  const validateTemplate = async (templateData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/templates/validate', templateData)
      
      return data
    } catch (error) {
      console.error('验证模板失败:', error)
      throw error
    }
  }

  const getTemplateVariables = async (templateId) => {
    try {
      // 从模板详情中获取变量信息，而不是单独的API端点
      const template = await getTemplate(templateId)

      if (!template || !template.variables) {
        return []
      }

      // 解析variables字段
      let variablesData = []
      if (typeof template.variables === 'string') {
        try {
          const parsedVariables = JSON.parse(template.variables)
          variablesData = Object.entries(parsedVariables).map(([key, value]) => ({
            name: key,
            label: value || key,
            defaultValue: ''
          }))
        } catch (parseError) {
          console.warn('解析模板变量失败:', parseError)
          variablesData = []
        }
      } else if (Array.isArray(template.variables)) {
        variablesData = template.variables
      } else if (typeof template.variables === 'object') {
        variablesData = Object.entries(template.variables).map(([key, value]) => ({
          name: key,
          label: value || key,
          defaultValue: ''
        }))
      }

      return variablesData
    } catch (error) {
      console.error('获取模板变量失败:', error)
      throw error
    }
  }

  const getTemplateUsage = async (templateId, timeRange = '7d') => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/templates/${templateId}/usage`, {
        params: { timeRange }
      })
      
      return data
    } catch (error) {
      console.error('获取模板使用统计失败:', error)
      throw error
    }
  }

  const exportTemplate = async (templateId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/templates/${templateId}/export`, {
        responseType: 'blob'
      })
      
      // 创建下载链接
      const url = window.URL.createObjectURL(new Blob([data]))
      const link = document.createElement('a')
      link.href = url
      link.download = `template_${templateId}.json`
      link.click()
      window.URL.revokeObjectURL(url)
      
      return { success: true }
    } catch (error) {
      console.error('导出模板失败:', error)
      throw error
    }
  }

  const importTemplate = async (fileData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/templates/import', fileData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      })
      
      // 添加到本地列表
      templates.value.unshift(data)
      
      return data
    } catch (error) {
      console.error('导入模板失败:', error)
      throw error
    }
  }

  return {
    // 状态
    loading,
    templates,
    selectedTemplate,
    previewData,
    pagination,
    
    // 方法
    getTemplates,
    getTemplate,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    cloneTemplate,
    activateTemplate,
    deactivateTemplate,
    previewTemplate,
    validateTemplate,
    getTemplateVariables,
    getTemplateUsage,
    exportTemplate,
    importTemplate
  }
})
