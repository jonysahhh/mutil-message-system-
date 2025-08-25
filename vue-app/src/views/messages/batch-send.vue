<template>
  <PageContainer title="批量发送" subtitle="批量发送消息到多个接收者">
    <div class="batch-send-container">
      <el-steps :active="currentStep" finish-status="success" class="steps">
        <el-step title="选择发送方式" />
        <el-step title="配置消息内容" />
        <el-step title="确认发送" />
      </el-steps>

      <!-- 步骤1：选择发送方式 -->
      <div v-if="currentStep === 0" class="step-content">
        <el-card shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Upload /></el-icon>
              <span>选择发送方式</span>
            </div>
          </template>
          
          <el-radio-group v-model="sendMode" class="send-mode-group">
            <el-radio label="manual" class="mode-option">
              <div class="mode-content">
                <div class="mode-title">手动输入</div>
                <div class="mode-desc">手动输入接收者列表</div>
              </div>
            </el-radio>
            
            <el-radio label="file" class="mode-option">
              <div class="mode-content">
                <div class="mode-title">文件导入</div>
                <div class="mode-desc">从CSV/Excel文件导入接收者</div>
              </div>
            </el-radio>
            
            <el-radio label="template" class="mode-option">
              <div class="mode-content">
                <div class="mode-title">使用模板</div>
                <div class="mode-desc">使用预定义的接收者模板</div>
              </div>
            </el-radio>
          </el-radio-group>

          <!-- 手动输入 -->
          <div v-if="sendMode === 'manual'" class="input-section">
            <el-form-item label="接收者列表">
              <el-input
                v-model="recipientText"
                type="textarea"
                :rows="8"
                placeholder="请输入接收者，每行一个（支持邮箱、手机号等）"
              />
              <div class="input-tip">
                支持格式：user@example.com 或 138****8888，每行一个
              </div>
            </el-form-item>
          </div>

          <!-- 文件导入 -->
          <div v-if="sendMode === 'file'" class="upload-section">
            <el-upload
              ref="uploadRef"
              :auto-upload="false"
              :on-change="handleFileChange"
              :before-remove="handleFileRemove"
              accept=".csv,.xlsx,.xls"
              drag
            >
              <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
              <div class="el-upload__text">
                将文件拖到此处，或<em>点击上传</em>
              </div>
              <template #tip>
                <div class="el-upload__tip">
                  支持CSV、Excel格式，文件大小不超过10MB
                </div>
              </template>
            </el-upload>
            
            <div v-if="uploadedFile" class="file-info">
              <div class="file-name">{{ uploadedFile.name }}</div>
              <el-button type="text" @click="parseFile">解析文件</el-button>
            </div>
          </div>

          <!-- 使用模板 -->
          <div v-if="sendMode === 'template'" class="template-section">
            <el-select
              v-model="selectedTemplate"
              placeholder="请选择接收者模板"
              style="width: 100%"
            >
              <el-option
                v-for="template in recipientTemplates"
                :key="template.id"
                :label="template.name"
                :value="template.id"
              />
            </el-select>
          </div>
        </el-card>

        <div class="step-actions">
          <el-button type="primary" @click="nextStep" :disabled="!canProceed">
            下一步
          </el-button>
        </div>
      </div>

      <!-- 步骤2：配置消息内容 -->
      <div v-if="currentStep === 1" class="step-content">
        <el-form
          ref="batchFormRef"
          :model="batchForm"
          :rules="batchFormRules"
          label-width="120px"
        >
          <!-- 消息内容 -->
          <el-card class="form-section" shadow="never">
            <template #header>
              <div class="section-header">
                <el-icon><Message /></el-icon>
                <span>消息内容</span>
              </div>
            </template>
            
            <el-form-item label="使用模板">
              <el-select
                v-model="batchForm.templateId"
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

            <el-form-item label="消息标题" prop="title">
              <el-input
                v-model="batchForm.title"
                placeholder="请输入消息标题"
              />
            </el-form-item>
            
            <el-form-item label="消息内容" prop="content">
              <el-input
                v-model="batchForm.content"
                type="textarea"
                :rows="6"
                placeholder="请输入消息内容，支持变量：{name}、{email}等"
              />
            </el-form-item>
            
            <el-form-item label="内容类型">
              <el-radio-group v-model="batchForm.contentType">
                <el-radio label="text">纯文本</el-radio>
                <el-radio label="html">HTML</el-radio>
              </el-radio-group>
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
              :key="variable.name"
              :label="variable.label || variable.name"
            >
              <el-input
                v-model="batchForm.variables[variable.name]"
                :placeholder="`请输入${variable.label || variable.name}`"
              />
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
              <el-select v-model="batchForm.channelType">
                <el-option label="邮件" value="email" />
                <el-option label="短信" value="sms" />
                <el-option label="推送" value="push" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="消息来源" prop="source">
              <el-input
                v-model="batchForm.source"
                placeholder="请输入消息来源"
              />
            </el-form-item>
            
            <el-form-item label="优先级">
              <el-radio-group v-model="batchForm.priority">
                <el-radio label="low">低</el-radio>
                <el-radio label="medium">中</el-radio>
                <el-radio label="high">高</el-radio>
              </el-radio-group>
            </el-form-item>
            
            <el-form-item label="发送速率">
              <el-input-number
                v-model="batchForm.sendRate"
                :min="1"
                :max="1000"
                placeholder="每分钟发送数量"
              />
              <span class="form-tip">条/分钟</span>
            </el-form-item>
          </el-card>
        </el-form>

        <div class="step-actions">
          <el-button @click="prevStep">上一步</el-button>
          <el-button type="primary" @click="nextStep">下一步</el-button>
        </div>
      </div>

      <!-- 步骤3：确认发送 -->
      <div v-if="currentStep === 2" class="step-content">
        <el-card shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><View /></el-icon>
              <span>发送确认</span>
            </div>
          </template>
          
          <div class="confirm-info">
            <div class="info-item">
              <strong>接收者数量：</strong>{{ recipientList.length }} 个
            </div>
            <div class="info-item">
              <strong>消息标题：</strong>{{ batchForm.title }}
            </div>
            <div class="info-item">
              <strong>渠道类型：</strong>{{ getChannelTypeName(batchForm.channelType) }}
            </div>
            <div class="info-item">
              <strong>发送速率：</strong>{{ batchForm.sendRate }} 条/分钟
            </div>
            <div class="info-item">
              <strong>预计完成时间：</strong>{{ getEstimatedTime() }}
            </div>
          </div>

          <!-- 接收者预览 -->
          <div class="recipients-preview">
            <h4>接收者预览（前10个）</h4>
            <el-table :data="recipientList.slice(0, 10)" size="small">
              <el-table-column prop="recipient" label="接收者" />
              <el-table-column prop="name" label="姓名" />
              <el-table-column prop="variables" label="变量" width="200">
                <template #default="{ row }">
                  <el-tag
                    v-for="(value, key) in row.variables"
                    :key="key"
                    size="small"
                    class="variable-tag"
                  >
                    {{ key }}: {{ value }}
                  </el-tag>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-card>

        <div class="step-actions">
          <el-button @click="prevStep">上一步</el-button>
          <el-button
            type="primary"
            :loading="sending"
            @click="confirmBatchSend"
          >
            确认发送
          </el-button>
        </div>
      </div>
    </div>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import {
  Upload, UploadFilled, Message, Setting, View, Edit
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import { useMessageStore } from '@/stores/message'
import { useTemplateStore } from '@/stores/template'

const messageStore = useMessageStore()
const templateStore = useTemplateStore()

// 响应式数据
const currentStep = ref(0)
const sendMode = ref('manual')
const sending = ref(false)
const uploadRef = ref()
const batchFormRef = ref()

// 文件相关
const uploadedFile = ref(null)
const recipientText = ref('')
const selectedTemplate = ref(null)
const recipientTemplates = ref([])
const availableTemplates = ref([])
const templateVariables = ref([])

// 接收者列表
const recipientList = ref([])

// 批量发送表单
const batchForm = reactive({
  title: '',
  content: '',
  contentType: 'text',
  channelType: 'email',
  source: '',
  priority: 'medium',
  sendRate: 60,
  templateId: null,
  variables: {}
})

// 表单验证规则
const batchFormRules = {
  title: [
    { required: true, message: '请输入消息标题', trigger: 'blur' }
  ],
  content: [
    { required: true, message: '请输入消息内容', trigger: 'blur' }
  ],
  channelType: [
    { required: true, message: '请选择渠道类型', trigger: 'change' }
  ],
  source: [
    { required: true, message: '请输入消息来源', trigger: 'blur' }
  ]
}

// 计算属性
const canProceed = computed(() => {
  if (sendMode.value === 'manual') {
    return recipientText.value.trim().length > 0
  } else if (sendMode.value === 'file') {
    return uploadedFile.value !== null
  } else if (sendMode.value === 'template') {
    return selectedTemplate.value !== null
  }
  return false
})

// 方法
const getChannelTypeName = (type) => {
  const names = {
    email: '邮件',
    sms: '短信',
    push: '推送'
  }
  return names[type] || type
}

const getEstimatedTime = () => {
  const totalCount = recipientList.value.length
  const rate = batchForm.sendRate
  const minutes = Math.ceil(totalCount / rate)

  if (minutes < 60) {
    return `约 ${minutes} 分钟`
  } else {
    const hours = Math.floor(minutes / 60)
    const remainingMinutes = minutes % 60
    return `约 ${hours} 小时 ${remainingMinutes} 分钟`
  }
}

const nextStep = async () => {
  if (currentStep.value === 0) {
    await processRecipients()
  } else if (currentStep.value === 1) {
    try {
      await batchFormRef.value.validate()
    } catch (error) {
      ElMessage.error('请完善表单信息')
      return
    }
  }

  if (currentStep.value < 2) {
    currentStep.value++
  }
}

const prevStep = () => {
  if (currentStep.value > 0) {
    currentStep.value--
  }
}

const processRecipients = async () => {
  try {
    if (sendMode.value === 'manual') {
      parseManualInput()
    } else if (sendMode.value === 'file') {
      await parseFile()
    } else if (sendMode.value === 'template') {
      await loadTemplateRecipients()
    }

    if (recipientList.value.length === 0) {
      ElMessage.error('没有有效的接收者')
      return
    }

    ElMessage.success(`成功解析 ${recipientList.value.length} 个接收者`)
  } catch (error) {
    ElMessage.error('处理接收者失败')
    console.error(error)
  }
}

const parseManualInput = () => {
  const lines = recipientText.value.split('\n').filter(line => line.trim())
  recipientList.value = lines.map((line, index) => ({
    id: index + 1,
    recipient: line.trim(),
    name: '',
    variables: {}
  }))
}

const handleFileChange = (file) => {
  uploadedFile.value = file
}

const handleFileRemove = () => {
  uploadedFile.value = null
  recipientList.value = []
}

const parseFile = async () => {
  if (!uploadedFile.value) {
    ElMessage.error('请先上传文件')
    return
  }

  try {
    // 这里应该解析CSV/Excel文件
    // 暂时使用模拟数据
    recipientList.value = [
      { id: 1, recipient: 'user1@example.com', name: '用户1', variables: { name: '用户1' } },
      { id: 2, recipient: 'user2@example.com', name: '用户2', variables: { name: '用户2' } },
      { id: 3, recipient: 'user3@example.com', name: '用户3', variables: { name: '用户3' } }
    ]

    ElMessage.success('文件解析成功')
  } catch (error) {
    ElMessage.error('文件解析失败')
    console.error(error)
  }
}

const loadTemplateRecipients = async () => {
  try {
    // 这里应该从后端加载模板接收者
    // 暂时使用模拟数据
    recipientList.value = [
      { id: 1, recipient: 'template1@example.com', name: '模板用户1', variables: { name: '模板用户1' } },
      { id: 2, recipient: 'template2@example.com', name: '模板用户2', variables: { name: '模板用户2' } }
    ]
  } catch (error) {
    ElMessage.error('加载模板接收者失败')
    console.error(error)
  }
}

const handleTemplateChange = async () => {
  if (batchForm.templateId) {
    const selectedTemplate = availableTemplates.value.find(t => t.id === batchForm.templateId)
    if (selectedTemplate) {
      batchForm.title = selectedTemplate.name
      batchForm.content = selectedTemplate.content
      await handleBatchTemplateChange()
    }
  } else {
    batchForm.variables = {}
    templateVariables.value = []
  }
}

onMounted(() => {
  loadTemplates()
})

const getExampleValue = (key, description) => {
  const lowerKey = key.toLowerCase()
  const lowerDesc = (description || '').toLowerCase()

  if (lowerKey.includes('name') || lowerKey.includes('用户') || lowerDesc.includes('姓名')) {
    return '张三'
  } else if (lowerKey.includes('email') || lowerDesc.includes('邮箱')) {
    return 'user@example.com'
  } else if (lowerKey.includes('phone') || lowerDesc.includes('手机') || lowerDesc.includes('电话')) {
    return '138****8888'
  } else if (lowerKey.includes('time') || lowerKey.includes('date') || lowerDesc.includes('时间') || lowerDesc.includes('日期')) {
    return '2024-12-12 10:30:00'
  } else if (lowerKey.includes('amount') || lowerKey.includes('money') || lowerDesc.includes('金额') || lowerDesc.includes('价格')) {
    return '¥99.00'
  } else if (lowerKey.includes('order') || lowerDesc.includes('订单')) {
    return 'ORD20241212001'
  } else if (lowerKey.includes('code') || lowerDesc.includes('验证码') || lowerDesc.includes('代码')) {
    return '123456'
  } else if (lowerKey.includes('url') || lowerKey.includes('link') || lowerDesc.includes('链接')) {
    return 'https://example.com'
  } else {
    return '示例值'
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

const handleBatchTemplateChange = async () => {
  const selectedTemplate = availableTemplates.value.find(t => t.id === batchForm.templateId)

  if (selectedTemplate) {
    batchForm.title = selectedTemplate.name
    batchForm.content = selectedTemplate.content

    let variablesData = []
    if (selectedTemplate.variables) {
      try {
        const parsed = typeof selectedTemplate.variables === 'string'
          ? JSON.parse(selectedTemplate.variables)
          : selectedTemplate.variables;

        variablesData = Object.entries(parsed).map(([key, value]) => ({
          name: key,
          label: value || key,
          defaultValue: getExampleValue(key, value)
        }))
      } catch (e) {
        console.warn('解析模板变量失败', e)
        variablesData = []
      }
    }
    templateVariables.value = variablesData

    batchForm.variables = {}
    templateVariables.value.forEach(variable => {
      batchForm.variables[variable.name] = variable.defaultValue || ''
    })
  } else {
    templateVariables.value = []
    batchForm.variables = {}
  }
}

onMounted(() => {
  loadTemplates()
})

const confirmBatchSend = async () => {
  try {
    sending.value = true

    // 构建批量发送请求
    const batchRequest = {
      title: batchForm.title,
      content: batchForm.content,
      content_type: batchForm.contentType,
      channel_type: batchForm.channelType,
      source: batchForm.source,
      priority: batchForm.priority,
      send_rate: batchForm.sendRate,
      recipients: recipientList.value.map(item => ({
        recipient: item.recipient,
        variables: item.variables
      }))
    }

    const result = await messageStore.sendBatchMessages(batchRequest)

    ElMessage.success(`批量发送任务已创建，任务ID: ${result.taskId || 'N/A'}`)

    // 重置表单
    currentStep.value = 0
    recipientList.value = []
    recipientText.value = ''
    uploadedFile.value = null

  } catch (error) {
    console.error('批量发送失败:', error)
    ElMessage.error('批量发送失败，请重试')
  } finally {
    sending.value = false
  }
}
</script>

<style lang="scss" scoped>
.batch-send-container {
  max-width: 1000px;
  margin: 0 auto;
}

.steps {
  margin-bottom: 32px;
}

.step-content {
  margin-bottom: 24px;
}

.send-mode-group {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
  margin-bottom: 24px;

  .mode-option {
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
    padding: 20px;
    cursor: pointer;
    transition: all 0.3s ease;

    &:hover {
      border-color: var(--el-color-primary);
    }

    :deep(.el-radio__input.is-checked + .el-radio__label) {
      color: var(--el-color-primary);
    }

    .mode-content {
      .mode-title {
        font-size: 16px;
        font-weight: 600;
        margin-bottom: 4px;
      }

      .mode-desc {
        font-size: 14px;
        color: var(--el-text-color-secondary);
      }
    }
  }
}

.input-section {
  .input-tip {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 8px;
  }
}

.upload-section {
  .file-info {
    margin-top: 16px;
    padding: 12px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;
    display: flex;
    justify-content: space-between;
    align-items: center;

    .file-name {
      font-weight: 500;
    }
  }
}

.form-section {
  margin-bottom: 24px;

  .section-header {
    display: flex;
    align-items: center;
    gap: 8px;
    font-weight: 600;
  }
}

.form-tip {
  margin-left: 8px;
  color: var(--el-text-color-secondary);
}

.step-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 24px 0;
}

.confirm-info {
  margin-bottom: 24px;

  .info-item {
    margin-bottom: 12px;
    font-size: 14px;
  }
}

.recipients-preview {
  h4 {
    margin-bottom: 16px;
    color: var(--el-text-color-primary);
  }

  .variable-tag {
    margin-right: 4px;
    margin-bottom: 4px;
  }
}
</style>
