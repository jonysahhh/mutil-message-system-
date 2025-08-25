<template>
  <PageContainer title="仪表盘" subtitle="系统运行状况概览">
    <!-- 核心指标卡片区 -->
    <div class="metrics-grid">
      <MetricCard
        :value="metrics.todayMessages"
        label="今日发送量"
        icon="Message"
        icon-color="#1890ff"
        value-color="#1890ff"
        :trend="12"
        trend-text="+12% 环比昨日"
        :extra="[
          { label: '成功率', value: '98.5%' },
          { label: '平均处理时间', value: '125ms' }
        ]"
        :loading="metricsLoading"
      />
      
      <MetricCard
        label="渠道状态概览"
        :loading="metricsLoading"
      >
        <template #default>
          <div class="channel-status-list">
            <div v-for="channel in channelStatus" :key="channel.name" class="channel-item">
              <el-icon class="channel-icon">
                <component :is="channel.icon" />
              </el-icon>
              <span class="channel-name">{{ channel.name }}</span>
              <StatusIndicator :status="channel.status" :text="channel.statusText" />
            </div>
          </div>
        </template>
      </MetricCard>
      
      <MetricCard
        label="系统性能"
        :loading="metricsLoading"
      >
        <template #default>
          <div class="performance-metrics">
            <div v-for="metric in performanceMetrics" :key="metric.name" class="performance-item">
              <div class="performance-header">
                <span class="performance-name">{{ metric.name }}</span>
                <span class="performance-value">{{ metric.value }}%</span>
              </div>
              <el-progress
                :percentage="metric.value"
                :color="getProgressColor(metric.value)"
                :show-text="false"
                :stroke-width="6"
              />
            </div>
          </div>
        </template>
      </MetricCard>
      
      <MetricCard
        :value="metrics.slaRate"
        label="SLA达成率"
        icon="Trophy"
        icon-color="#52c41a"
        value-color="#52c41a"
        :trend="0.3"
        trend-text="+0.3% 环比昨日"
        :extra="[
          { label: '队列长度', value: '23' },
          { label: '活跃连接', value: '156' }
        ]"
        :loading="metricsLoading"
      />
    </div>
    
    <!-- 快捷操作区 -->
    <div class="quick-actions">
      <el-button type="primary" @click="sendTestMessage">
        <el-icon><Promotion /></el-icon>
        发送测试消息
      </el-button>
      <el-button type="warning" @click="viewAlerts">
        <el-icon><Warning /></el-icon>
        查看最新告警
      </el-button>
      <el-button type="success" @click="healthCheck">
        <el-icon><CircleCheck /></el-icon>
        系统健康检查
      </el-button>
      <el-button @click="exportReport">
        <el-icon><Download /></el-icon>
        导出报告
      </el-button>
    </div>
    
    <!-- 实时监控图表区 -->
    <div class="charts-grid">
      <el-card class="chart-card">
        <template #header>
          <div class="card-header">
            <span>消息发送趋势</span>
            <el-select v-model="trendTimeRange" size="small" style="width: 120px">
              <el-option label="最近1小时" value="1h" />
              <el-option label="最近6小时" value="6h" />
              <el-option label="最近24小时" value="24h" />
              <el-option label="最近7天" value="7d" />
            </el-select>
          </div>
        </template>
        <ChartContainer
          :option="trendChartOption"
          height="300px"
          :loading="chartsLoading"
          @chart-click="handleChartClick"
        />
      </el-card>
      
      <el-card class="chart-card">
        <template #header>
          <span>渠道发送量排行</span>
        </template>
        <ChartContainer
          :option="channelChartOption"
          height="300px"
          :loading="chartsLoading"
        />
      </el-card>
      
      <el-card class="chart-card">
        <template #header>
          <span>系统性能监控</span>
        </template>
        <ChartContainer
          :option="performanceChartOption"
          height="300px"
          :loading="chartsLoading"
        />
      </el-card>
      
      <el-card class="chart-card">
        <template #header>
          <span>渠道成功率对比</span>
        </template>
        <ChartContainer
          :option="successRateChartOption"
          height="300px"
          :loading="chartsLoading"
        />
      </el-card>
    </div>
    
    <!-- 最近活动区 -->
    <div class="activity-grid">
      <el-card class="activity-card">
        <template #header>
          <div class="card-header">
            <span>最近消息记录</span>
            <el-button type="text" size="small" @click="$router.push('/messages')">
              查看全部
            </el-button>
          </div>
        </template>
        <div class="activity-list">
          <div v-for="message in recentMessages" :key="message.id" class="activity-item">
            <div class="activity-content">
              <div class="activity-title">{{ message.id }}</div>
              <div class="activity-desc">{{ message.source }} → {{ message.channel }}</div>
            </div>
            <div class="activity-meta">
              <StatusIndicator :status="message.status" />
              <div class="activity-time">{{ message.time }}</div>
            </div>
          </div>
        </div>
      </el-card>
      
      <el-card class="activity-card">
        <template #header>
          <div class="card-header">
            <span>系统告警</span>
            <el-button type="text" size="small" @click="$router.push('/monitoring')">
              查看全部
            </el-button>
          </div>
        </template>
        <div class="activity-list">
          <div v-for="alert in recentAlerts" :key="alert.id" class="activity-item">
            <div class="activity-content">
              <div class="activity-title">{{ alert.title }}</div>
              <div class="activity-desc">{{ alert.description }}</div>
            </div>
            <div class="activity-meta">
              <StatusIndicator :status="alert.level" />
              <div class="activity-time">{{ alert.time }}</div>
            </div>
          </div>
        </div>
      </el-card>
      
      <el-card class="activity-card">
        <template #header>
          <span>配置变更</span>
        </template>
        <div class="activity-list">
          <div v-for="change in recentChanges" :key="change.id" class="activity-item">
            <div class="activity-content">
              <div class="activity-title">{{ change.title }}</div>
              <div class="activity-desc">{{ change.description }}</div>
            </div>
            <div class="activity-meta">
              <StatusIndicator status="processing" text="配置" />
              <div class="activity-time">{{ change.time }}</div>
            </div>
          </div>
        </div>
      </el-card>
    </div>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Message, Trophy, Promotion, Warning, CircleCheck, Download
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import MetricCard from '@/components/MetricCard.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import ChartContainer from '@/components/ChartContainer.vue'
import { useDashboardStore } from '@/stores/dashboard'

const dashboardStore = useDashboardStore()

// 响应式数据
const metricsLoading = ref(false)
const chartsLoading = ref(false)
const trendTimeRange = ref('24h')

// 指标数据
const metrics = reactive({
  todayMessages: 12345,
  slaRate: '99.2%'
})

// 渠道状态
const channelStatus = ref([
  { name: '邮件', icon: 'Message', status: 'success', statusText: '正常' },
  { name: '短信', icon: 'ChatDotSquare', status: 'success', statusText: '正常' },
  { name: '推送', icon: 'Bell', status: 'warning', statusText: '警告' },
  { name: 'Webhook', icon: 'Link', status: 'error', statusText: '异常' }
])

// 性能指标
const performanceMetrics = ref([
  { name: 'CPU使用率', value: 45 },
  { name: '内存使用率', value: 62 },
  { name: '磁盘使用率', value: 78 }
])

// 最近消息
const recentMessages = ref([
  { id: 'MSG_20241212_001', source: '用户服务', channel: '邮件渠道', status: 'success', time: '10:30:15' },
  { id: 'MSG_20241212_002', source: '订单服务', channel: '短信渠道', status: 'success', time: '10:29:45' },
  { id: 'MSG_20241212_003', source: '告警服务', channel: 'Webhook', status: 'error', time: '10:28:30' }
])

// 最近告警
const recentAlerts = ref([
  { id: 1, title: 'Webhook渠道异常', description: '连接超时，影响所有Webhook消息', level: 'error', time: '10:25:00' },
  { id: 2, title: '推送渠道延迟高', description: '平均响应时间超过阈值', level: 'warning', time: '10:20:30' }
])

// 最近变更
const recentChanges = ref([
  { id: 1, title: '新增路由规则', description: '管理员添加紧急消息路由', time: '09:45:20' },
  { id: 2, title: '更新邮件模板', description: '业务配置员修改通知模板', time: '09:30:15' }
])

// 获取进度条颜色
const getProgressColor = (value) => {
  if (value < 50) return '#67c23a'
  if (value < 80) return '#e6a23c'
  return '#f56c6c'
}

// 图表配置
const trendChartOption = ref({
  tooltip: { trigger: 'axis' },
  legend: { data: ['发送量', '成功量', '失败量'] },
  xAxis: { type: 'category', data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00'] },
  yAxis: { type: 'value' },
  series: [
    { name: '发送量', type: 'line', data: [120, 132, 101, 134, 90, 230] },
    { name: '成功量', type: 'line', data: [118, 130, 99, 132, 88, 225] },
    { name: '失败量', type: 'line', data: [2, 2, 2, 2, 2, 5] }
  ]
})

const channelChartOption = ref({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'value' },
  yAxis: { type: 'category', data: ['邮件', '短信', '推送', 'Webhook'] },
  series: [{ type: 'bar', data: [320, 302, 301, 234] }]
})

const performanceChartOption = ref({
  tooltip: { trigger: 'axis' },
  legend: { data: ['CPU', '内存', '磁盘'] },
  xAxis: { type: 'category', data: ['10:00', '10:05', '10:10', '10:15', '10:20', '10:25'] },
  yAxis: { type: 'value', max: 100 },
  series: [
    { name: 'CPU', type: 'line', data: [45, 47, 43, 46, 45, 44] },
    { name: '内存', type: 'line', data: [62, 63, 61, 64, 62, 63] },
    { name: '磁盘', type: 'line', data: [78, 78, 79, 78, 78, 79] }
  ]
})

const successRateChartOption = ref({
  tooltip: { trigger: 'item' },
  series: [{
    type: 'pie',
    radius: ['40%', '70%'],
    data: [
      { value: 98.5, name: '邮件' },
      { value: 97.2, name: '短信' },
      { value: 95.8, name: '推送' },
      { value: 89.3, name: 'Webhook' }
    ]
  }]
})

// 方法
const sendTestMessage = async () => {
  ElMessage.info('正在发送测试消息...')
  // 模拟API调用
  setTimeout(() => {
    ElMessage.success('测试消息发送成功！')
  }, 2000)
}

const viewAlerts = () => {
  ElMessage.info('正在加载最新告警...')
  setTimeout(() => {
    ElMessage.warning('发现 3 条新告警')
  }, 1000)
}

const healthCheck = async () => {
  ElMessage.info('正在执行系统健康检查...')
  setTimeout(() => {
    ElMessage.success('系统健康检查完成，一切正常！')
  }, 3000)
}

const exportReport = () => {
  ElMessage.info('正在生成报告...')
  setTimeout(() => {
    ElMessage.success('报告导出完成！')
  }, 2500)
}

const handleChartClick = (params) => {
  console.log('图表点击事件:', params)
}

// 数据更新定时器
let updateTimer = null

const updateMetrics = () => {
  // 模拟数据更新
  metrics.todayMessages += Math.floor(Math.random() * 10)
  
  performanceMetrics.value.forEach(metric => {
    const change = Math.floor(Math.random() * 10) - 5
    metric.value = Math.max(0, Math.min(100, metric.value + change))
  })
}

onMounted(() => {
  // 初始化数据
  dashboardStore.loadDashboardData()
  
  // 设置定时更新
  updateTimer = setInterval(updateMetrics, 30000)
  
  // 显示欢迎消息
  setTimeout(() => {
    ElMessage.info('欢迎使用多渠道消息转发系统！')
  }, 1000)
})

onUnmounted(() => {
  if (updateTimer) {
    clearInterval(updateTimer)
  }
})
</script>

<style lang="scss" scoped>
.metrics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 20px;
  margin-bottom: 24px;
}

.channel-status-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.channel-item {
  display: flex;
  align-items: center;
  gap: 8px;

  .channel-icon {
    font-size: 16px;
    color: var(--el-text-color-secondary);
  }

  .channel-name {
    flex: 1;
    font-size: 14px;
    color: var(--el-text-color-primary);
  }
}

.performance-metrics {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.performance-item {
  .performance-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 8px;

    .performance-name {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }

    .performance-value {
      font-size: 12px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }
}

.quick-actions {
  display: flex;
  gap: 12px;
  margin-bottom: 24px;
  flex-wrap: wrap;
}

.charts-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
  margin-bottom: 24px;
}

.chart-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.activity-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 20px;
}

.activity-card {
  .card-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.activity-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.activity-item {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 12px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);

  &:last-child {
    border-bottom: none;
  }
}

.activity-content {
  flex: 1;

  .activity-title {
    font-weight: 500;
    margin-bottom: 4px;
    color: var(--el-text-color-primary);
  }

  .activity-desc {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.activity-meta {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;

  .activity-time {
    font-size: 12px;
    color: var(--el-text-color-disabled);
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .charts-grid {
    grid-template-columns: 1fr;
  }

  .activity-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 768px) {
  .metrics-grid {
    grid-template-columns: 1fr;
  }

  .quick-actions {
    justify-content: center;

    .el-button {
      flex: 1;
      min-width: 120px;
    }
  }
}
</style>
