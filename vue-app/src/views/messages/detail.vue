<template>
  <PageContainer>
    <template #header>
      <div class="detail-header">
        <div class="header-left">
          <el-button @click="$router.back()" class="back-btn">
            <el-icon><ArrowLeft /></el-icon>
            返回
          </el-button>
          <div class="title-area">
            <h1 class="page-title">消息详情</h1>
            <p class="page-subtitle">{{ messageDetail.id }}</p>
          </div>
        </div>
        <div class="header-right">
          <el-button
            v-if="messageDetail.status === 'failed'"
            type="primary"
            @click="handleResend"
          >
            <el-icon><Refresh /></el-icon>
            重新发送
          </el-button>
          <el-button @click="handleCopy">
            <el-icon><CopyDocument /></el-icon>
            复制ID
          </el-button>
        </div>
      </div>
    </template>
    
    <div v-loading="loading" class="detail-content">
      <!-- 基本信息 -->
      <el-card class="info-card">
        <template #header>
          <span>基本信息</span>
        </template>
        
        <div class="info-grid">
          <div class="info-item">
            <label>消息ID</label>
            <div class="message-id">{{ messageDetail.id }}</div>
          </div>
          
          <div class="info-item">
            <label>消息标题</label>
            <div>{{ messageDetail.title }}</div>
          </div>
          
          <div class="info-item">
            <label>发送渠道</label>
            <div class="channel-info">
              <el-icon class="channel-icon">
                <component :is="getChannelIcon(messageDetail.channel)" />
              </el-icon>
              <span>{{ getChannelName(messageDetail.channel) }}</span>
            </div>
          </div>
          
          <div class="info-item">
            <label>发送状态</label>
            <StatusIndicator :status="messageDetail.status" />
          </div>
          
          <div class="info-item">
            <label>接收者</label>
            <div>{{ messageDetail.recipient }}</div>
          </div>
          
          <div class="info-item">
            <label>来源服务</label>
            <div>{{ messageDetail.source }}</div>
          </div>
          
          <div class="info-item">
            <label>创建时间</label>
            <div>{{ messageDetail.createTime }}</div>
          </div>
          
          <div class="info-item">
            <label>发送时间</label>
            <div>{{ messageDetail.sendTime || '-' }}</div>
          </div>
          
          <div class="info-item">
            <label>处理时长</label>
            <div>{{ messageDetail.processingTime || '-' }}</div>
          </div>
          
          <div class="info-item">
            <label>重试次数</label>
            <div>{{ messageDetail.retryCount || 0 }}</div>
          </div>
        </div>
      </el-card>
      
      <!-- 消息内容 -->
      <el-card class="content-card">
        <template #header>
          <span>消息内容</span>
        </template>
        
        <div class="content-section">
          <div class="content-item">
            <label>消息类型</label>
            <el-tag>{{ messageDetail.contentType }}</el-tag>
          </div>
          
          <div class="content-item">
            <label>消息内容</label>
            <div class="message-content">
              <pre v-if="messageDetail.contentType === 'text'">{{ messageDetail.content }}</pre>
              <div v-else-if="messageDetail.contentType === 'html'" v-html="messageDetail.content"></div>
              <el-input
                v-else
                v-model="messageDetail.content"
                type="textarea"
                :rows="10"
                readonly
              />
            </div>
          </div>
          
          <div v-if="messageDetail.attachments?.length" class="content-item">
            <label>附件</label>
            <div class="attachments">
              <div
                v-for="attachment in messageDetail.attachments"
                :key="attachment.id"
                class="attachment-item"
              >
                <el-icon><Paperclip /></el-icon>
                <span>{{ attachment.name }}</span>
                <span class="file-size">({{ attachment.size }})</span>
              </div>
            </div>
          </div>
        </div>
      </el-card>
      
      <!-- 发送记录 -->
      <el-card class="timeline-card">
        <template #header>
          <span>发送记录</span>
        </template>
        
        <el-timeline>
          <el-timeline-item
            v-for="record in sendRecords"
            :key="record.id"
            :timestamp="record.time"
            :type="getTimelineType(record.status)"
          >
            <div class="timeline-content">
              <div class="timeline-title">{{ record.title }}</div>
              <div class="timeline-desc">{{ record.description }}</div>
              <div v-if="record.error" class="timeline-error">
                <el-icon><Warning /></el-icon>
                <span>{{ record.error }}</span>
              </div>
            </div>
          </el-timeline-item>
        </el-timeline>
      </el-card>
      
      <!-- 技术信息 -->
      <el-card class="tech-card">
        <template #header>
          <span>技术信息</span>
        </template>
        
        <div class="tech-grid">
          <div class="tech-item">
            <label>请求ID</label>
            <div class="tech-value">{{ messageDetail.requestId }}</div>
          </div>
          
          <div class="tech-item">
            <label>路由规则</label>
            <div class="tech-value">{{ messageDetail.routingRule }}</div>
          </div>
          
          <div class="tech-item">
            <label>模板ID</label>
            <div class="tech-value">{{ messageDetail.templateId || '-' }}</div>
          </div>
          
          <div class="tech-item">
            <label>优先级</label>
            <div class="tech-value">
              <el-tag :type="getPriorityType(messageDetail.priority)">
                {{ getPriorityText(messageDetail.priority) }}
              </el-tag>
            </div>
          </div>
          
          <div class="tech-item">
            <label>API版本</label>
            <div class="tech-value">{{ messageDetail.apiVersion }}</div>
          </div>
          
          <div class="tech-item">
            <label>客户端IP</label>
            <div class="tech-value">{{ messageDetail.clientIp }}</div>
          </div>
        </div>
      </el-card>
    </div>
  </PageContainer>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  ArrowLeft, Refresh, CopyDocument, Paperclip, Warning,
  Message, ChatDotSquare, Bell, Link
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import { useMessageStore } from '@/stores/message'

const route = useRoute()
const router = useRouter()
const messageStore = useMessageStore()

// 响应式数据
const loading = ref(false)
const messageDetail = ref({})
const sendRecords = ref([])

// 方法
const getChannelIcon = (channel) => {
  const iconMap = {
    email: 'Message',
    sms: 'ChatDotSquare',
    push: 'Bell',
    webhook: 'Link'
  }
  return iconMap[channel] || 'Message'
}

const getChannelName = (channel) => {
  const nameMap = {
    email: '邮件',
    sms: '短信',
    push: '推送',
    webhook: 'Webhook'
  }
  return nameMap[channel] || channel
}

const getTimelineType = (status) => {
  const typeMap = {
    success: 'success',
    failed: 'danger',
    processing: 'primary',
    pending: 'info'
  }
  return typeMap[status] || 'info'
}

const getPriorityType = (priority) => {
  const typeMap = {
    high: 'danger',
    medium: 'warning',
    low: 'info'
  }
  return typeMap[priority] || 'info'
}

const getPriorityText = (priority) => {
  const textMap = {
    high: '高',
    medium: '中',
    low: '低'
  }
  return textMap[priority] || priority
}

const handleResend = async () => {
  try {
    await messageStore.resendMessage(messageDetail.value.id)
    ElMessage.success('消息重发成功')
    await loadMessageDetail()
  } catch (error) {
    ElMessage.error('消息重发失败')
  }
}

const handleCopy = () => {
  navigator.clipboard.writeText(messageDetail.value.id).then(() => {
    ElMessage.success('消息ID已复制到剪贴板')
  })
}

const loadMessageDetail = async () => {
  loading.value = true;
  try {
    const messageId = route.params.id;
    // First, get the main message details
    const messageData = await messageStore.getMessageDetail(messageId);
    messageDetail.value = messageData;

    // Then, get the send records for that message
    const recordsData = await messageStore.getSendRecords(messageId);
    sendRecords.value = recordsData.list || recordsData;

  } catch (error) {
    ElMessage.error('加载消息详情失败');
    // Uncomment the line below if you want to automatically go back on error
    // router.back();
  } finally {
    loading.value = false;
  }
};

// 初始化
onMounted(() => {
  loadMessageDetail()
})
</script>

<style lang="scss" scoped>
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: flex-start;
  gap: 16px;

  .back-btn {
    margin-top: 4px;
  }

  .title-area {
    .page-title {
      font-size: 24px;
      font-weight: 600;
      color: var(--el-text-color-primary);
      margin: 0 0 8px 0;
    }

    .page-subtitle {
      font-family: 'Courier New', monospace;
      font-size: 14px;
      color: var(--el-text-color-secondary);
      margin: 0;
    }
  }
}

.header-right {
  display: flex;
  gap: 12px;
}

.detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.info-card,
.content-card,
.timeline-card,
.tech-card {
  :deep(.el-card__header) {
    background: var(--el-fill-color-light);
    font-weight: 600;
  }
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 8px;

  label {
    font-size: 14px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
  }

  .message-id {
    font-family: 'Courier New', monospace;
    color: var(--el-color-primary);
    font-weight: 600;
  }

  .channel-info {
    display: flex;
    align-items: center;
    gap: 6px;

    .channel-icon {
      font-size: 16px;
      color: var(--el-text-color-secondary);
    }
  }
}

.content-section {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.content-item {
  label {
    display: block;
    font-size: 14px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    margin-bottom: 8px;
  }

  .message-content {
    background: var(--el-fill-color-lighter);
    border-radius: 6px;
    padding: 16px;

    pre {
      margin: 0;
      white-space: pre-wrap;
      word-break: break-word;
      font-family: 'Courier New', monospace;
      font-size: 14px;
      line-height: 1.5;
    }
  }

  .attachments {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .attachment-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 12px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;

    .file-size {
      color: var(--el-text-color-secondary);
      font-size: 12px;
    }
  }
}

.timeline-content {
  .timeline-title {
    font-weight: 500;
    margin-bottom: 4px;
  }

  .timeline-desc {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    margin-bottom: 8px;
  }

  .timeline-error {
    display: flex;
    align-items: center;
    gap: 6px;
    color: var(--el-color-danger);
    font-size: 12px;
    background: var(--el-color-danger-light-9);
    padding: 6px 8px;
    border-radius: 4px;
  }
}

.tech-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.tech-item {
  display: flex;
  flex-direction: column;
  gap: 8px;

  label {
    font-size: 14px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
  }

  .tech-value {
    font-family: 'Courier New', monospace;
    font-size: 14px;
    color: var(--el-text-color-primary);
  }
}

// 响应式设计
@media (max-width: 768px) {
  .detail-header {
    flex-direction: column;
    gap: 16px;
  }

  .header-left {
    flex-direction: column;
    gap: 12px;

    .back-btn {
      align-self: flex-start;
      margin-top: 0;
    }
  }

  .info-grid,
  .tech-grid {
    grid-template-columns: 1fr;
  }
}
</style>
