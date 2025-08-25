<template>
  <PageContainer title="消息导入" subtitle="从文件导入消息数据">
    <div class="import-container">
      <!-- 导入步骤 -->
      

      <!-- 步骤1：上传文件 -->
      <div class="step-content">
        <el-card shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Upload /></el-icon>
              <span>上传文件</span>
            </div>
          </template>

          <div class="upload-area">
            <el-upload
              ref="uploadRef"
              :auto-upload="false"
              :on-change="handleFileChange"
              :before-remove="handleFileRemove"
              accept=".csv,.xlsx,.xls,.json"
              drag
              :limit="1"
            >
              <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
              <div class="el-upload__text">
                将文件拖到此处，或<em>点击上传</em>
              </div>
              <template #tip>
                <div class="el-upload__tip">
                  支持CSV、Excel、JSON格式，文件大小不超过50MB
                </div>
              </template>
            </el-upload>
          </div>

          <!-- 模板下载 -->
          <div class="template-section">
            <h4>模板下载</h4>
            <p>如果您是第一次使用，建议下载模板文件作为参考</p>
            <div class="template-buttons">
              <el-button @click="downloadTemplate('csv')">
                <el-icon><Download /></el-icon>
                CSV模板
              </el-button>
              <el-button @click="downloadTemplate('excel')">
                <el-icon><Download /></el-icon>
                Excel模板
              </el-button>
            </div>
          </div>
        </el-card>

        <div class="step-actions">
          <el-button
            type="primary"
            :disabled="!uploadedFile"
            @click="startImport"
          >
            开始导入
          </el-button>
        </div>
      </div>

      <!-- 步骤2：字段映射 -->
      <div v-if="currentStep === 1" class="step-content">
        <el-card shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><Connection /></el-icon>
              <span>字段映射</span>
            </div>
          </template>
          
          <div class="mapping-section">
            <div class="mapping-tip">
              请将文件中的字段映射到系统字段，红色标记为必填字段
            </div>
            
            <el-table :data="fieldMappings" class="mapping-table">
              <el-table-column label="系统字段" width="150">
                <template #default="{ row }">
                  <span :class="{ required: row.required }">
                    {{ row.label }}
                  </span>
                </template>
              </el-table-column>
              
              <el-table-column label="文件字段" width="200">
                <template #default="{ row }">
                  <el-select
                    v-model="row.fileField"
                    placeholder="请选择字段"
                    clearable
                  >
                    <el-option
                      v-for="field in fileFields"
                      :key="field"
                      :label="field"
                      :value="field"
                    />
                  </el-select>
                </template>
              </el-table-column>
              
              <el-table-column label="示例数据">
                <template #default="{ row }">
                  <span class="example-data">
                    {{ getExampleData(row.fileField) }}
                  </span>
                </template>
              </el-table-column>
              
              <el-table-column label="说明">
                <template #default="{ row }">
                  <span class="field-desc">{{ row.description }}</span>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-card>

        <div class="step-actions">
          <el-button @click="prevStep">上一步</el-button>
          <el-button
            type="primary"
            :disabled="!isValidMapping"
            @click="nextStep"
          >
            下一步
          </el-button>
        </div>
      </div>

      <!-- 步骤4：导入完成 -->
      <div v-if="currentStep === 3" class="step-content">
        <el-card shadow="never">
          <template #header>
            <div class="section-header">
              <el-icon><CircleCheck /></el-icon>
              <span>导入完成</span>
            </div>
          </template>
          
          <div class="result-section">
            <el-result
              :icon="importResult.success ? 'success' : 'error'"
              :title="importResult.success ? '导入成功' : '导入失败'"
              :sub-title="importResult.message"
            >
              <template #extra>
                <div class="result-stats">
                  <el-statistic title="成功导入" :value="importResult.successCount" />
                  <el-statistic title="失败记录" :value="importResult.failedCount" />
                </div>
                
                <div class="result-actions">
                  <el-button @click="resetImport">重新导入</el-button>
                  <el-button type="primary" @click="goToMessages">查看消息</el-button>
                </div>
              </template>
            </el-result>
          </div>
        </el-card>
      </div>
    </div>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Upload, UploadFilled, Download, Connection, View, CircleCheck
} from '@element-plus/icons-vue'
import PageContainer from '@/components/PageContainer.vue'
import { useMessageStore } from '@/stores/message'

const router = useRouter()
const messageStore = useMessageStore()

// 响应式数据
const importing = ref(false);
const uploadedFile = ref(null);

const handleFileChange = (file) => {
  uploadedFile.value = file.raw;
};

const handleFileRemove = () => {
  uploadedFile.value = null;
};

const startImport = async () => {
  try {
    importing.value = true
    // 获取文件格式
    let format = uploadedFile.value.name.split('.')[1]
    if (format === 'xlsx') {
      format = 'excel'
    }

    await messageStore.importMessages({ file: uploadedFile.value, format: format })

  } catch (error) {
    console.error('导入失败:', error)
  } finally {
    importing.value = false
  }
}

const downloadTemplate = async (type) => {
  try {
    const response = await messageStore.downloadImportTemplate(type);

    // The response is now the full axios response object
    const blob = new Blob([response.data], { type: response.headers['content-type'] });
    const link = document.createElement('a');
    link.href = window.URL.createObjectURL(blob);

    const contentDisposition = response.headers['content-disposition'];
    let filename = type === 'csv' ? 'template.csv' : 'template.xlsx'; // Default filename
    if (contentDisposition) {
      const filenameMatch = contentDisposition.match(/filename="?(.+)"?/i);
      if (filenameMatch && filenameMatch.length > 1) {
        // Decode URI component to handle encoded filenames
        filename = decodeURIComponent(filenameMatch[1]);
      }
    }

    link.setAttribute('download', filename);
    document.body.appendChild(link);
    link.click();

    // Clean up
    document.body.removeChild(link);
    window.URL.revokeObjectURL(link.href);

  } catch (error) {
    ElMessage.error('模板下载失败，请稍后重试');
    console.error('Download error:', error);
  }
};

const resetImport = () => {
  uploadedFile.value = null
}

const goToMessages = () => {
  router.push('/messages')
}
</script>

<style lang="scss" scoped>
.import-container {
  max-width: 1200px;
  margin: 0 auto;
}

.steps {
  margin-bottom: 32px;
}

.step-content {
  margin-bottom: 24px;
}

.section-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.upload-area {
  margin-bottom: 24px;
}

.file-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  background: var(--el-fill-color-lighter);
  border-radius: 8px;
  margin-bottom: 24px;

  .file-details {
    .file-name {
      font-weight: 500;
      margin-bottom: 4px;
    }

    .file-size {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }
}

.template-section {
  h4 {
    margin-bottom: 8px;
    color: var(--el-text-color-primary);
  }

  p {
    margin-bottom: 16px;
    color: var(--el-text-color-secondary);
  }

  .template-buttons {
    display: flex;
    gap: 12px;
  }
}

.mapping-section {
  .mapping-tip {
    margin-bottom: 16px;
    padding: 12px;
    background: var(--el-color-info-light-9);
    border-radius: 6px;
    color: var(--el-color-info);
  }

  .mapping-table {
    .required {
      color: var(--el-color-danger);
      font-weight: 500;
    }

    .example-data {
      font-family: monospace;
      background: var(--el-fill-color-lighter);
      padding: 2px 6px;
      border-radius: 4px;
    }

    .field-desc {
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }
}

.preview-section {
  .preview-stats {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 24px;
    margin-bottom: 24px;
  }

  .data-preview {
    margin-bottom: 24px;

    h4 {
      margin-bottom: 16px;
      color: var(--el-text-color-primary);
    }
  }

  .error-section {
    h4 {
      margin-bottom: 16px;
      color: var(--el-color-danger);
    }
  }
}

.result-section {
  .result-stats {
    display: flex;
    gap: 48px;
    justify-content: center;
    margin-bottom: 24px;
  }

  .result-actions {
    display: flex;
    gap: 16px;
    justify-content: center;
  }
}

.step-actions {
  display: flex;
  justify-content: center;
  gap: 16px;
  padding: 24px 0;
}
</style>
