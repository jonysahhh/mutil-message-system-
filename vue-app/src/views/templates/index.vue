<template>
  <PageContainer title="模板管理" subtitle="管理和编辑各种消息模板">
    <template #extra>
      <el-button type="primary" @click="handleAddTemplate">
        <el-icon><Plus /></el-icon>
        新增模板
      </el-button>
    </template>
    
    <div class="templates-layout">
      <!-- 左侧分类列表 -->
      <div class="categories-panel">
        <el-card shadow="never">
          <template #header>
            <span>模板分类</span>
          </template>
          
          <div class="category-list">
            <div
              v-for="category in categories"
              :key="category.id"
              class="category-item"
              :class="{ 'active': selectedCategory === category.id }"
              @click="selectCategory(category.id)"
            >
              <el-icon class="category-icon">
                <component :is="category.icon" />
              </el-icon>
              <span class="category-name">{{ category.name }}</span>
              <span class="category-count">{{ category.count }}</span>
            </div>
          </div>
        </el-card>
      </div>
      
      <!-- 右侧模板列表 -->
      <div class="templates-panel">
        <el-card shadow="never">
          <template #header>
            <div class="panel-header">
              <span>模板列表</span>
              <div class="header-actions">
                <el-input
                  v-model="searchKeyword"
                  placeholder="搜索模板"
                  size="small"
                  style="width: 200px"
                >
                  <template #prefix>
                    <el-icon><Search /></el-icon>
                  </template>
                </el-input>
              </div>
            </div>
          </template>
          
          <div class="templates-grid">
            <div
              v-for="template in filteredTemplates"
              :key="template.id"
              class="template-card"
            >
              <el-card shadow="hover">
                <div class="template-header">
                  <div class="template-info">
                    <h3 class="template-name">{{ template.name }}</h3>
                    <p class="template-desc">{{ template.description }}</p>
                  </div>
                  <div class="template-type">
                    <el-tag :type="getTypeColor(template.type)">
                      {{ getTypeName(template.type) }}
                    </el-tag>
                  </div>
                </div>
                
                <div class="template-preview">
                  <div class="preview-label">预览:</div>
                  <div class="preview-content">
                    {{ template.content.substring(0, 100) }}...
                  </div>
                </div>
                
                <div class="template-meta">
                  <div class="meta-item">
                    <span class="meta-label">使用次数:</span>
                    <span class="meta-value">{{ template.usageCount || 0 }}</span>
                  </div>
                  <div class="meta-item">
                    <span class="meta-label">更新时间:</span>
                    <span class="meta-value">{{ template.updateTime }}</span>
                  </div>
                </div>
                
                <div class="template-actions">
                  <el-button size="small" @click="handlePreview(template)">
                    <el-icon><View /></el-icon>
                    预览
                  </el-button>
                  <el-button size="small" @click="handleEdit(template)">
                    <el-icon><Edit /></el-icon>
                    编辑
                  </el-button>
                  <el-button size="small" @click="handleTest(template)">
                    <el-icon><Promotion /></el-icon>
                    测试
                  </el-button>
                  <el-dropdown trigger="click" @command="handleTemplateAction">
                    <el-button size="small">
                      <el-icon><MoreFilled /></el-icon>
                    </el-button>
                    <template #dropdown>
                      <el-dropdown-menu>
                        <el-dropdown-item :command="{ action: 'copy', template }">
                          复制
                        </el-dropdown-item>
                        <el-dropdown-item :command="{ action: 'export', template }">
                          导出
                        </el-dropdown-item>
                        <el-dropdown-item :command="{ action: 'delete', template }" divided>
                          删除
                        </el-dropdown-item>
                      </el-dropdown-menu>
                    </template>
                  </el-dropdown>
                </div>
              </el-card>
            </div>
          </div>
        </el-card>
      </div>
    </div>
    
    <!-- 模板编辑对话框 -->
    <el-dialog
      v-model="editDialogVisible"
      :title="isEditing ? '编辑模板' : '新增模板'"
      width="800px"
      :close-on-click-modal="false"
    >
      <el-form
        ref="templateFormRef"
        :model="templateForm"
        :rules="templateFormRules"
        label-width="100px"
      >
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="模板名称" prop="name">
              <el-input v-model="templateForm.name" placeholder="请输入模板名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="模板类型" prop="type">
              <el-select v-model="templateForm.type" placeholder="请选择类型">
                <el-option label="邮件" value="email" />
                <el-option label="短信" value="sms" />
                <el-option label="推送" value="push" />
                <el-option label="Webhook" value="webhook" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="模板分类" prop="category">
          <el-select v-model="templateForm.category" placeholder="请选择分类">
            <el-option
              v-for="category in categories"
              :key="category.id"
              :label="category.name"
              :value="category.id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item label="描述信息">
          <el-input
            v-model="templateForm.description"
            type="textarea"
            :rows="2"
            placeholder="请输入模板描述"
          />
        </el-form-item>
        
        <el-form-item label="模板内容" prop="content">
          <el-input
            v-model="templateForm.content"
            type="textarea"
            :rows="8"
            placeholder="请输入模板内容，支持变量：{{变量名}}"
          />
        </el-form-item>

          <el-form-item v-if="templateForm.variables.length > 0" label="变量说明">
            <div class="variables-description">
              <el-table :data="templateForm.variables" size="small" border>
                <el-table-column prop="key" label="变量名" width="120">
                  <template #default="{ row }">
                    <code>{{ formatVariableName(row.key) }}</code>
                  </template>
                </el-table-column>
                <el-table-column label="说明" width="200">
                  <template #default="{ row, $index }"> 
                    <el-input
                      v-model="row.value"
                      placeholder="请输入变量说明"
                      size="small"
                      @input="updateVariableDescription($index, row.value)"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="示例值" width="180">
                  <template #default="{ row, $index }">
                    <el-input
                      v-model="row.example"
                      placeholder="请输入示例值"
                      size="small"
                      @input="updateVariableExample($index, row.example)"
                    />
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="80">
                  <template #default="{ $index }">
                    <el-button
                      type="text"
                      size="small"
                      @click="removeVariable($index)"
                      class="danger-text"
                    >
                      删除
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
            <div class="form-tip">
              变量会根据模板内容自动检测，您可以修改说明和示例值
            </div>
          </el-form-item>

        <el-form-item label="常用变量">
          <div class="variables-help">
            <el-tag
              v-for="variable in commonVariables"
              :key="variable"
              size="small"
              style="margin-right: 8px; margin-bottom: 4px"
              @click="insertVariable(variable)"
            >
              {{ variable }}
            </el-tag>
          </div>
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="editDialogVisible = false">取消</el-button>
        <el-button @click="handlePreviewTemplate">预览</el-button>
        <el-button type="primary" @click="handleSaveTemplate">保存</el-button>
      </template>
    </el-dialog>
    
    <!-- 预览对话框 -->
    <el-dialog
      v-model="previewDialogVisible"
      title="模板预览"
      width="600px"
    >
      <div class="preview-container">
        <div class="preview-header">
          <h4>{{ previewTemplate && previewTemplate.name }}</h4>
          <el-tag :type="getTypeColor(previewTemplate && previewTemplate.type)">
            {{ getTypeName(previewTemplate && previewTemplate.type) }}
          </el-tag>
        </div>

        <div class="preview-content">
          <pre>{{ previewTemplate && previewTemplate.content }}</pre>
        </div>

        <div class="preview-variables">
          <h5>可用变量:</h5>
          <div class="variables-list">
            <el-tag
              v-for="variable in extractVariables(previewTemplate && previewTemplate.content)"
              :key="variable.name"
              size="small"
              style="margin-right: 8px; margin-bottom: 4px"
              :title="variable.description"
            >
              {{ variable.name }}
            </el-tag>
          </div>
        </div>

        <div v-if="templateForm.variables.length > 0" class="variables-description">
          <h5>变量说明:</h5>
          <el-table :data="templateForm.variables" size="small" border>
            <el-table-column prop="key" label="变量名" width="120">
              <template #default="{ row }">
               <code>{{ formatVariableName(row.key) }}</code>
              </template>
            </el-table-column>
            <el-table-column prop="value" label="说明" />
            <el-table-column prop="example" label="示例值" width="150" />
          </el-table>
        </div>
      </div>
    </el-dialog>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Plus, Search, View, Edit, Promotion, MoreFilled,
  Message, ChatDotSquare, Bell, Link, User, ShoppingCart
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import { useTemplateStore } from '@/stores/template'

const templateStore = useTemplateStore()

// 响应式数据
const searchKeyword = ref('')
const selectedCategory = ref('all')
const editDialogVisible = ref(false)
const previewDialogVisible = ref(false)
const isEditing = ref(false)
const templateFormRef = ref()
const previewTemplate = ref(null)

// 分类数据
const categories = ref([
  { id: 'all', name: '全部模板', icon: 'Document', count: 0 },
  { id: 'user', name: '用户相关', icon: 'User', count: 0 },
  { id: 'order', name: '订单相关', icon: 'ShoppingCart', count: 0 },
  { id: 'system', name: '系统通知', icon: 'Bell', count: 0 },
  { id: 'marketing', name: '营销推广', icon: 'TrendCharts', count: 0 }
])

// 模板数据
const templates = ref([])

// 表单数据
const templateForm = reactive({
  id: 0,
  name: '',
  type: '',
  subject: '',
  content: '',
  variables: [], // 改为数组格式，包含 {key, value, example}
  settings: '',
  version: 1,
  status: '',
  category: '',
  description: '',
  create_by: '',
  create_at: new Date().toLocaleString(),
})

// 常用变量
const commonVariables = [
  '{{username}}', '{{email}}', '{{phone}}', '{{orderNo}}',
  '{{amount}}', '{{appName}}', '{{date}}', '{{time}}'
]

// 表单验证规则
const templateFormRules = {
  name: [{ required: true, message: '请输入模板名称', trigger: 'blur' }],
  type: [{ required: true, message: '请选择模板类型', trigger: 'change' }],
  category: [{ required: true, message: '请选择模板分类', trigger: 'change' }],
  content: [{ required: true, message: '请输入模板内容', trigger: 'blur' }],
  variables: [{ required: true, message: '请输入变量说明', trigger: 'blur' }]
}

// 计算属性
const filteredTemplates = computed(() => {
  let result = templates.value
   
  if (selectedCategory.value !== 'all') {
    result = result.filter(t => t.category === selectedCategory.value)
  }
  
  if (searchKeyword.value) {
    result = result.filter(t => 
      t.name.toLowerCase().includes(searchKeyword.value.toLowerCase()) ||
      t.description.toLowerCase().includes(searchKeyword.value.toLowerCase())
    )
  }
  
  return result
})

// 方法
const getTypeColor = (type) => {
  const colorMap = {
    email: 'primary',
    sms: 'success',
    push: 'warning',
    webhook: 'info'
  }
  return colorMap[type] || 'info'
}

const getTypeName = (type) => {
  const nameMap = {
    email: '邮件',
    sms: '短信',
    push: '推送',
    webhook: 'Webhook'
  }
  return nameMap[type] || type
}

const selectCategory = (categoryId) => {
  selectedCategory.value = categoryId
}

// 更新分类数量统计
const updateCategoriesCount = () => {
  // 重置所有计数
  categories.value.forEach(category => {
    category.count = 0
  })

  // 统计每个分类的模板数量
  templates.value.forEach(template => {
    // 统计全部模板
    const allCategory = categories.value.find(c => c.id === 'all')
    if (allCategory) {
      allCategory.count++
    }

    // 统计具体分类
    const category = categories.value.find(c => c.id === template.category)
    if (category) {
      category.count++
    }
  })
}

const handleAddTemplate = () => {
  isEditing.value = false
  Object.keys(templateForm).forEach(key => {
    if (key === 'variables') {
      templateForm[key] = [] // 重置为空数组
    } else if (key === 'version') {
      templateForm[key] = 1 // 重置版本号
    } else if (key === 'create_at') {
      templateForm[key] = new Date().toLocaleString() // 重置创建时间
    } else {
      templateForm[key] = ''
    }
  })
  editDialogVisible.value = true
}

const handleEdit = (template) => {
  isEditing.value = true
  Object.assign(templateForm, template)

  // 确保变量列表与content同步
  updateVariablesList()

  editDialogVisible.value = true
}

const handlePreview = (template) => {
  previewTemplate.value = template
  previewDialogVisible.value = true
}

const handleTest = (template) => {
  ElMessage.info('测试功能开发中...')
}

const handleTemplateAction = async ({ action, template }) => {
  switch (action) {
    case 'copy':
      try {
        // 构建复制的模板数据
        const copyData = {
          name: `${template.name} - 副本`,
          type: template.type,
          category_id: template.category,
          description: template.description,
          content: template.content,
          variables: template.variables
        }

        // 调用API创建副本
        const result = await templateStore.createTemplate(copyData)

        // 添加到本地数据
        const copiedTemplate = {
          ...template,
          ...result,
          id: result.id || Date.now(),
          name: copyData.name,
          usageCount: 0,
          updateTime: new Date().toLocaleString()
        }
        templates.value.unshift(copiedTemplate)

        // 更新分类统计
        updateCategoriesCount()

        ElMessage.success('模板已复制')
      } catch (error) {
        console.error('复制模板失败:', error)
        ElMessage.error('复制失败')
      }
      break

    case 'export':
      try {
        await templateStore.exportTemplate(template.id)
        ElMessage.success('模板导出成功')
      } catch (error) {
        console.error('导出模板失败:', error)
        ElMessage.error('导出失败')
      }
      break

    case 'delete':
      try {
        await ElMessageBox.confirm('确定要删除这个模板吗？', '删除确认', {
          type: 'warning'
        })

        // 调用API删除模板
        await templateStore.deleteTemplate(template.id)

        // 从本地数据中移除
        templates.value = templates.value.filter(t => t.id !== template.id)

        // 更新分类统计
        updateCategoriesCount()

        ElMessage.success('模板已删除')
      } catch (error) {
        if (error !== 'cancel') {
          console.error('删除模板失败:', error)
          ElMessage.error('删除失败')
        }
      }
      break
  }
}

const handlePreviewTemplate = () => {
  const template = { ...templateForm }
  Object.assign(previewTemplate.value,  template)
  previewDialogVisible.value = true
}

const handleSaveTemplate = async () => {
  try {
    await templateFormRef.value.validate()

    // 构建保存数据
    const templateData = {
      name: templateForm.name,
      type: templateForm.type,
      category: templateForm.category,
      description: templateForm.description,
      content: templateForm.content,
      variables: templateForm.variables // 将数组转换为JSON字符串保存
    }

    if (isEditing.value) {
      // 更新模板
      const result = await templateStore.updateTemplate(templateForm.id, templateData)

      // 更新本地数据
      const index = templates.value.findIndex(t => t.id === templateForm.id)
      if (index !== -1) {
        templates.value[index] = {
          ...templateForm,
          ...result,
          updateTime: new Date().toLocaleString()
        }
      }
      ElMessage.success('模板更新成功')
    } else {
      // 创建新模板
      const result = await templateStore.createTemplate(templateData)

      // 添加到本地数据
      const newTemplate = {
        ...templateForm,
        ...result,
        id: result.id || Date.now(),
        usageCount: 0,
        updateTime: new Date().toLocaleString()
      }
      templates.value.unshift(newTemplate)
      ElMessage.success('模板创建成功')
    }

    // 重新加载数据以确保同步
    await loadTemplates()
    // 更新分类统计
    updateCategoriesCount()

    editDialogVisible.value = false
  } catch (error) {
    console.error('保存模板失败:', error)
    if (error !== false) {
      ElMessage.error(error.message || '保存失败')
    }
  }
}

const insertVariable = (content) => {
  templateForm.content += content
}

// 从模板内容中提取变量
const extractVariablesFromContent = (content) => {
  if (!content) return []
  const matches = content.match(/\{\{[^}]+\}\}/g)
  return matches ? [...new Set(matches)].map(match =>
    match.replace(/[{}]/g, '')
  ) : []
}

// 自动更新变量列表
const updateVariablesList = () => {
  const extractedVars = extractVariablesFromContent(templateForm.content)
  const currentVars = templateForm.variables.map(v => v.key)

  // 添加新变量
  extractedVars.forEach(varName => {
    if (!currentVars.includes(varName)) {
      templateForm.variables.push({
        key: varName,
        value: '',
        example: getExampleValue(varName, '')
      })
    }
  })

  // 移除不存在的变量
  templateForm.variables = templateForm.variables.filter(variable =>
    extractedVars.includes(variable.key)
  )
}

// 更新变量说明
const updateVariableDescription = (index, value) => {
  if (templateForm.variables[index]) {
    templateForm.variables[index].value = value
  }
}

// 更新变量示例值
const updateVariableExample = (index, value) => {
  if (templateForm.variables[index]) {
    templateForm.variables[index].example = value
  }
}

// 删除变量（从content中移除对应的变量引用）
const removeVariable = (index) => {
  const variable = templateForm.variables[index]
  if (variable) {
    // 从content中移除该变量的所有引用
    const varPattern = new RegExp(`\\{\\{${variable.key}\\}\\}`, 'g')
    templateForm.content = templateForm.content.replace(varPattern, '')
    // 更新变量列表
    updateVariablesList()
  }
}



const extractVariables = (content) => {
  if (!content) return []
  const matches = content.match(/\{\{[^}]+\}\}/g)
  return matches ? [...new Set(matches)].map(match => ({
    name: match,
    description: `变量 ${match}`
  })) : []
}

// 格式化变量名显示
const formatVariableName = (key) => {
  return `{{${key}}}`
}

// 根据变量名和说明生成示例值
const getExampleValue = (key, description) => {
  const lowerKey = key.toLowerCase()
  const lowerDesc = (description || '').toLowerCase()

  // 根据变量名或说明推断示例值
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
  } else if (lowerKey.includes('data') || lowerDesc.includes('数据')) {
    return '示例数据'
  } else if (lowerKey.includes('event') || lowerDesc.includes('事件')) {
    return '用户注册'
  } else if (lowerKey.includes('timestamp') || lowerDesc.includes('时间戳')) {
    return '1702368600'
  } else {
    return '示例值'
  }
}
const loadTemplates = async () => {
  try {
    const data = await templateStore.getTemplates()
    templates.value = data.list || data

    // 如果没有数据，添加一些示例模板用于测试
    if (!templates.value || templates.value.length === 0) {
      templates.value = [
        {
          id: 1,
          name: '用户注册欢迎邮件',
          type: 'email',
          category: 'user',
          description: '新用户注册后的欢迎邮件模板',
          content: '尊敬的{{name}}，欢迎注册{{appName}}！您的注册时间：{{timestamp}}',
          variables: '{"name": "用户姓名", "appName": "应用名称", "timestamp": "注册时间"}',
          usageCount: 15,
          updateTime: '2024-12-12 10:30:00'
        },
        {
          id: 2,
          name: '订单确认短信',
          type: 'sms',
          category: 'order',
          description: '订单确认短信模板',
          content: '您的订单{{orderNo}}已确认，金额{{amount}}，预计{{deliveryTime}}送达。',
          variables: '{"orderNo": "订单号", "amount": "订单金额", "deliveryTime": "配送时间"}',
          usageCount: 32,
          updateTime: '2024-12-11 15:20:00'
        },
        {
          id: 3,
          name: '系统通知推送',
          type: 'push',
          category: 'system',
          description: '系统通知推送模板',
          content: '{{event}}通知：{{data}}，处理时间：{{timestamp}}',
          variables: '{"event": "事件类型", "data": "通知数据", "timestamp": "时间戳"}',
          usageCount: 8,
          updateTime: '2024-12-10 09:15:00'
        }
      ]
    }

    // 更新分类统计
    updateCategoriesCount()
  } catch (error) {
    console.error('加载模板失败:', error)
    ElMessage.error('加载模板失败')
  }
}

// 监听模板内容变化，自动更新变量列表
watch(() => templateForm.content, () => {
  updateVariablesList()
}, { immediate: false })

// 初始化
onMounted(() => {
  // 加载模板数据
  loadTemplates()
})
</script>

<style lang="scss" scoped>
.templates-layout {
  display: grid;
  grid-template-columns: 250px 1fr;
  gap: 20px;
  height: calc(100vh - 140px);
}

.categories-panel {
  .category-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  
  .category-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px;
    border-radius: 6px;
    cursor: pointer;
    transition: all 0.3s ease;
    
    &:hover {
      background: var(--el-fill-color-light);
    }
    
    &.active {
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
    }
    
    .category-icon {
      font-size: 16px;
    }
    
    .category-name {
      flex: 1;
      font-size: 14px;
    }
    
    .category-count {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }
}

.templates-panel {
  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
  }
}

.templates-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 16px;
  max-height: calc(100vh - 220px);
  overflow-y: auto;
}

.template-card {
  :deep(.el-card__body) {
    padding: 16px;
  }
}

.template-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
  
  .template-info {
    flex: 1;
    
    .template-name {
      font-size: 16px;
      font-weight: 600;
      margin: 0 0 4px 0;
    }
    
    .template-desc {
      font-size: 12px;
      color: var(--el-text-color-secondary);
      margin: 0;
    }
  }
}

.template-preview {
  margin-bottom: 12px;
  
  .preview-label {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-bottom: 4px;
  }
  
  .preview-content {
    font-size: 13px;
    line-height: 1.4;
    color: var(--el-text-color-primary);
    background: var(--el-fill-color-lighter);
    padding: 8px;
    border-radius: 4px;
  }
}

.template-meta {
  display: flex;
  justify-content: space-between;
  margin-bottom: 12px;
  
  .meta-item {
    font-size: 12px;
    
    .meta-label {
      color: var(--el-text-color-secondary);
    }
    
    .meta-value {
      color: var(--el-text-color-primary);
      font-weight: 500;
    }
  }
}

.template-actions {
  display: flex;
  gap: 8px;
  justify-content: flex-end;
}

.variables-help {
  .el-tag {
    cursor: pointer;

    &:hover {
      opacity: 0.8;
    }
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

.preview-container {
  .preview-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 16px;
    
    h4 {
      margin: 0;
    }
  }
  
  .preview-content {
    background: var(--el-fill-color-lighter);
    padding: 16px;
    border-radius: 6px;
    margin-bottom: 16px;
    
    pre {
      margin: 0;
      white-space: pre-wrap;
      word-break: break-word;
      font-family: inherit;
    }
  }
  
  .preview-variables {
    margin-bottom: 16px;

    h5 {
      margin: 0 0 8px 0;
      font-size: 14px;
    }
  }

  .variables-description {

    h5 {
      margin: 0 0 8px 0;
      font-size: 14px;
    }

    :deep(.el-table) {
      font-size: 12px;

      .el-table__cell {
        padding: 8px 12px;
      }

      code {
        background: var(--el-fill-color-light);
        padding: 2px 6px;
        border-radius: 3px;
        font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
        font-size: 11px;
        color: var(--el-color-primary);
      }
    }
  }
}

// 响应式设计
@media (max-width: 1200px) {
  .templates-layout {
    grid-template-columns: 1fr;
    height: auto;
  }
  
  .categories-panel {
    order: 2;
  }
  
  .templates-panel {
    order: 1;
  }
}

@media (max-width: 768px) {
  .templates-grid {
    grid-template-columns: 1fr;
  }
  
  .template-actions {
    flex-wrap: wrap;
  }
}
</style>
