<template>
  <el-card class="metric-card" :class="{ 'is-loading': loading }" shadow="hover">
    <div v-if="loading" class="loading-overlay">
      <el-icon class="is-loading"><Loading /></el-icon>
    </div>
    
    <div class="metric-content">
      <!-- 图标区域 -->
      <div v-if="icon || iconColor" class="metric-icon">
        <el-icon :size="iconSize" :color="iconColor">
          <component :is="icon" />
        </el-icon>
      </div>
      
      <!-- 数值区域 -->
      <div class="metric-main">
        <div class="metric-value" :style="{ color: valueColor }">
          {{ formattedValue }}
        </div>
        <div class="metric-label">{{ label }}</div>
      </div>
      
      <!-- 趋势区域 -->
      <div v-if="trend !== null" class="metric-trend" :class="trendClass">
        <el-icon :size="14">
          <TrendCharts v-if="trend > 0" />
          <Bottom v-else-if="trend < 0" />
          <Minus v-else />
        </el-icon>
        <span class="trend-text">{{ trendText }}</span>
      </div>
      
      <!-- 额外信息 -->
      <div v-if="extra || $slots.extra" class="metric-extra">
        <slot name="extra">
          <div v-for="(item, index) in extra" :key="index" class="extra-item">
            <span class="extra-label">{{ item.label }}:</span>
            <span class="extra-value">{{ item.value }}</span>
          </div>
        </slot>
      </div>
    </div>
  </el-card>
</template>

<script setup>
import { computed } from 'vue'
import { Loading, TrendCharts, Bottom, Minus } from '@element-plus/icons-vue'

const props = defineProps({
  // 数值
  value: {
    type: [Number, String],
    required: true
  },
  // 标签
  label: {
    type: String,
    required: true
  },
  // 图标
  icon: {
    type: String,
    default: ''
  },
  // 图标大小
  iconSize: {
    type: Number,
    default: 24
  },
  // 图标颜色
  iconColor: {
    type: String,
    default: ''
  },
  // 数值颜色
  valueColor: {
    type: String,
    default: ''
  },
  // 趋势值
  trend: {
    type: Number,
    default: null
  },
  // 趋势文本
  trendText: {
    type: String,
    default: ''
  },
  // 额外信息
  extra: {
    type: Array,
    default: () => []
  },
  // 数值格式化函数
  formatter: {
    type: Function,
    default: null
  },
  // 加载状态
  loading: {
    type: Boolean,
    default: false
  }
})

// 格式化数值
const formattedValue = computed(() => {
  if (props.formatter) {
    return props.formatter(props.value)
  }
  
  if (typeof props.value === 'number') {
    return props.value.toLocaleString()
  }
  
  return props.value
})

// 趋势样式类
const trendClass = computed(() => {
  if (props.trend > 0) return 'trend-up'
  if (props.trend < 0) return 'trend-down'
  return 'trend-flat'
})
</script>

<style lang="scss" scoped>
.metric-card {
  position: relative;
  border-radius: 8px;
  transition: all 0.3s ease;
  
  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
  }
  
  &.is-loading {
    .metric-content {
      opacity: 0.6;
    }
  }
  
  :deep(.el-card__body) {
    padding: 20px;
  }
}

.loading-overlay {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 8px;
  z-index: 1;
}

.metric-content {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.metric-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
  margin-bottom: 8px;
}

.metric-main {
  text-align: center;
}

.metric-value {
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
  margin-bottom: 8px;
  color: var(--el-text-color-primary);
}

.metric-label {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  margin-bottom: 12px;
}

.metric-trend {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 500;
  
  &.trend-up {
    color: var(--el-color-success);
  }
  
  &.trend-down {
    color: var(--el-color-danger);
  }
  
  &.trend-flat {
    color: var(--el-text-color-secondary);
  }
  
  .trend-text {
    line-height: 1;
  }
}

.metric-extra {
  border-top: 1px solid var(--el-border-color-lighter);
  padding-top: 12px;
  margin-top: 8px;
}

.extra-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12px;
  margin-bottom: 4px;
  
  &:last-child {
    margin-bottom: 0;
  }
  
  .extra-label {
    color: var(--el-text-color-secondary);
  }
  
  .extra-value {
    color: var(--el-text-color-primary);
    font-weight: 500;
  }
}

// 响应式设计
@media (max-width: 768px) {
  .metric-value {
    font-size: 24px;
  }
  
  .metric-icon {
    width: 40px;
    height: 40px;
  }
}
</style>
