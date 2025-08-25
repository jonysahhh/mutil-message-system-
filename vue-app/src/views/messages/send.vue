<template>
  <PageContainer title="发送消息" subtitle="发送单条消息到指定渠道">
    <div class="send-message-container">
      <el-form
        ref="messageFormRef"
        :model="messageForm"
        :rules="messageFormRules"
        label-width="120px"
        class="message-form"
      >
        <!-- 基本信息 -->
        <el-card class="form-section" shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Message /></el-icon>
              <span>基本信息</span>
            </div>
          </template>
          
          <el-form-item label="消息标题" prop="title">
            <el-input
              v-model="messageForm.title"
              placeholder="请输入消息标题"
              maxlength="255"
              show-word-limit
            />
          </el-form-item>
          
          <el-form-item label="消息内容" prop="content">
            <el-input
              v-model="messageForm.content"
              type="textarea"
              :rows="6"
              placeholder="请输入消息内容"
              maxlength="5000"
              show-word-limit
            />
          </el-form-item>
          
          <el-form-item label="内容类型" prop="contentType">
            <el-radio-group v-model="messageForm.contentType">
              <el-radio label="text">纯文本</el-radio>
              <el-radio label="html">HTML</el-radio>
              <el-radio label="json">JSON</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-card>

        <!-- 发送配置 -->
        <el-card class="form-section" shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Setting /></el-icon>
              <span>发送配置</span>
            </div>
          </template>
          
          <el-form-item label="渠道类型" prop="channelType">
            <el-select
              v-model="messageForm.channelType"
              placeholder="请选择渠道类型"
              @change="handleChannelTypeChange"
            >
              <el-option label="邮件" value="email" />
              <el-option label="短信" value="sms" />
              <el-option label="推送" value="push" />
              <el-option label="Webhook" value="webhook" />
            </el-select>
          </el-form-item>
          
          <el-form-item label="指定渠道" prop="channelId">
            <el-select
              v-model="messageForm.channelId"
              placeholder="请选择具体渠道（可选）"
              clearable
            >
              <el-option
                v-for="channel in availableChannels"
                :key="channel.id"
                :label="channel.name"
                :value="channel.id"
              />
            </el-select>
          </el-form-item>
          
          <el-form-item label="接收者" prop="recipient">
            <el-input
              v-model="messageForm.recipient"
              :placeholder="getRecipientPlaceholder()"
            />
          </el-form-item>
          
          <el-form-item label="消息来源" prop="source">
            <el-input
              v-model="messageForm.source"
              placeholder="请输入消息来源（如：用户服务、订单服务等）"
            />
          </el-form-item>
          
          <el-form-item label="优先级" prop="priority">
            <el-radio-group v-model="messageForm.priority">
              <el-radio label="low">低</el-radio>
              <el-radio label="medium">中</el-radio>
              <el-radio label="high">高</el-radio>
              <el-radio label="urgent">紧急</el-radio>
              <el-radio label="default">默认</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-card>

        <!-- 高级选项 -->
        <el-card class="form-section" shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Tools /></el-icon>
              <span>高级选项</span>
            </div>
          </template>
          
          <el-form-item label="使用模板">
            <el-select
              v-model="messageForm.templateId"
              placeholder="请选择消息模板（可选）"
              clearable
              @change="handleTemplateChange"
            >
              <el-option
                v-for="template in availableTemplates"
                :key="template.id"
                :label="template.name"
                :value="template.id"
              />
            </el-select>
          </el-form-item>
          
          <el-form-item label="定时发送">
            <el-date-picker
              v-model="messageForm.scheduledAt"
              type="datetime"
              placeholder="选择发送时间（可选）"
              format="YYYY-MM-DD HH:mm:ss"
              value-format="YYYY-MM-DD HH:mm:ss"
              :disabled-date="disabledDate"
            />
          </el-form-item>
          
          <el-form-item label="最大重试次数">
            <el-input-number
              v-model="messageForm.maxRetries"
              :min="0"
              :max="10"
              placeholder="最大重试次数"
            />
          </el-form-item>

          <el-form-item label="同步发送">
            <el-switch v-model="messageForm.sync" />
            <div class="form-tip">
              默认为异步发送。同步发送会等待后端处理完成后再返回结果。
            </div>
          </el-form-item>
        </el-card>

        <!-- 模板变量 -->
        <el-card v-if="templateVariables.length > 0" class="form-section" shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Edit /></el-icon>
              <span>模板变量</span>
            </div>
          </template>
          
          <el-form-item
            v-for="variable in templateVariables"
            :key="variable.key"
            :label="variable.key"
          >
            <el-input
              v-model="messageForm.variables[variable.key]"
              :placeholder="`请输入${variable.value}     例如:${variable.example}`"
            />
          </el-form-item>
        </el-card>

        <!-- 元数据 -->
        <el-card class="form-section" shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><DataLine /></el-icon>
              <span>元数据</span>
            </div>
          </template>
          
          <div class="metadata-container">
            <div
              v-for="(item, index) in metadataList"
              :key="index"
              class="metadata-item"
            >
              <el-input
                v-model="item.key"
                placeholder="键"
                style="width: 200px"
              />
              <el-input
                v-model="item.value"
                placeholder="值"
                style="width: 300px; margin-left: 10px"
              />
              <el-button
                type="text"
                @click="removeMetadata(index)"
                class="danger-text"
                style="margin-left: 10px"
              >
                <el-icon><Delete /></el-icon>
              </el-button>
            </div>
            
            <el-button type="text" @click="addMetadata">
              <el-icon><Plus /></el-icon>
              添加元数据
            </el-button>
          </div>
        </el-card>

        <!-- 操作按钮 -->
        <div class="form-actions">
          <el-button @click="resetForm">重置</el-button>
          <el-button @click="previewMessage">预览</el-button>
          <el-button
            type="primary"
            :loading="sending"
            @click="sendMessage"
          >
            {{ messageForm.scheduledAt ? '定时发送' : '立即发送' }}
          </el-button>
          <el-checkbox v-model="messageForm.sync" label="同步发送" style="margin-left: 16px;" />
        </div>
      </el-form>
    </div>

    <!-- 预览对话框 -->
    <el-dialog
      v-model="previewVisible"
      title="消息预览"
      width="600px"
    >
      <div class="preview-content">
        <div class="preview-item">
          <strong>标题：</strong>{{ messageForm.title || '无标题' }}
        </div>
        <div class="preview-item">
          <strong>内容：</strong>
          <div class="content-preview" v-html="getPreviewContent()"></div>
        </div>
        <div class="preview-item">
          <strong>接收者：</strong>{{ messageForm.recipient }}
        </div>
        <div class="preview-item">
          <strong>渠道：</strong>{{ getChannelTypeName(messageForm.channelType) }}
        </div>
        <div class="preview-item">
          <strong>优先级：</strong>{{ getPriorityName(messageForm.priority) }}
        </div>
        <div v-if="messageForm.scheduledAt" class="preview-item">
          <strong>发送时间：</strong>{{ messageForm.scheduledAt }}
        </div>
        <div class="preview-item">
          <strong>发送方式：</strong>{{ messageForm.sync ? '同步发送' : '异步发送' }}
        </div>
      </div>
      
      <template #footer>
        <el-button @click="previewVisible = false">关闭</el-button>
        <el-button
          type="primary"
          :loading="sending"
          @click="confirmSend"
        >
          确认发送
        </el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Message, Setting, Tools, Edit, DataLine, Plus, Delete
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import { useMessageStore } from '@/stores/message'
import { useChannelStore } from '@/stores/channel'
import { useTemplateStore } from '@/stores/template'

const messageStore = useMessageStore()
const channelStore = useChannelStore()
const templateStore = useTemplateStore()

// 响应式数据
const messageFormRef = ref()
const sending = ref(false)
const previewVisible = ref(false)
const availableChannels = ref([])
const availableTemplates = ref([])
const templateVariables = ref([])

// 表单数据
const messageForm = reactive({
  title: '',
  content: '',
  contentType: 'text',
  recipient: '',
  channelType: '',
  channelId: null,
  templateId: null,
  source: '',
  priority: 'medium',
  scheduledAt: null,
  maxRetries: 3,
  variables: {},
  metadata: {},
  sync: false
})

// 元数据列表
const metadataList = ref([])

// 表单验证规则
const messageFormRules = {
  content: [
    { required: true, message: '请输入消息内容', trigger: 'blur' }
  ],
  recipient: [
    { required: true, message: '请输入接收者', trigger: 'blur' }
  ],
  channelType: [
    { required: true, message: '请选择渠道类型', trigger: 'change' }
  ],
  source: [
    { required: true, message: '请输入消息来源', trigger: 'blur' }
  ]
}

// 方法
const getRecipientPlaceholder = () => {
  const placeholders = {
    email: '请输入邮箱地址',
    sms: '请输入手机号码',
    push: '请输入设备Token',
    webhook: '请输入Webhook URL'
  }
  return placeholders[messageForm.channelType] || '请输入接收者'
}

const getChannelTypeName = (type) => {
  const names = {
    email: '邮件',
    sms: '短信',
    push: '推送',
    webhook: 'Webhook'
  }
  return names[type] || type
}

const getPriorityName = (priority) => {
  const names = {
    low: '低',
    medium: '中',
    high: '高',
    urgent: '紧急'
  }
  return names[priority] || priority
}

const disabledDate = (time) => {
  return time.getTime() < Date.now() - 8.64e7 // 不能选择过去的时间
}

const handleChannelTypeChange = async () => {
  messageForm.channelId = null
  await loadChannelsByType()
}

const handleTemplateChange = async () => {
  if (messageForm.templateId) {
    await loadTemplateVariables()
  } else {
    templateVariables.value = []
    messageForm.variables = {}
  }
}

const addMetadata = () => {
  metadataList.value.push({ key: '', value: '' })
}

const removeMetadata = (index) => {
  metadataList.value.splice(index, 1)
}

const getPreviewContent = () => {
  if (messageForm.contentType === 'html') {
    return messageForm.content
  }
  return messageForm.content.replace(/\n/g, '<br>')
}

const loadChannelsByType = async () => {
  if (!messageForm.channelType) {
    availableChannels.value = []
    return
  }

  try {
    const data = await channelStore.getChannelsByType(messageForm.channelType)
    availableChannels.value = data.filter(channel => channel.enabled)
  } catch (error) {
    console.error('加载渠道列表失败:', error)
    availableChannels.value = []
  }
}

const loadTemplates = async () => {
  try {
    const data = await templateStore.getTemplates()
    availableTemplates.value = data.list || data
  } catch (error) {
    console.error('加载模板列表失败:', error)
    availableTemplates.value = []
  }
}

const loadTemplateVariables = async () => {
  try {
    // 从已加载的模板列表中找到选中的模板
    const selectedTemplate = availableTemplates.value.find(template => template.id === messageForm.templateId)

    if (!selectedTemplate) {
      templateVariables.value = []
      messageForm.variables = {}
      return
    }

    // 解析模板的variables字段
    let variablesData = []
    if (selectedTemplate.variables) {
      try {
        if (typeof selectedTemplate.variables === 'string') {
          // 如果是JSON字符串，解析它
          const parsedVariables = JSON.parse(selectedTemplate.variables)
          variablesData = Object.entries(parsedVariables).map(item => ({
            name: item.name,
            label: item.value,
            defaultValue: item.example
          }))
        } else if (Array.isArray(selectedTemplate.variables)) {
          // 如果已经是数组格式
          variablesData = selectedTemplate.variables
        } else if (typeof selectedTemplate.variables === 'object') {
          // 如果是对象格式，转换为数组
          variablesData = Object.entries(selectedTemplate.variables).map(item => ({
            name: item.name,
            label: item.value,
            defaultValue: item.example
          }))
        }
      } catch (parseError) {
        console.warn('解析模板变量失败:', parseError)
        variablesData = []
      }
    }
    // 解析配置中的模板类型
    if (selectedTemplate.settings && selectedTemplate.settings.content_type) {
      messageForm.contentType = selectedTemplate.settings.content_type
    }

    templateVariables.value = variablesData

    // 初始化变量值
    messageForm.variables = {}
    templateVariables.value.forEach(variable => {
      messageForm.variables[variable.key] = variable.example || ''
    })

    // 如果模板有内容，也可以填充到消息内容中
    if (selectedTemplate.content) {
      messageForm.title = selectedTemplate.name
      messageForm.content = selectedTemplate.content
    }

  } catch (error) {
    console.error('加载模板变量失败:', error)
    templateVariables.value = []
    messageForm.variables = {}
  }
}

const resetForm = () => {
  messageFormRef.value.resetFields()
  metadataList.value = []
  templateVariables.value = []
  messageForm.variables = {}
  messageForm.metadata = {}
}

const previewMessage = async () => {
  try {
    await messageFormRef.value.validate()
    previewVisible.value = true
  } catch (error) {
    ElMessage.error('请先完善表单信息')
  }
}

const sendMessage = async () => {
  try {
    await messageFormRef.value.validate()
    previewVisible.value = true
  } catch (error) {
    ElMessage.error('请先完善表单信息')
  }
}

const confirmSend = async () => {
  try {
    sending.value = true

    // 构建元数据
    const metadata = {}
    metadataList.value.forEach(item => {
      if (item.key && item.value) {
        metadata[item.key] = item.value
      }
    })
    // 构建发送请求
    const messageRequest = {
      title: messageForm.title,
      content: messageForm.content,
      content_type: messageForm.contentType,
      recipient: messageForm.recipient,
      channel_type: messageForm.channelType,
      channel_id: messageForm.channelId,
      template_id: messageForm.templateId,
      source: messageForm.source,
      priority: messageForm.priority,
      scheduled_at: messageForm.scheduledAt,
      max_retries: messageForm.maxRetries,
      variables: messageForm.variables,
      metadata: metadata,
      sync: messageForm.sync
    }

    const result = await messageStore.sendMessage(messageRequest)

    ElMessage.success(messageForm.scheduledAt ? '定时消息创建成功' : '消息发送成功')
    previewVisible.value = false
    resetForm()

  } catch (error) {
    console.error('发送消息失败:', error)
    ElMessage.error('发送失败，请重试')
  } finally {
    sending.value = false
  }
}

// 初始化
onMounted(() => {
  loadTemplates()
})
</script>

<style lang="scss" scoped>
.send-message-container {
  max-width: 800px;
  margin: 0 auto;
}

.message-form {
  .form-section {
    margin-bottom: 24px;

    .section-header {
      display: flex;
      align-items: center;
      gap: 8px;
      font-weight: 600;
    }
  }
}

.metadata-container {
  .metadata-item {
    display: flex;
    align-items: center;
    margin-bottom: 12px;
  }
}

.form-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 24px 0;
}

.preview-content {
  .preview-item {
    margin-bottom: 16px;

    .content-preview {
      margin-top: 8px;
      padding: 12px;
      background: var(--el-fill-color-lighter);
      border-radius: 6px;
      max-height: 200px;
      overflow-y: auto;
    }
  }
}

.danger-text {
  color: var(--el-color-danger);
}
</style>
