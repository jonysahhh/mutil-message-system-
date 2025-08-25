import { defineStore } from 'pinia'
import { ref } from 'vue'
import request from '@/utils/request'

export const useMessageStore = defineStore('message', () => {
  // 状态
  const loading = ref(false)
  const messages = ref([])
  const messageDetail = ref({})
  const filters = ref({})
  const pagination = ref({
    currentPage: 1,
    pageSize: 20,
    total: 0
  })
  
  // 方法
  const getMessages = async (params = {}) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get('/api/v1/messages', { params })

      messages.value = data.list || data
      pagination.value.total = data.total || data.length

      return data
    } catch (error) {
      console.error('获取消息列表失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }
  
  const getMessageDetail = async (messageId) => {
    loading.value = true
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/messages/${messageId}`)

      messageDetail.value = data.message || data

      return data
    } catch (error) {
      console.error('获取消息详情失败:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  const getSendRecords = async (messageId) => {
    try {
      // 实际API调用
      const data = await request.get(`/api/v1/messages/${messageId}/records`)

      return data
    } catch (error) {
      console.error('获取发送记录失败:', error)
      throw error
    }
  }
  
  const resendMessage = async (messageId) => {
    try {
      // 实际API调用
      const data = await request.post(`/api/v1/messages/${messageId}/resend`)

      return data
    } catch (error) {
      console.error('重发消息失败:', error)
      throw error
    }
  }

  const batchResendMessages = async (messageIds) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/messages/batch/resend', { messageIds })

      return data
    } catch (error) {
      console.error('批量重发消息失败:', error)
      throw error
    }
  }

  const sendMessage = async (messageData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/messages', messageData)

      return data
    } catch (error) {
      console.error('发送消息失败:', error)
      throw error
    }
  }

  const sendBatchMessages = async (messagesData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/messages/batch', messagesData)

      return data
    } catch (error) {
      console.error('批量发送消息失败:', error)
      throw error
    }
  }

  const importMessages = async (fileData) => {
    try {
      // 实际API调用
      const data = await request.post('/api/v1/messages/import', fileData, {
        headers: {
          'Content-Type': 'multipart/form-data'
        }
      })

      return data
    } catch (error) {
      console.error('导入消息失败:', error)
      throw error
    }
  }
  
  const downloadImportTemplate = async (format = 'excel') => {
    try {
      const response = await request.get('/api/v1/messages/import/template', {
        params: { format },
        responseType: 'blob' // Important for file downloads
      });
      return response;
    } catch (error) {
      console.error('下载导入模板失败:', error);
      throw error;
    }
  };

    const deleteMessage = async (messageId) => {
    try {
      return await request.delete(`/api/v1/messages/${messageId}`);
    } catch (error) {
      console.error('删除消息失败:', error);
      throw error;
    }
  };

  const batchDeleteMessages = async (messageIds) => {
    try {
      return await request.post('/api/v1/messages/batch/delete', { message_ids: messageIds });
    } catch (error) {
      console.error('批量删除消息失败:', error);
      throw error;
    }
  };

  const exportMessages = async (params) => {
    try {
      const response = await request.get('/api/v1/messages/export', {
        params,
        responseType: 'blob',
      });
      // Handle file download
      const blob = new Blob([response.data], { type: response.headers['content-type'] });
      const link = document.createElement('a');
      link.href = window.URL.createObjectURL(blob);
      const contentDisposition = response.headers['content-disposition'];
      let filename = 'messages.csv';
      if (contentDisposition) {
        const filenameMatch = contentDisposition.match(/filename="?(.+)"?/i);
        if (filenameMatch && filenameMatch.length > 1) {
          filename = decodeURIComponent(filenameMatch[1]);
        }
      }
      link.setAttribute('download', filename);
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      window.URL.revokeObjectURL(link.href);
    } catch (error) {
      console.error('导出消息失败:', error);
      throw error;
    }
  };

  const getMessageStats = async (timeRange = '24h') => {
    try {
      // 实际API调用
      const data = await request.get('/api/v1/messages/stats', {
        params: { timeRange }
      })

      return data
    } catch (error) {
      console.error('获取消息统计失败:', error)
      throw error
    }
  }
  
  return {
    // 状态
    loading,
    messages,
    messageDetail,
    filters,
    pagination,

    // 方法
    getMessages,
    getMessageDetail,
    getSendRecords,
    resendMessage,
    batchResendMessages,
    sendMessage,
    sendBatchMessages,
    importMessages,
    downloadImportTemplate,
    deleteMessage,
    batchDeleteMessages,
    exportMessages,
    getMessageStats
  }
})
