<template>
  <div class="login-container">
    <div class="login-box">
      <div class="login-header">
        <div class="logo">
          <el-icon size="48" color="#1890ff">
            <Message />
          </el-icon>
        </div>
        <h1 class="title">多渠道消息转发系统</h1>
        <p class="subtitle">Multi-Channel Message Forwarding System</p>
      </div>
      
      <el-form
        ref="loginFormRef"
        :model="loginForm"
        :rules="loginRules"
        class="login-form"
        size="large"
      >
        <el-form-item prop="username">
          <el-input
            v-model="loginForm.username"
            placeholder="请输入用户名"
            prefix-icon="User"
            clearable
          />
        </el-form-item>
        
        <el-form-item prop="password">
          <el-input
            v-model="loginForm.password"
            type="password"
            placeholder="请输入密码"
            prefix-icon="Lock"
            show-password
            clearable
            @keyup.enter="handleLogin"
          />
        </el-form-item>
        
        <el-form-item>
          <div class="login-options">
            <el-checkbox v-model="loginForm.rememberMe">
              记住我
            </el-checkbox>
            <el-link type="primary" :underline="false">
              忘记密码？
            </el-link>
          </div>
        </el-form-item>
        
        <el-form-item>
          <el-button
            type="primary"
            class="login-button"
            :loading="loading"
            @click="handleLogin"
          >
            {{ loading ? '登录中...' : '登录' }}
          </el-button>
        </el-form-item>
      </el-form>
      
      <div class="login-footer">
        <div class="demo-accounts">
          <p class="demo-title">演示账号：</p>
          <div class="demo-list">
            <el-tag
              v-for="account in demoAccounts"
              :key="account.username"
              class="demo-account"
              @click="fillDemoAccount(account)"
            >
              {{ account.username }} / {{ account.password }}
            </el-tag>
          </div>
        </div>
      </div>
    </div>
    
    <div class="login-bg">
      <div class="bg-decoration"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Message, User, Lock } from '@element-plus/icons-vue'
import { useSystemStore } from '@/stores/system'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const systemStore = useSystemStore()
const authStore = useAuthStore()
// 响应式数据
const loading = ref(false)
const loginFormRef = ref()

// 登录表单
const loginForm = reactive({
  username: '',
  password: '',
  rememberMe: false
})

// 表单验证规则
const loginRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 2, max: 20, message: '用户名长度在 2 到 20 个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '密码长度在 6 到 20 个字符', trigger: 'blur' }
  ]
}

// 演示账号
const demoAccounts = [
  { username: 'admin', password: 'admin123', role: '系统管理员' },
  { username: 'operator', password: '123456', role: '运维人员' },
  { username: 'user', password: '123456', role: '普通用户' }
]

// 方法
const handleLogin = async () => {
  try {
    loading.value = true
    
    // 先验证表单
    await loginFormRef.value.validate()
    
    // 调用后端登录接口
    const data = await authStore.login(loginForm)
    
    // 登录成功处理
    if (loginForm.rememberMe) {
      localStorage.setItem('rememberMe', 'true')
      localStorage.setItem('username', loginForm.username)
    } else {
      localStorage.removeItem('rememberMe')
      localStorage.removeItem('username')
    }
    
    // 更新用户信息（如果需要的话）
    systemStore.updateUserInfo(data.user)
    
    ElMessage.success('登录成功')
    router.push('/')
    
  } catch (error) {
    if (error !== false) { // 不是表单验证错误
      ElMessage.error('登录失败，请重试')
    }
    console.log(error)
  } finally {
    loading.value = false
  }
}

const fillDemoAccount = (account) => {
  loginForm.username = account.username
  loginForm.password = account.password
  ElMessage.info(`已填入${account.role}账号信息`)
}

// 初始化
const initLogin = () => {
  // 如果已经登录，直接跳转
  const token = localStorage.getItem('token')
  if (token) {
    router.push('/')
    return
  }
  
  // 恢复记住的用户名
  const rememberMe = localStorage.getItem('rememberMe')
  if (rememberMe === 'true') {
    const username = localStorage.getItem('username')
    if (username) {
      loginForm.username = username
      loginForm.rememberMe = true
    }
  }
}

// 页面加载时初始化
initLogin()
</script>

<style lang="scss" scoped>
.login-container {
  position: relative;
  width: 100vw;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  overflow: hidden;
}

.login-box {
  position: relative;
  z-index: 2;
  width: 400px;
  padding: 40px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  border-radius: 16px;
  box-shadow: 0 20px 40px rgba(0, 0, 0, 0.1);
}

.login-header {
  text-align: center;
  margin-bottom: 32px;
  
  .logo {
    margin-bottom: 16px;
  }
  
  .title {
    font-size: 24px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin: 0 0 8px 0;
  }
  
  .subtitle {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    margin: 0;
  }
}

.login-form {
  .login-options {
    display: flex;
    justify-content: space-between;
    align-items: center;
    width: 100%;
  }
  
  .login-button {
    width: 100%;
    height: 44px;
    font-size: 16px;
    font-weight: 500;
  }
}

.login-footer {
  margin-top: 24px;
  
  .demo-accounts {
    text-align: center;
    
    .demo-title {
      font-size: 14px;
      color: var(--el-text-color-secondary);
      margin-bottom: 12px;
    }
    
    .demo-list {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }
    
    .demo-account {
      cursor: pointer;
      transition: all 0.3s ease;
      
      &:hover {
        transform: translateY(-1px);
        box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
      }
    }
  }
}

.login-bg {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  
  .bg-decoration {
    position: absolute;
    width: 200%;
    height: 200%;
    background: url('data:image/svg+xml,<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100"><defs><pattern id="grain" width="100" height="100" patternUnits="userSpaceOnUse"><circle cx="25" cy="25" r="1" fill="rgba(255,255,255,0.1)"/><circle cx="75" cy="75" r="1" fill="rgba(255,255,255,0.1)"/><circle cx="50" cy="10" r="0.5" fill="rgba(255,255,255,0.05)"/><circle cx="10" cy="50" r="0.5" fill="rgba(255,255,255,0.05)"/><circle cx="90" cy="30" r="0.5" fill="rgba(255,255,255,0.05)"/></pattern></defs><rect width="100" height="100" fill="url(%23grain)"/></svg>');
    animation: float 20s ease-in-out infinite;
  }
}

@keyframes float {
  0%, 100% {
    transform: translate(-50%, -50%) rotate(0deg);
  }
  50% {
    transform: translate(-50%, -50%) rotate(180deg);
  }
}

// 响应式设计
@media (max-width: 480px) {
  .login-box {
    width: 90%;
    padding: 24px;
    margin: 20px;
  }
  
  .login-header {
    .title {
      font-size: 20px;
    }
  }
}

// 暗色主题适配
.dark {
  .login-box {
    background: rgba(31, 31, 31, 0.95);
  }
}
</style>
