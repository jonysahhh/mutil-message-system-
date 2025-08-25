<template>
  <div class="page-container">
    <!-- 页面头部 -->
    <div v-if="title || $slots.header" class="page-header">
      <div class="page-header-content">
        <div class="page-title-area">
          <h1 v-if="title" class="page-title">{{ title }}</h1>
          <p v-if="subtitle" class="page-subtitle">{{ subtitle }}</p>
        </div>
        <div v-if="$slots.extra" class="page-extra">
          <slot name="extra" />
        </div>
      </div>
      <slot name="header" />
    </div>
    
    <!-- 页面内容 -->
    <div class="page-content" :class="{ 'no-padding': noPadding }">
      <slot />
    </div>
  </div>
</template>

<script setup>
defineProps({
  title: {
    type: String,
    default: ''
  },
  subtitle: {
    type: String,
    default: ''
  },
  noPadding: {
    type: Boolean,
    default: false
  }
})
</script>

<style lang="scss" scoped>
.page-container {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.page-header {
  margin-bottom: 20px;
  
  .page-header-content {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    margin-bottom: 16px;
  }
  
  .page-title-area {
    flex: 1;
  }
  
  .page-title {
    font-size: 24px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin: 0 0 8px 0;
    line-height: 1.2;
  }
  
  .page-subtitle {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    margin: 0;
    line-height: 1.4;
  }
  
  .page-extra {
    margin-left: 20px;
  }
}

.page-content {
  flex: 1;
  
  &:not(.no-padding) {
    // 默认内容区域有内边距
  }
  
  &.no-padding {
    // 无内边距模式，适用于表格等需要撑满的内容
  }
}

// 响应式设计
@media (max-width: 768px) {
  .page-header {
    .page-header-content {
      flex-direction: column;
      align-items: stretch;
    }
    
    .page-extra {
      margin-left: 0;
      margin-top: 16px;
    }
    
    .page-title {
      font-size: 20px;
    }
  }
}
</style>
