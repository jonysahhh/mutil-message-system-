<template>
  <PageContainer title="监控中心" subtitle="全面的系统监控和告警管理">
    <el-tabs v-model="activeTab" type="card">
      <!-- 实时监控 -->
      <el-tab-pane label="实时监控" name="realtime">
        <div class="monitoring-grid">
          <el-card>
            <template #header>
              <span>系统负载</span>
            </template>
            <ChartContainer
              :option="loadChartOption"
              height="300px"
              :loading="chartsLoading"
            />
          </el-card>
          
          <el-card>
            <template #header>
              <span>消息吞吐量</span>
            </template>
            <ChartContainer
              :option="throughputChartOption"
              height="300px"
              :loading="chartsLoading"
            />
          </el-card>
          
          <el-card>
            <template #header>
              <span>渠道状态分布</span>
            </template>
            <ChartContainer
              :option="channelStatusChartOption"
              height="300px"
              :loading="chartsLoading"
            />
          </el-card>
          
          <el-card>
            <template #header>
              <span>错误率趋势</span>
            </template>
            <ChartContainer
              :option="errorRateChartOption"
              height="300px"
              :loading="chartsLoading"
            />
          </el-card>
        </div>
      </el-tab-pane>
      
      <!-- 告警管理 -->
      <el-tab-pane label="告警管理" name="alerts">
        <div class="alerts-section">
          <div class="alerts-toolbar">
            <el-select v-model="alertFilter" placeholder="告警级别" clearable>
              <el-option label="全部" value="" />
              <el-option label="严重" value="critical" />
              <el-option label="警告" value="warning" />
              <el-option label="信息" value="info" />
            </el-select>
            <el-button @click="handleClearAlerts">清除已读</el-button>
          </div>
          
          <div class="alerts-list">
            <div
              v-for="alert in filteredAlerts"
              :key="alert.id"
              class="alert-item"
              :class="`alert-${alert.level}`"
            >
              <div class="alert-icon">
                <el-icon size="20">
                  <Warning v-if="alert.level === 'critical'" />
                  <InfoFilled v-else-if="alert.level === 'warning'" />
                  <CircleCheck v-else />
                </el-icon>
              </div>
              <div class="alert-content">
                <div class="alert-title">{{ alert.title }}</div>
                <div class="alert-desc">{{ alert.description }}</div>
                <div class="alert-time">{{ alert.time }}</div>
              </div>
              <div class="alert-actions">
                <el-button size="small" @click="handleAcknowledgeAlert(alert)">
                  确认
                </el-button>
                <el-button size="small" @click="handleResolveAlert(alert)">
                  解决
                </el-button>
              </div>
            </div>
          </div>
        </div>
      </el-tab-pane>
      
      <!-- 性能分析 -->
      <el-tab-pane label="性能分析" name="performance">
        <div class="performance-section">
          <div class="performance-metrics">
            <MetricCard
              :value="performanceStats.avgResponseTime"
              label="平均响应时间"
              icon="Timer"
              value-color="#1890ff"
            />
            <MetricCard
              :value="performanceStats.throughput"
              label="每秒处理量"
              icon="TrendCharts"
              value-color="#52c41a"
            />
            <MetricCard
              :value="performanceStats.errorRate"
              label="错误率"
              icon="Warning"
              value-color="#f5222d"
            />
            <MetricCard
              :value="performanceStats.availability"
              label="可用性"
              icon="CircleCheck"
              value-color="#52c41a"
            />
          </div>
          
          <el-card>
            <template #header>
              <span>性能趋势分析</span>
            </template>
            <ChartContainer
              :option="performanceTrendChartOption"
              height="400px"
              :loading="chartsLoading"
            />
          </el-card>
        </div>
      </el-tab-pane>
    </el-tabs>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { Warning, InfoFilled, CircleCheck, Timer, TrendCharts } from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import MetricCard from '@/components/MetricCard.vue'
import ChartContainer from '@/components/ChartContainer.vue'

// 响应式数据
const activeTab = ref('realtime')
const chartsLoading = ref(false)
const alertFilter = ref('')

// 告警数据
const alerts = ref([
  {
    id: 1,
    level: 'critical',
    title: 'Webhook渠道异常',
    description: '连接超时，影响所有Webhook消息',
    time: '2024-12-12 10:25:00',
    acknowledged: false,
    resolved: false
  },
  {
    id: 2,
    level: 'warning',
    title: '推送渠道延迟高',
    description: '平均响应时间超过阈值',
    time: '2024-12-12 10:20:30',
    acknowledged: false,
    resolved: false
  },
  {
    id: 3,
    level: 'info',
    title: '系统负载正常',
    description: 'CPU和内存使用率恢复正常水平',
    time: '2024-12-12 10:15:00',
    acknowledged: true,
    resolved: true
  }
])

// 性能统计
const performanceStats = reactive({
  avgResponseTime: '125ms',
  throughput: '1,250/s',
  errorRate: '0.5%',
  availability: '99.9%'
})

// 图表配置
const loadChartOption = ref({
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

const throughputChartOption = ref({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'category', data: ['10:00', '10:05', '10:10', '10:15', '10:20', '10:25'] },
  yAxis: { type: 'value' },
  series: [{ type: 'bar', data: [1200, 1350, 1180, 1420, 1250, 1380] }]
})

const channelStatusChartOption = ref({
  tooltip: { trigger: 'item' },
  series: [{
    type: 'pie',
    radius: '50%',
    data: [
      { value: 3, name: '正常' },
      { value: 1, name: '警告' },
      { value: 1, name: '异常' }
    ]
  }]
})

const errorRateChartOption = ref({
  tooltip: { trigger: 'axis' },
  xAxis: { type: 'category', data: ['10:00', '10:05', '10:10', '10:15', '10:20', '10:25'] },
  yAxis: { type: 'value', max: 5 },
  series: [{ type: 'line', data: [0.2, 0.3, 0.1, 0.4, 0.5, 0.3] }]
})

const performanceTrendChartOption = ref({
  tooltip: { trigger: 'axis' },
  legend: { data: ['响应时间', '吞吐量', '错误率'] },
  xAxis: { type: 'category', data: ['00:00', '04:00', '08:00', '12:00', '16:00', '20:00'] },
  yAxis: [
    { type: 'value', name: '响应时间(ms)' },
    { type: 'value', name: '吞吐量', position: 'right' }
  ],
  series: [
    { name: '响应时间', type: 'line', data: [120, 125, 130, 125, 128, 125] },
    { name: '吞吐量', type: 'bar', yAxisIndex: 1, data: [1200, 1300, 1250, 1400, 1350, 1300] },
    { name: '错误率', type: 'line', data: [0.2, 0.3, 0.4, 0.3, 0.5, 0.3] }
  ]
})

// 计算属性
const filteredAlerts = computed(() => {
  let result = alerts.value
  
  if (alertFilter.value) {
    result = result.filter(alert => alert.level === alertFilter.value)
  }
  
  return result.filter(alert => !alert.resolved)
})

// 方法
const handleAcknowledgeAlert = (alert) => {
  alert.acknowledged = true
  ElMessage.success('告警已确认')
}

const handleResolveAlert = (alert) => {
  alert.resolved = true
  ElMessage.success('告警已解决')
}

const handleClearAlerts = () => {
  const resolvedCount = alerts.value.filter(alert => alert.acknowledged && !alert.resolved).length
  alerts.value = alerts.value.filter(alert => !alert.acknowledged || alert.resolved)
  ElMessage.success(`已清除 ${resolvedCount} 条告警`)
}

// 定时更新数据
let updateTimer = null

const updateMonitoringData = () => {
  // 更新性能统计
  performanceStats.avgResponseTime = Math.floor(Math.random() * 50 + 100) + 'ms'
  performanceStats.throughput = (Math.floor(Math.random() * 500 + 1000)).toLocaleString() + '/s'
  performanceStats.errorRate = (Math.random() * 2).toFixed(1) + '%'
  
  // 更新图表数据
  const newTime = new Date().toLocaleTimeString().slice(0, 5)
  
  // 更新负载图表
  loadChartOption.value.xAxis.data.push(newTime)
  loadChartOption.value.xAxis.data.shift()
  
  loadChartOption.value.series.forEach(series => {
    series.data.push(Math.floor(Math.random() * 20 + 40))
    series.data.shift()
  })
}

onMounted(() => {
  updateTimer = setInterval(updateMonitoringData, 30000)
})

onUnmounted(() => {
  if (updateTimer) {
    clearInterval(updateTimer)
  }
})
</script>

<style lang="scss" scoped>
.monitoring-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 20px;
}

.alerts-section {
  .alerts-toolbar {
    display: flex;
    gap: 12px;
    margin-bottom: 20px;
  }
  
  .alerts-list {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  
  .alert-item {
    display: flex;
    align-items: flex-start;
    gap: 16px;
    padding: 16px;
    border-radius: 8px;
    border-left: 4px solid;
    
    &.alert-critical {
      background: var(--el-color-danger-light-9);
      border-left-color: var(--el-color-danger);
      
      .alert-icon {
        color: var(--el-color-danger);
      }
    }
    
    &.alert-warning {
      background: var(--el-color-warning-light-9);
      border-left-color: var(--el-color-warning);
      
      .alert-icon {
        color: var(--el-color-warning);
      }
    }
    
    &.alert-info {
      background: var(--el-color-info-light-9);
      border-left-color: var(--el-color-info);
      
      .alert-icon {
        color: var(--el-color-info);
      }
    }
    
    .alert-content {
      flex: 1;
      
      .alert-title {
        font-weight: 600;
        margin-bottom: 4px;
      }
      
      .alert-desc {
        font-size: 14px;
        color: var(--el-text-color-secondary);
        margin-bottom: 8px;
      }
      
      .alert-time {
        font-size: 12px;
        color: var(--el-text-color-disabled);
      }
    }
    
    .alert-actions {
      display: flex;
      gap: 8px;
    }
  }
}

.performance-section {
  .performance-metrics {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 16px;
    margin-bottom: 24px;
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .monitoring-grid {
    grid-template-columns: 1fr;
  }
  
  .performance-metrics {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 768px) {
  .performance-metrics {
    grid-template-columns: 1fr;
  }
  
  .alert-item {
    flex-direction: column;
    
    .alert-actions {
      align-self: stretch;
      justify-content: flex-end;
    }
  }
}
</style>
