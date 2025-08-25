<template>
  <div id="app">
    <router-view />
  </div>
</template>

<script setup>
import { onMounted } from 'vue'
import { useSystemStore } from '@/stores/system'

const systemStore = useSystemStore()

onMounted(() => {
  // 初始化系统配置
  systemStore.initializeSystem()
})
</script>

<style>
#app {
  min-height: 100vh;
  background: var(--el-bg-color-page);
}
</style>
