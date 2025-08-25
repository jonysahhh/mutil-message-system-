<template>
  <span class="status-indicator" :class="statusClass">
    <span class="status-dot" :class="dotClass"></span>
    <span v-if="showText" class="status-text">{{ statusText }}</span>
  </span>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  // 状态值
  status: {
    type: String,
    required: true,
    validator: (value) => ['success', 'warning', 'error', 'processing', 'default'].includes(value)
  },
  // 状态文本
  text: {
    type: String,
    default: ''
  },
  // 是否显示文本
  showText: {
    type: Boolean,
    default: true
  },
  // 大小
  size: {
    type: String,
    default: 'default',
    validator: (value) => ['small', 'default', 'large'].includes(value)
  }
})

// 状态文本映射
const statusTextMap = {
  success: '正常',
  warning: '警告',
  error: '异常',
  processing: '处理中',
  default: '未知'
}

// 计算状态文本
const statusText = computed(() => {
  return props.text || statusTextMap[props.status]
})

// 状态样式类
const statusClass = computed(() => {
  return [
    `status-${props.status}`,
    `status-${props.size}`
  ]
})

// 状态点样式类
const dotClass = computed(() => {
  return [
    `dot-${props.status}`,
    `dot-${props.size}`
  ]
})
</script>

<style lang="scss" scoped>
.status-indicator {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  font-weight: 500;
  
  &.status-small {
    font-size: 11px;
    gap: 4px;
  }
  
  &.status-large {
    font-size: 14px;
    gap: 8px;
  }
}

.status-dot {
  display: inline-block;
  border-radius: 50%;
  flex-shrink: 0;
  
  // 默认大小
  &.dot-default {
    width: 8px;
    height: 8px;
  }
  
  &.dot-small {
    width: 6px;
    height: 6px;
  }
  
  &.dot-large {
    width: 10px;
    height: 10px;
  }
  
  // 状态颜色
  &.dot-success {
    background-color: var(--el-color-success);
  }
  
  &.dot-warning {
    background-color: var(--el-color-warning);
  }
  
  &.dot-error {
    background-color: var(--el-color-danger);
  }
  
  &.dot-processing {
    background-color: var(--el-color-primary);
    animation: pulse 1.5s ease-in-out infinite;
  }
  
  &.dot-default {
    background-color: var(--el-text-color-disabled);
  }
}

.status-text {
  line-height: 1;
  
  .status-success & {
    color: var(--el-color-success);
  }
  
  .status-warning & {
    color: var(--el-color-warning);
  }
  
  .status-error & {
    color: var(--el-color-danger);
  }
  
  .status-processing & {
    color: var(--el-color-primary);
  }
  
  .status-default & {
    color: var(--el-text-color-secondary);
  }
}

@keyframes pulse {
  0%, 100% {
    opacity: 1;
    transform: scale(1);
  }
  50% {
    opacity: 0.6;
    transform: scale(1.2);
  }
}
</style>
