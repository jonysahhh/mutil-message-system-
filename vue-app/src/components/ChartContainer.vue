<template>
  <div class="chart-container" :style="{ height: height }">
    <div v-if="loading" class="chart-loading">
      <el-icon class="is-loading" size="24"><Loading /></el-icon>
      <span>图表加载中...</span>
    </div>
    
    <div v-else-if="error" class="chart-error">
      <el-icon size="24" color="#f56c6c"><Warning /></el-icon>
      <span>{{ error }}</span>
      <el-button type="text" size="small" @click="$emit('retry')">重试</el-button>
    </div>
    
    <div v-else-if="!hasData" class="chart-empty">
      <el-icon size="24" color="#909399"><DocumentDelete /></el-icon>
      <span>暂无数据</span>
    </div>
    
    <v-chart
      v-else
      ref="chartRef"
      :option="option"
      :theme="theme"
      autoresize
      class="chart"
      @click="handleChartClick"
    />
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart, PieChart, ScatterChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
  ToolboxComponent
} from 'echarts/components'
import VChart from 'vue-echarts'
import { Loading, Warning, DocumentDelete } from '@element-plus/icons-vue'
import { useSystemStore } from '@/stores/system'

// 注册ECharts组件
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  PieChart,
  ScatterChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DataZoomComponent,
  ToolboxComponent
])

const props = defineProps({
  // 图表配置
  option: {
    type: Object,
    required: true
  },
  // 高度
  height: {
    type: String,
    default: '300px'
  },
  // 加载状态
  loading: {
    type: Boolean,
    default: false
  },
  // 错误信息
  error: {
    type: String,
    default: ''
  },
  // 是否有数据
  hasData: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits(['retry', 'chart-click'])

const systemStore = useSystemStore()
const chartRef = ref()

// 主题
const theme = computed(() => {
  return systemStore.isDark ? 'dark' : 'light'
})

// 处理图表点击事件
const handleChartClick = (params) => {
  emit('chart-click', params)
}

// 获取图表实例
const getChartInstance = () => {
  return chartRef.value?.getEchartsInstance()
}

// 监听主题变化
watch(() => systemStore.isDark, () => {
  const chart = getChartInstance()
  if (chart) {
    chart.dispose()
    // 重新初始化图表以应用新主题
    setTimeout(() => {
      chart.resize()
    }, 100)
  }
})

// 窗口大小变化时重新调整图表
const handleResize = () => {
  const chart = getChartInstance()
  if (chart) {
    chart.resize()
  }
}

onMounted(() => {
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})

// 暴露方法给父组件
defineExpose({
  getChartInstance,
  resize: handleResize
})
</script>

<style lang="scss" scoped>
.chart-container {
  position: relative;
  width: 100%;
  background: var(--el-bg-color);
  border-radius: 6px;
  overflow: hidden;
}

.chart {
  width: 100%;
  height: 100%;
}

.chart-loading,
.chart-error,
.chart-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 100%;
  gap: 12px;
  color: var(--el-text-color-secondary);
  font-size: 14px;
}

.chart-loading {
  .el-icon {
    color: var(--el-color-primary);
  }
}

.chart-error {
  .el-icon {
    color: var(--el-color-danger);
  }
}

.chart-empty {
  .el-icon {
    color: var(--el-text-color-disabled);
  }
}
</style>
