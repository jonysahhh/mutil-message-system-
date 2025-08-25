<template>
  <PageContainer title="渠道管理" subtitle="直观的渠道状态展示和配置管理">
    <template #extra>
      <el-button type="primary" @click="handleAddChannel">
        <el-icon><Plus /></el-icon>
        新增渠道
      </el-button>
    </template>
    
    <!-- 渠道概览 -->
    <div class="channels-overview">
      <div class="overview-grid">
        <MetricCard
          :value="channelStats.total"
          label="总渠道数"
          icon="Connection"
          icon-color="#1890ff"
        />
        <MetricCard
          :value="channelStats.active"
          label="活跃渠道"
          icon="CircleCheck"
          icon-color="#52c41a"
        />
        <MetricCard
          :value="channelStats.error"
          label="异常渠道"
          icon="CircleClose"
          icon-color="#f5222d"
        />
        <MetricCard
          :value="`${channelStats.healthRate}%`"
          label="健康率"
          icon="TrendCharts"
          icon-color="#52c41a"
        />
      </div>
    </div>
    
    <!-- 渠道列表 -->
    <div class="channels-grid">
      <div
        v-for="channel in channels"
        :key="channel.id"
        class="channel-card"
        :class="{ 'disabled': !channel.enabled }"
      >
        <el-card shadow="hover">
          <div class="channel-header">
            <div class="channel-icon">
              <el-icon :size="32" :color="getChannelColor(channel.type)">
                <component :is="getChannelIcon(channel.type)" />
              </el-icon>
            </div>
            <div class="channel-info">
              <h3 class="channel-name">{{ channel.name }}</h3>
              <p class="channel-desc">{{ channel.description }}</p>
            </div>
            <div class="channel-status">
              <StatusIndicator :status="channel.status" />
            </div>
          </div>
          
          <div class="channel-metrics">
            <div class="metric-item">
              <span class="metric-label">今日发送</span>
              <span class="metric-value">{{ channel.todaySent || 0 }}</span>
            </div>
            <div class="metric-item">
              <span class="metric-label">成功率</span>
              <span class="metric-value">{{ channel.successRate || 0 }}%</span>
            </div>
            <div class="metric-item">
              <span class="metric-label">平均延迟</span>
              <span class="metric-value">{{ channel.avgLatency || 0 }}ms</span>
            </div>
          </div>
          
          <div class="channel-config">
            <div class="config-item">
              <span class="config-label">端点地址:</span>
              <span class="config-value">{{ channel.endpoint || '-' }}</span>
            </div>
            <div class="config-item">
              <span class="config-label">最大并发:</span>
              <span class="config-value">{{ channel.maxConcurrency || '-' }}</span>
            </div>
            <div class="config-item">
              <span class="config-label">超时时间:</span>
              <span class="config-value">{{ channel.timeout || '-' }}s</span>
            </div>
          </div>
          
          <div class="channel-actions">
            <el-switch
              v-model="channel.enabled"
              active-text="启用"
              inactive-text="禁用"
              @change="handleToggleChannel(channel)"
            />
            <el-button size="small" @click="handleTestChannel(channel)">
              <el-icon><Promotion /></el-icon>
              测试
            </el-button>
            <el-button size="small" @click="handleEditChannel(channel)">
              <el-icon><Edit /></el-icon>
              配置
            </el-button>
            <el-dropdown trigger="click" @command="handleChannelAction">
              <el-button size="small">
                <el-icon><MoreFilled /></el-icon>
              </el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item :command="{ action: 'view', channel }">
                    查看详情
                  </el-dropdown-item>
                  <el-dropdown-item :command="{ action: 'logs', channel }">
                    查看日志
                  </el-dropdown-item>
                  <el-dropdown-item :command="{ action: 'stats', channel }">
                    统计信息
                  </el-dropdown-item>
                  <el-dropdown-item :command="{ action: 'delete', channel }" divided>
                    删除渠道
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-card>
      </div>
    </div>
    
    <!-- 渠道配置对话框 -->
    <el-dialog
      v-model="configDialogVisible"
      :title="isEditing ? '编辑渠道' : '新增渠道'"
      width="600px"
    >
      <el-form
        ref="channelFormRef"
        :model="channelForm"
        :rules="channelFormRules"
        label-width="100px"
      >
        <el-form-item label="渠道类型" prop="type">
          <el-select
            v-model="channelForm.type"
            placeholder="请选择渠道类型"
            :disabled="isEditing"
          >
            <el-option label="邮件" value="email" />
            <el-option label="短信" value="sms" />
            <el-option label="Webhook" value="webhook" />
          </el-select>
        </el-form-item>
        
        <el-form-item label="渠道名称" prop="name">
          <el-input v-model="channelForm.name" placeholder="请输入渠道名称" />
        </el-form-item>
        
        <el-form-item label="描述信息">
          <el-input
            v-model="channelForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入描述信息"
          />
        </el-form-item>
        
        <el-form-item label="端点地址" prop="endpoint">
          <el-input v-model="channelForm.endpoint" placeholder="请输入端点地址" />
        </el-form-item>
        
        <el-form-item label="认证配置">
          <div class="auth-config-json-container">
            <div class="json-editor-header">
              <div class="json-status">
                <el-icon v-if="isValidJson" class="json-valid"><CircleCheck /></el-icon>
                <el-icon v-else class="json-invalid"><CircleClose /></el-icon>
                <span :class="{ 'json-valid-text': isValidJson, 'json-invalid-text': !isValidJson }">
                  {{ isValidJson ? 'JSON格式正确' : 'JSON格式错误' }}
                </span>
              </div>  
              <div class="json-actions">
                <el-button size="small" @click="formatAuthConfig">
                  <el-icon><Document /></el-icon>
                  格式化
                </el-button>
                <el-button size="small" @click="clearAuthConfig">
                  <el-icon><Delete /></el-icon>
                  清空
                </el-button>
              </div>
            </div>

            <el-input
              v-model="authConfigJson"
              type="textarea"
              :rows="8"
              placeholder="请输入JSON格式的认证配置"
              @input="validateAuthConfigJson"
              class="json-editor"
            />

            <div class="form-tip">
              <div>支持嵌套对象，示例格式：</div>
              <pre class="json-example">{{
`{
  "access_key": "your_access_key",
  "secret": "your_secret",
  "oauth": {
    "client_id": "client_id",
    "client_secret": "client_secret",
    "scope": ["read", "write"]
  },
  "region": "us-east-1"
}`
              }}</pre>
            </div>
          </div>
        </el-form-item>
        
        <el-form-item label="最大并发">
          <el-input-number
            v-model="channelForm.maxConcurrency"
            :min="1"
            :max="1000"
            placeholder="最大并发数"
          />
        </el-form-item>
        
        <el-form-item label="超时时间">
          <el-input-number
            v-model="channelForm.timeout"
            :min="1"
            :max="300"
            placeholder="超时时间(秒)"
          />
        </el-form-item>
        
        <el-form-item label="重试次数">
          <el-input-number
            v-model="channelForm.maxRetries"
            :min="0"
            :max="10"
            placeholder="最大重试次数"
          />
        </el-form-item>
        
        <el-form-item label="启用状态">
          <el-switch
            v-model="channelForm.enabled"
            active-text="启用"
            inactive-text="禁用"
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="configDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSaveChannel">保存</el-button>
      </template>
    </el-dialog>
    
    <!-- 测试对话框 -->
    <el-dialog
      v-model="testDialogVisible"
      title="渠道测试"
      width="500px"
    >
      <el-form :model="testForm" label-width="80px">
        <el-form-item label="接收者">
          <el-input
            v-model="testForm.recipient"
            :placeholder="getTestPlaceholder(selectedChannel?.type)"
          />
        </el-form-item>
        
        <el-form-item label="测试内容">
          <el-input
            v-model="testForm.content"
            type="textarea"
            :rows="3"
            placeholder="请输入测试内容"
          />
        </el-form-item>
      </el-form>
      
      <div v-if="testResult" class="test-result">
        <h4>测试结果</h4>
        <div class="result-item">
          <span class="result-label">状态:</span>
          <el-tag :type="testResult.success ? 'success' : 'danger'">
            {{ testResult.success ? '成功' : '失败' }}
          </el-tag>
        </div>
        <div v-if="testResult.message" class="result-item">
          <span class="result-label">消息:</span>
          <span>{{ testResult.message }}</span>
        </div>
        <div v-if="testResult.latency" class="result-item">
          <span class="result-label">延迟:</span>
          <span>{{ testResult.latency }}ms</span>
        </div>
      </div>
      
      <template #footer>
        <el-button @click="testDialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="runChannelTest">执行测试</el-button>
      </template>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Connection, CircleCheck, CircleClose, TrendCharts,
  Promotion, Edit, MoreFilled, Message, ChatDotSquare, Bell, Link, Delete, Document
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import MetricCard from '@/components/MetricCard.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import { useChannelStore } from '@/stores/channel'

const channelStore = useChannelStore()

// 响应式数据
const channels = ref([])
const configDialogVisible = ref(false)
const testDialogVisible = ref(false)
const isEditing = ref(false)
const selectedChannel = ref(null)
const channelFormRef = ref()

// 认证配置JSON
const authConfigJson = ref('{}')
const isValidJson = ref(true)

// 表单数据
const channelForm = reactive({
  type: '',
  name: '',
  description: '',
  endpoint: '',
  auth_config: '',
  maxConcurrency: 10,
  timeout: 30,
  maxRetries: 3,
  settings: '',
  enabled: true
})

const testForm = reactive({
  recipient: '',
  content: '这是一条测试消息'
})

const testResult = ref(null)

// 表单验证规则
const channelFormRules = {
  type: [{ required: true, message: '请选择渠道类型', trigger: 'change' }],
  name: [{ required: true, message: '请输入渠道名称', trigger: 'blur' }],
  endpoint: [{ required: true, message: '请输入端点地址', trigger: 'blur' }]
}

// 计算属性
const channelStats = computed(() => {
  const total = channels.value.length
  const active = channels.value.filter(c => c.status === 'success').length
  const error = channels.value.filter(c => c.status === 'error').length
  const healthRate = total > 0 ? Math.round((active / total) * 100) : 0
  
  return { total, active, error, healthRate }
})

// 方法
const getChannelIcon = (type) => {
  const iconMap = {
    email: 'Message',
    sms: 'ChatDotSquare',
    push: 'Bell',
    webhook: 'Link'
  }
  return iconMap[type] || 'Connection'
}

const getChannelColor = (type) => {
  const colorMap = {
    email: '#1890ff',
    sms: '#52c41a',
    push: '#faad14',
    webhook: '#722ed1'
  }
  return colorMap[type] || '#1890ff'
}

const getTestPlaceholder = (type) => {
  const placeholderMap = {
    email: '请输入邮箱地址',
    sms: '请输入手机号码',
    push: '请输入设备Token',
    webhook: '请输入Webhook URL'
  }
  return placeholderMap[type] || '请输入接收者'
}

// 验证JSON格式
const validateAuthConfigJson = () => {
  try {
    if (!authConfigJson.value.trim()) {
      authConfigJson.value = '{}'
      isValidJson.value = true
      return
    }
    JSON.parse(authConfigJson.value)
    isValidJson.value = true
  } catch (error) {
    isValidJson.value = false
  }
}

// 格式化JSON
const formatAuthConfig = () => {
  try {
    if (!authConfigJson.value.trim()) {
      authConfigJson.value = '{}'
      return
    }
    const parsed = JSON.parse(authConfigJson.value)
    authConfigJson.value = JSON.stringify(parsed, null, 2)
    isValidJson.value = true
    ElMessage.success('JSON格式化成功')
  } catch (error) {
    ElMessage.error('JSON格式错误，无法格式化')
  }
}

// 清空认证配置
const clearAuthConfig = () => {
  authConfigJson.value = '{}'
  isValidJson.value = true
}

// 获取认证配置对象
const getAuthConfigObject = () => {
  try {
    return JSON.parse(authConfigJson.value || '{}')
  } catch (error) {
    return {}
  }
}

// 设置认证配置JSON
const setAuthConfigJson = (authConfig) => {
  try {
    if (!authConfig || typeof authConfig !== 'object') {
      authConfigJson.value = '{}'
    } else {
      authConfigJson.value = JSON.stringify(authConfig, null, 2)
    }
    isValidJson.value = true
  } catch (error) {
    authConfigJson.value = '{}'
    isValidJson.value = true
  }
}

const handleAddChannel = () => {
  isEditing.value = false
  Object.keys(channelForm).forEach(key => {
    if (key === 'auth_config') {
      channelForm[key] = {}
    } else if (key === 'settings') {
      channelForm[key] = {}
    } else if (typeof channelForm[key] === 'boolean') {
      channelForm[key] = key === 'enabled'
    } else if (typeof channelForm[key] === 'number') {
      channelForm[key] = key === 'maxConcurrency' ? 10 : key === 'timeout' ? 30 : 3
    } else {
      channelForm[key] = ''
    }
  })
  // 重置认证配置JSON
  authConfigJson.value = '{}'
  isValidJson.value = true
  configDialogVisible.value = true
}

const handleEditChannel = (channel) => {
  isEditing.value = true
  selectedChannel.value = channel
  Object.assign(channelForm, channel)

  // 设置认证配置JSON
  setAuthConfigJson(channel.auth_config)

  configDialogVisible.value = true
}

const handleToggleChannel = async (channel) => {
  try {
    await channelStore.updateChannel(channel.id, { enabled: channel.enabled })
    ElMessage.success(`渠道已${channel.enabled ? '启用' : '禁用'}`)
  } catch (error) {
    ElMessage.error('操作失败')
    channel.enabled = !channel.enabled
  }
}

const handleTestChannel = (channel) => {
  selectedChannel.value = channel
  testForm.recipient = ''
  testForm.content = '这是一条测试消息'
  testResult.value = null
  testDialogVisible.value = true
}

const handleChannelAction = async ({ action, channel }) => {
  switch (action) {
    case 'view':
      ElMessage.info('查看详情功能开发中...')
      break
    case 'logs':
      ElMessage.info('查看日志功能开发中...')
      break
    case 'stats':
      ElMessage.info('统计信息功能开发中...')
      break
    case 'delete':
      try {
        await ElMessageBox.confirm('确定要删除这个渠道吗？', '删除确认', {
          type: 'warning'
        })
        await channelStore.deleteChannel(channel.id)
        channels.value = channels.value.filter(c => c.id !== channel.id)
        ElMessage.success('渠道已删除')
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error('删除失败')
        }
      }
      break
  }
}

const handleSaveChannel = async () => {
  try {
    await channelFormRef.value.validate()

    // 验证JSON格式
    if (!isValidJson.value) {
      ElMessage.error('认证配置JSON格式错误，请检查后重试')
      return
    }

    // 获取认证配置对象
    const authConfig = getAuthConfigObject()
    const channelData = {
      ...channelForm,
      auth_config: authConfig
    }

    if (isEditing.value) {
      await channelStore.updateChannel(selectedChannel.value.id, channelData)
      const index = channels.value.findIndex(c => c.id === selectedChannel.value.id)
      if (index !== -1) {
        channels.value[index] = { ...channels.value[index], ...channelData }
      }
      ElMessage.success('渠道更新成功')
    } else {
      const newChannel = await channelStore.createChannel(channelData)
      channels.value.unshift(newChannel)
      ElMessage.success('渠道创建成功')
    }

    configDialogVisible.value = false
  } catch (error) {
    if (error !== false) {
      ElMessage.error('保存失败')
    }
  }
}

const runChannelTest = async () => {
  try {
    const result = await channelStore.testChannel(selectedChannel.value.id, testForm)
    testResult.value = result
  } catch (error) {
    ElMessage.error('测试失败')
  }
}

const loadChannels = async () => {
  try {
    const data = await channelStore.getChannels()
    channels.value = data.list
  } catch (error) {
    ElMessage.error('加载渠道列表失败')
  }
}

// 初始化
onMounted(() => {
  loadChannels()
})
</script>

<style lang="scss" scoped>
.channels-overview {
  margin-bottom: 24px;

  .overview-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 16px;
  }
}

.channels-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(400px, 1fr));
  gap: 20px;
}

.channel-card {
  transition: all 0.3s ease;

  &.disabled {
    opacity: 0.6;

    :deep(.el-card) {
      background: var(--el-fill-color-lighter);
    }
  }

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.channel-header {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 20px;

  .channel-icon {
    flex-shrink: 0;
    width: 48px;
    height: 48px;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--el-fill-color-light);
    border-radius: 8px;
  }

  .channel-info {
    flex: 1;

    .channel-name {
      font-size: 18px;
      font-weight: 600;
      color: var(--el-text-color-primary);
      margin: 0 0 4px 0;
    }

    .channel-desc {
      font-size: 14px;
      color: var(--el-text-color-secondary);
      margin: 0;
      line-height: 1.4;
    }
  }

  .channel-status {
    flex-shrink: 0;
  }
}

.channel-metrics {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 16px;
  margin-bottom: 20px;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;

  .metric-item {
    text-align: center;

    .metric-label {
      display: block;
      font-size: 12px;
      color: var(--el-text-color-secondary);
      margin-bottom: 4px;
    }

    .metric-value {
      font-size: 16px;
      font-weight: 600;
      color: var(--el-text-color-primary);
    }
  }
}

.channel-config {
  margin-bottom: 20px;

  .config-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 8px 0;
    border-bottom: 1px solid var(--el-border-color-lighter);

    &:last-child {
      border-bottom: none;
    }

    .config-label {
      font-size: 14px;
      color: var(--el-text-color-secondary);
    }

    .config-value {
      font-size: 14px;
      color: var(--el-text-color-primary);
      font-family: 'Courier New', monospace;
    }
  }
}

.channel-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding-top: 16px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.test-result {
  margin-top: 20px;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 6px;

  h4 {
    margin-bottom: 12px;
    color: var(--el-text-color-primary);
  }

  .result-item {
    display: flex;
    align-items: center;
    margin-bottom: 8px;

    .result-label {
      font-weight: 500;
      margin-right: 8px;
      min-width: 60px;
    }
  }
}

// 认证配置JSON编辑器样式
.auth-config-json-container {
  .json-editor-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 12px;
    padding: 8px 12px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;

    .json-status {
      display: flex;
      align-items: center;
      gap: 6px;

      .json-valid {
        color: var(--el-color-success);
      }

      .json-invalid {
        color: var(--el-color-danger);
      }

      .json-valid-text {
        color: var(--el-color-success);
        font-size: 12px;
      }

      .json-invalid-text {
        color: var(--el-color-danger);
        font-size: 12px;
      }
    }

    .json-actions {
      display: flex;
      gap: 8px;
    }
  }

  .json-editor {
    font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
    font-size: 13px;

    :deep(.el-textarea__inner) {
      font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
      font-size: 13px;
      line-height: 1.5;
    }
  }

  .json-example {
    background: var(--el-fill-color-light);
    padding: 12px;
    border-radius: 6px;
    font-size: 12px;
    line-height: 1.4;
    margin-top: 8px;
    overflow-x: auto;
  }
}

.form-tip {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-top: 4px;
  line-height: 1.4;
}

.danger-text {
  color: var(--el-color-danger);

  &:hover {
    color: var(--el-color-danger-light-3);
  }
}

// 响应式设计
@media (max-width: 768px) {
  .channels-grid {
    grid-template-columns: 1fr;
  }

  .channel-metrics {
    grid-template-columns: 1fr;
    gap: 8px;
  }

  .channel-actions {
    flex-direction: column;
    align-items: stretch;
    gap: 8px;
  }

  .json-editor-header {
    flex-direction: column;
    gap: 8px;

    .json-actions {
      justify-content: center;
    }
  }

  .json-example {
    font-size: 11px;
  }
}
</style>
