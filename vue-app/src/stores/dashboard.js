import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '@/utils/request'

export const useDashboardStore = defineStore('dashboard', () => {
  // 状态
  const loading = ref(false)
  const metrics = ref({
    todayMessages: 0,
    successRate: 0,
    avgProcessTime: 0,
    slaRate: 0,
    queueLength: 0,
    activeConnections: 0
  })
  
  const channelStatus = ref([])
  const performanceMetrics = ref([])
  const recentMessages = ref([])
  const recentAlerts = ref([])
  const recentChanges = ref([])
  
  // 图表数据
  const trendData = ref([])
  const channelData = ref([])
  const performanceData = ref([])
  const successRateData = ref([])
  
  // 计算属性
  const totalChannels = computed(() => channelStatus.value.length)
  const healthyChannels = computed(() => 
    channelStatus.value.filter(channel => channel.status === 'success').length
  )
  const channelHealthRate = computed(() => {
    if (totalChannels.value === 0) return 0
    return Math.round((healthyChannels.value / totalChannels.value) * 100)
  })
  
  // 方法
  const loadDashboardData = async () => {
    loading.value = true
    try {
      // 并行加载所有数据
      await Promise.all([
        loadMetrics(),
        loadChannelStatus(),
        loadPerformanceMetrics(),
        loadRecentActivities(),
        loadChartData()
      ])
    } catch (error) {
      console.error('加载仪表盘数据失败:', error)
    } finally {
      loading.value = false
    }
  }
  
  const loadMetrics = async () => {
    try {
      // 模拟API调用
      const mockData = {
        todayMessages: 12345,
        successRate: 98.5,
        avgProcessTime: 125,
        slaRate: 99.2,
        queueLength: 23,
        activeConnections: 156
      }
      
      // 实际API调用
      // const data = await request.get('/dashboard/metrics')
      
      metrics.value = mockData
    } catch (error) {
      console.error('加载指标数据失败:', error)
    }
  }
  
  const loadChannelStatus = async () => {
    try {
      // 模拟API调用
      const mockData = [
        { id: 1, name: '邮件', type: 'email', status: 'success', statusText: '正常', icon: 'Message' },
        { id: 2, name: '短信', type: 'sms', status: 'success', statusText: '正常', icon: 'ChatDotSquare' },
        { id: 3, name: '推送', type: 'push', status: 'warning', statusText: '警告', icon: 'Bell' },
        { id: 4, name: 'Webhook', type: 'webhook', status: 'error', statusText: '异常', icon: 'Link' }
      ]
      
      channelStatus.value = mockData
    } catch (error) {
      console.error('加载渠道状态失败:', error)
    }
  }
  
  const loadPerformanceMetrics = async () => {
    try {
      // 模拟API调用
      const mockData = [
        { name: 'CPU使用率', value: 45, unit: '%' },
        { name: '内存使用率', value: 62, unit: '%' },
        { name: '磁盘使用率', value: 78, unit: '%' }
      ]
      
      performanceMetrics.value = mockData
    } catch (error) {
      console.error('加载性能指标失败:', error)
    }
  }
  
  const loadRecentActivities = async () => {
    try {
      // 模拟最近消息
      const mockMessages = [
        {
          id: 'MSG_20241212_001',
          source: '用户服务',
          channel: '邮件渠道',
          status: 'success',
          time: '10:30:15',
          createTime: new Date()
        },
        {
          id: 'MSG_20241212_002',
          source: '订单服务',
          channel: '短信渠道',
          status: 'success',
          time: '10:29:45',
          createTime: new Date()
        },
        {
          id: 'MSG_20241212_003',
          source: '告警服务',
          channel: 'Webhook',
          status: 'error',
          time: '10:28:30',
          createTime: new Date()
        }
      ]
      
      // 模拟最近告警
      const mockAlerts = [
        {
          id: 1,
          title: 'Webhook渠道异常',
          description: '连接超时，影响所有Webhook消息',
          level: 'error',
          time: '10:25:00',
          createTime: new Date()
        },
        {
          id: 2,
          title: '推送渠道延迟高',
          description: '平均响应时间超过阈值',
          level: 'warning',
          time: '10:20:30',
          createTime: new Date()
        }
      ]
      
      // 模拟最近变更
      const mockChanges = [
        {
          id: 1,
          title: '新增路由规则',
          description: '管理员添加紧急消息路由',
          operator: '管理员',
          time: '09:45:20',
          createTime: new Date()
        },
        {
          id: 2,
          title: '更新邮件模板',
          description: '业务配置员修改通知模板',
          operator: '业务配置员',
          time: '09:30:15',
          createTime: new Date()
        }
      ]
      
      recentMessages.value = mockMessages
      recentAlerts.value = mockAlerts
      recentChanges.value = mockChanges
    } catch (error) {
      console.error('加载最近活动失败:', error)
    }
  }
  
  const loadChartData = async () => {
    try {
      // 模拟图表数据
      const mockTrendData = {
        times: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00'],
        series: [
          { name: '发送量', data: [120, 132, 101, 134, 90, 230] },
          { name: '成功量', data: [118, 130, 99, 132, 88, 225] },
          { name: '失败量', data: [2, 2, 2, 2, 2, 5] }
        ]
      }
      
      const mockChannelData = [
        { name: '邮件', value: 320 },
        { name: '短信', value: 302 },
        { name: '推送', value: 301 },
        { name: 'Webhook', value: 234 }
      ]
      
      const mockPerformanceData = {
        times: ['10:00', '10:05', '10:10', '10:15', '10:20', '10:25'],
        series: [
          { name: 'CPU', data: [45, 47, 43, 46, 45, 44] },
          { name: '内存', data: [62, 63, 61, 64, 62, 63] },
          { name: '磁盘', data: [78, 78, 79, 78, 78, 79] }
        ]
      }
      
      const mockSuccessRateData = [
        { name: '邮件', value: 98.5 },
        { name: '短信', value: 97.2 },
        { name: '推送', value: 95.8 },
        { name: 'Webhook', value: 89.3 }
      ]
      
      trendData.value = mockTrendData
      channelData.value = mockChannelData
      performanceData.value = mockPerformanceData
      successRateData.value = mockSuccessRateData
    } catch (error) {
      console.error('加载图表数据失败:', error)
    }
  }
  
  const refreshMetrics = async () => {
    await loadMetrics()
  }
  
  const refreshCharts = async () => {
    await loadChartData()
  }
  
  const sendTestMessage = async (channelType) => {
    try {
      // 实际API调用
      // await request.post('/messages/test', { channelType })
      
      // 模拟发送
      return new Promise((resolve) => {
        setTimeout(() => {
          resolve({ success: true, messageId: `TEST_${Date.now()}` })
        }, 2000)
      })
    } catch (error) {
      console.error('发送测试消息失败:', error)
      throw error
    }
  }
  
  const exportReport = async (type = 'daily') => {
    try {
      // 实际API调用
      // const blob = await request.get(`/reports/export?type=${type}`, { responseType: 'blob' })
      
      // 模拟导出
      return new Promise((resolve) => {
        setTimeout(() => {
          resolve({ success: true, filename: `report_${type}_${Date.now()}.xlsx` })
        }, 2500)
      })
    } catch (error) {
      console.error('导出报告失败:', error)
      throw error
    }
  }
  
  return {
    // 状态
    loading,
    metrics,
    channelStatus,
    performanceMetrics,
    recentMessages,
    recentAlerts,
    recentChanges,
    trendData,
    channelData,
    performanceData,
    successRateData,
    
    // 计算属性
    totalChannels,
    healthyChannels,
    channelHealthRate,
    
    // 方法
    loadDashboardData,
    loadMetrics,
    loadChannelStatus,
    loadPerformanceMetrics,
    loadRecentActivities,
    loadChartData,
    refreshMetrics,
    refreshCharts,
    sendTestMessage,
    exportReport
  }
})
