<template>
  <PageContainer title="系统设置" subtitle="系统配置和参数管理">
    <el-tabs v-model="activeTab" type="card">
      <!-- 基本设置 -->
      <el-tab-pane label="基本设置" name="basic">
        <el-card>
          <el-form :model="basicSettings" label-width="120px">
            <el-form-item label="系统名称">
              <el-input v-model="basicSettings.systemName" />
            </el-form-item>
            
            <el-form-item label="系统描述">
              <el-input
                v-model="basicSettings.systemDescription"
                type="textarea"
                :rows="3"
              />
            </el-form-item>
            
            <el-form-item label="管理员邮箱">
              <el-input v-model="basicSettings.adminEmail" />
            </el-form-item>
            
            <el-form-item label="时区设置">
              <el-select v-model="basicSettings.timezone">
                <el-option label="北京时间 (UTC+8)" value="Asia/Shanghai" />
                <el-option label="东京时间 (UTC+9)" value="Asia/Tokyo" />
                <el-option label="纽约时间 (UTC-5)" value="America/New_York" />
              </el-select>
            </el-form-item>
            
            <el-form-item label="语言设置">
              <el-select v-model="basicSettings.language">
                <el-option label="简体中文" value="zh-CN" />
                <el-option label="English" value="en-US" />
              </el-select>
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="saveBasicSettings">保存设置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
      
      <!-- 消息设置 -->
      <el-tab-pane label="消息设置" name="message">
        <el-card>
          <el-form :model="messageSettings" label-width="120px">
            <el-form-item label="默认重试次数">
              <el-input-number
                v-model="messageSettings.defaultRetries"
                :min="0"
                :max="10"
              />
            </el-form-item>
            
            <el-form-item label="消息超时时间">
              <el-input-number
                v-model="messageSettings.messageTimeout"
                :min="1"
                :max="300"
              />
              <span class="form-help">秒</span>
            </el-form-item>
            
            <el-form-item label="批量处理大小">
              <el-input-number
                v-model="messageSettings.batchSize"
                :min="1"
                :max="1000"
              />
            </el-form-item>
            
            <el-form-item label="消息保留天数">
              <el-input-number
                v-model="messageSettings.retentionDays"
                :min="1"
                :max="365"
              />
            </el-form-item>
            
            <el-form-item label="启用消息压缩">
              <el-switch v-model="messageSettings.enableCompression" />
            </el-form-item>
            
            <el-form-item label="启用消息加密">
              <el-switch v-model="messageSettings.enableEncryption" />
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="saveMessageSettings">保存设置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
      
      <!-- 安全设置 -->
      <el-tab-pane label="安全设置" name="security">
        <el-card>
          <el-form :model="securitySettings" label-width="120px">
            <el-form-item label="API访问控制">
              <el-switch v-model="securitySettings.enableApiAuth" />
            </el-form-item>
            
            <el-form-item label="IP白名单">
              <el-input
                v-model="securitySettings.ipWhitelist"
                type="textarea"
                :rows="3"
                placeholder="每行一个IP地址或CIDR"
              />
            </el-form-item>
            
            <el-form-item label="会话超时">
              <el-input-number
                v-model="securitySettings.sessionTimeout"
                :min="5"
                :max="1440"
              />
              <span class="form-help">分钟</span>
            </el-form-item>
            
            <el-form-item label="启用审计日志">
              <el-switch v-model="securitySettings.enableAuditLog" />
            </el-form-item>
            
            <el-form-item label="日志级别">
              <el-select v-model="securitySettings.logLevel">
                <el-option label="DEBUG" value="debug" />
                <el-option label="INFO" value="info" />
                <el-option label="WARN" value="warn" />
                <el-option label="ERROR" value="error" />
              </el-select>
            </el-form-item>
            
            <el-form-item>
              <el-button type="primary" @click="saveSecuritySettings">保存设置</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-tab-pane>
      
      <!-- 系统信息 -->
      <el-tab-pane label="系统信息" name="info">
        <el-card>
          <div class="system-info">
            <div class="info-section">
              <h3>版本信息</h3>
              <div class="info-grid">
                <div class="info-item">
                  <span class="info-label">系统版本:</span>
                  <span class="info-value">v1.0.0</span>
                </div>
                <div class="info-item">
                  <span class="info-label">构建时间:</span>
                  <span class="info-value">2024-12-12 10:30:00</span>
                </div>
                <div class="info-item">
                  <span class="info-label">Git提交:</span>
                  <span class="info-value">abc123def456</span>
                </div>
              </div>
            </div>
            
            <div class="info-section">
              <h3>运行环境</h3>
              <div class="info-grid">
                <div class="info-item">
                  <span class="info-label">操作系统:</span>
                  <span class="info-value">Linux Ubuntu 20.04</span>
                </div>
                <div class="info-item">
                  <span class="info-label">Java版本:</span>
                  <span class="info-value">OpenJDK 11.0.16</span>
                </div>
                <div class="info-item">
                  <span class="info-label">数据库:</span>
                  <span class="info-value">MySQL 8.0.30</span>
                </div>
                <div class="info-item">
                  <span class="info-label">Redis版本:</span>
                  <span class="info-value">Redis 6.2.7</span>
                </div>
              </div>
            </div>
            
            <div class="info-section">
              <h3>系统状态</h3>
              <div class="info-grid">
                <div class="info-item">
                  <span class="info-label">运行时间:</span>
                  <span class="info-value">15天 8小时 32分钟</span>
                </div>
                <div class="info-item">
                  <span class="info-label">JVM内存:</span>
                  <span class="info-value">2.1GB / 4.0GB</span>
                </div>
                <div class="info-item">
                  <span class="info-label">线程数:</span>
                  <span class="info-value">156</span>
                </div>
                <div class="info-item">
                  <span class="info-label">数据库连接:</span>
                  <span class="info-value">12 / 50</span>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </PageContainer>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import PageContainer from '@/components/PageContainer.vue'

// 响应式数据
const activeTab = ref('basic')

// 基本设置
const basicSettings = reactive({
  systemName: '多渠道消息转发系统',
  systemDescription: '高效、可靠的企业级消息转发平台',
  adminEmail: 'admin@example.com',
  timezone: 'Asia/Shanghai',
  language: 'zh-CN'
})

// 消息设置
const messageSettings = reactive({
  defaultRetries: 3,
  messageTimeout: 30,
  batchSize: 100,
  retentionDays: 30,
  enableCompression: true,
  enableEncryption: false
})

// 安全设置
const securitySettings = reactive({
  enableApiAuth: true,
  ipWhitelist: '192.168.1.0/24\n10.0.0.0/8',
  sessionTimeout: 60,
  enableAuditLog: true,
  logLevel: 'info'
})

// 方法
const saveBasicSettings = () => {
  ElMessage.success('基本设置保存成功')
}

const saveMessageSettings = () => {
  ElMessage.success('消息设置保存成功')
}

const saveSecuritySettings = () => {
  ElMessage.success('安全设置保存成功')
}
</script>

<style lang="scss" scoped>
.form-help {
  margin-left: 8px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.system-info {
  .info-section {
    margin-bottom: 32px;
    
    &:last-child {
      margin-bottom: 0;
    }
    
    h3 {
      font-size: 16px;
      font-weight: 600;
      color: var(--el-text-color-primary);
      margin-bottom: 16px;
      padding-bottom: 8px;
      border-bottom: 1px solid var(--el-border-color-lighter);
    }
  }
  
  .info-grid {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
    gap: 16px;
  }
  
  .info-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 12px;
    background: var(--el-fill-color-lighter);
    border-radius: 6px;
    
    .info-label {
      font-weight: 500;
      color: var(--el-text-color-secondary);
    }
    
    .info-value {
      font-family: 'Courier New', monospace;
      color: var(--el-text-color-primary);
    }
  }
}

// 响应式设计
@media (max-width: 768px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
}
</style>
