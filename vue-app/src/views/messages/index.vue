<template>
  <PageContainer title="消息管理" subtitle="高效的消息查询、查看和管理功能">
    <template #extra>
      <el-dropdown @command="handleSendAction">
        <el-button type="primary">
          <el-icon><Plus /></el-icon>
          发送消息
          <el-icon class="el-icon--right"><ArrowDown /></el-icon>
        </el-button>
        <template #dropdown>
          <el-dropdown-menu>
            <el-dropdown-item command="single">
              <el-icon><Message /></el-icon>
              单条发送
            </el-dropdown-item>
            <el-dropdown-item command="batch">
              <el-icon><Collection /></el-icon>
              批量发送
            </el-dropdown-item>
            <el-dropdown-item command="import">
              <el-icon><Upload /></el-icon>
              文件导入
            </el-dropdown-item>
          </el-dropdown-menu>
        </template>
      </el-dropdown>
    </template>
    <!-- 筛选条件区 -->
    <el-card class="filter-card" shadow="never">
      <el-form :model="filterForm" :inline="true" label-width="80px">
        <el-row :gutter="16">
          <el-col :span="6">
            <el-form-item label="消息ID">
              <el-input
                v-model="filterForm.messageId"
                placeholder="请输入消息ID"
                clearable
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="发送渠道">
              <el-select
                v-model="filterForm.channel"
                placeholder="请选择渠道"
                clearable
              >
                <el-option label="全部" value="" />
                <el-option label="邮件" value="email" />
                <el-option label="短信" value="sms" />
                <el-option label="推送" value="push" />
                <el-option label="Webhook" value="webhook" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="发送状态">
              <el-select
                v-model="filterForm.status"
                placeholder="请选择状态"
                clearable
              >
                <el-option label="全部" value="" />
                <el-option label="成功" value="success" />
                <el-option label="失败" value="failed" />
                <el-option label="处理中" value="processing" />
                <el-option label="待发送" value="pending" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="来源服务">
              <el-input
                v-model="filterForm.source"
                placeholder="请输入来源服务"
                clearable
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="时间范围">
              <el-date-picker
                v-model="filterForm.timeRange"
                type="datetimerange"
                range-separator="至"
                start-placeholder="开始时间"
                end-placeholder="结束时间"
                format="YYYY-MM-DD HH:mm:ss"
                value-format="YYYY-MM-DD HH:mm:ss"
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="接收者">
              <el-input
                v-model="filterForm.recipient"
                placeholder="请输入接收者"
                clearable
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item>
              <el-button type="primary" @click="handleSearch">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
              <el-button @click="handleReset">
                <el-icon><Refresh /></el-icon>
                重置
              </el-button>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
    </el-card>
    
    <!-- 工具栏 -->
    <el-card class="toolbar-card" shadow="never">
      <div class="toolbar">
        <div class="toolbar-left">
          <el-checkbox
            v-model="selectAll"
            :indeterminate="isIndeterminate"
            @change="handleSelectAll"
          >
            全选
          </el-checkbox>
          <span class="selected-info">
            已选择 {{ selectedMessages.length }} 条消息
          </span>
          <el-button
            type="danger"
            :disabled="selectedMessages.length === 0"
            @click="handleBatchDelete"
          >
            <el-icon><Delete /></el-icon>
            批量删除
          </el-button>
          <el-button
            :disabled="selectedMessages.length === 0"
            @click="handleBatchResend"
          >
            <el-icon><Refresh /></el-icon>
            批量重发
          </el-button>
        </div>
        
        <div class="toolbar-right">
          <el-button @click="handleExport">
            <el-icon><Download /></el-icon>
            导出数据
          </el-button>
          <el-button type="primary" @click="handleRefresh">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
    </el-card>
    
    <!-- 消息列表 -->
    <el-card shadow="never">
      <el-table
        v-loading="loading"
        :data="messageList"
        @selection-change="handleSelectionChange"
        @row-click="handleRowClick"
        stripe
        style="width: 100%"
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="id" label="消息ID" width="180">
          <template #default="{ row }">
            <el-button
              type="text"
              class="message-id-link"
              @click.stop="handleViewDetail(row)"
            >
              {{ row.id }}
            </el-button>
          </template>
        </el-table-column>
        
        <el-table-column prop="title" label="消息标题" min-width="200" show-overflow-tooltip />
        
        <el-table-column prop="channel" label="发送渠道" width="120">
          <template #default="{ row }">
            <div class="channel-info">
              <el-icon class="channel-icon">
                <component :is="getChannelIcon(row.channel)" />
              </el-icon>
              <span>{{ getChannelName(row.channel) }}</span>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="recipient" label="接收者" width="150" show-overflow-tooltip />
        
        <el-table-column prop="source" label="来源服务" width="120" />
        
        <el-table-column prop="status" label="发送状态" width="100">
          <template #default="{ row }">
            <StatusIndicator :status="row.status" />
          </template>
        </el-table-column>
        
        <el-table-column prop="createTime" label="创建时间" width="160" />
        
        <el-table-column prop="sendTime" label="发送时间" width="160" />
        
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="text" size="small" @click.stop="handleViewDetail(row)">
              <el-icon><View /></el-icon>
              查看
            </el-button>
            <el-button
              v-if="row.status === 'failed'"
              type="text"
              size="small"
              @click.stop="handleResend(row)"
            >
              <el-icon><Refresh /></el-icon>
              重发
            </el-button>
            <el-button type="text" size="small" @click.stop="handleCopy(row)">
              <el-icon><CopyDocument /></el-icon>
              复制
            </el-button>
            <el-popconfirm
              title="确定要删除这条消息吗？"
              @confirm="handleDelete(row)"
            >
              <template #reference>
                <el-button type="text" size="small" class="danger-text" @click.stop>
                  <el-icon><Delete /></el-icon>
                  删除
                </el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>
      
      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="pagination.currentPage"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Search, Refresh, Delete, Download, View, CopyDocument,
  Message, ChatDotSquare, Bell, Link, Plus, ArrowDown, Collection, Upload
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import { useMessageStore } from '@/stores/message'

const router = useRouter()
const messageStore = useMessageStore()

// 响应式数据
const loading = ref(false)
const selectAll = ref(false)
const selectedMessages = ref([])

// 筛选表单
const filterForm = reactive({
  messageId: '',
  channel: '',
  status: '',
  source: '',
  timeRange: [],
  recipient: ''
})

// 分页数据
const pagination = reactive({
  currentPage: 1,
  pageSize: 20,
  total: 0
})

// 消息列表
const messageList = ref([])

// 计算属性
const isIndeterminate = computed(() => {
  const selectedCount = selectedMessages.value.length
  const totalCount = messageList.value.length
  return selectedCount > 0 && selectedCount < totalCount
})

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

const handleSearch = async () => {
  pagination.currentPage = 1
  await loadMessages()
}

const handleReset = () => {
  Object.keys(filterForm).forEach(key => {
    if (Array.isArray(filterForm[key])) {
      filterForm[key] = []
    } else {
      filterForm[key] = ''
    }
  })
  handleSearch()
}

const handleSelectAll = (checked) => {
  if (checked) {
    selectedMessages.value = messageList.value.map(item => item.id)
  } else {
    selectedMessages.value = []
  }
}

const handleSelectionChange = (selection) => {
  selectedMessages.value = selection.map(item => item.id)
  selectAll.value = selection.length === messageList.value.length
}

const handleRowClick = (row) => {
  handleViewDetail(row)
}

const handleViewDetail = (row) => {
  router.push(`/messages/${row.id}`)
}

const handleResend = async (row) => {
  try {
    await messageStore.resendMessage(row.id)
    ElMessage.success('消息重发成功')
    await loadMessages()
  } catch (error) {
    ElMessage.error('消息重发失败')
  }
}

const handleCopy = (row) => {
  navigator.clipboard.writeText(row.id).then(() => {
    ElMessage.success('消息ID已复制到剪贴板')
  })
}

const handleDelete = async (row) => {
  try {
    await messageStore.deleteMessage(row.id)
    ElMessage.success('消息删除成功')
    await loadMessages()
  } catch (error) {
    ElMessage.error('消息删除失败')
  }
}

const handleBatchDelete = async () => {
  if (selectedMessages.value.length === 0) return
  
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedMessages.value.length} 条消息吗？`,
      '批量删除确认',
      { type: 'warning' }
    )
    
    await messageStore.batchDeleteMessages(selectedMessages.value)
    ElMessage.success('批量删除成功')
    selectedMessages.value = []
    selectAll.value = false
    await loadMessages()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败')
    }
  }
}

const handleBatchResend = async () => {
  if (selectedMessages.value.length === 0) return
  
  try {
    await messageStore.batchResendMessages(selectedMessages.value)
    ElMessage.success('批量重发成功')
    await loadMessages()
  } catch (error) {
    ElMessage.error('批量重发失败')
  }
}

const handleExport = async () => {
  try {
    await messageStore.exportMessages(filterForm)
    ElMessage.success('数据导出成功')
  } catch (error) {
    ElMessage.error('数据导出失败')
  }
}

const handleRefresh = () => {
  loadMessages()
}

const handleSendAction = (command) => {
  switch (command) {
    case 'single':
      router.push('/messages/send')
      break
    case 'batch':
      router.push('/messages/batch-send')
      break
    case 'import':
      router.push('/messages/import')
      break
  }
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.currentPage = 1
  loadMessages()
}

const handleCurrentChange = (page) => {
  pagination.currentPage = page
  loadMessages()
}

const loadMessages = async () => {
  loading.value = true
  try {
    const params = {
      ...filterForm,
      page: pagination.currentPage,
      size: pagination.pageSize
    }
    console.log(params)
    const result = await messageStore.getMessages(params)
    console.log(result)
    messageList.value = result.list
    pagination.total = result.total
  } catch (error) {
    ElMessage.error('加载消息列表失败')
  } finally {
    loading.value = false
  }
}

// 初始化
onMounted(() => {
  loadMessages()
})
</script>

<style lang="scss" scoped>
.filter-card {
  margin-bottom: 16px;

  :deep(.el-card__body) {
    padding: 20px;
  }
}

.toolbar-card {
  margin-bottom: 16px;

  :deep(.el-card__body) {
    padding: 16px 20px;
  }
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 16px;

  .selected-info {
    font-size: 14px;
    color: var(--el-text-color-secondary);
  }
}

.toolbar-right {
  display: flex;
  gap: 12px;
}

.message-id-link {
  font-family: 'Courier New', monospace;
  color: var(--el-color-primary);

  &:hover {
    text-decoration: underline;
  }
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

.danger-text {
  color: var(--el-color-danger);

  &:hover {
    color: var(--el-color-danger);
  }
}

.pagination-container {
  display: flex;
  justify-content: center;
  margin-top: 20px;
}

// 响应式设计
@media (max-width: 768px) {
  .toolbar {
    flex-direction: column;
    gap: 12px;
    align-items: stretch;
  }

  .toolbar-left,
  .toolbar-right {
    justify-content: center;
  }

  :deep(.el-table) {
    .el-table__header,
    .el-table__body {
      min-width: 800px;
    }
  }
}
</style>
