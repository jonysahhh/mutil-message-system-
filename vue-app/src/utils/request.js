import axios from 'axios'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useSystemStore } from '@/stores/system'

// 创建axios实例
const service = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '/api',
  timeout: 15000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求计数器，用于管理loading状态
let requestCount = 0
// 是否正在处理401错误
let isHandling401 = false

// 请求拦截器
service.interceptors.request.use(
  config => {
    const systemStore = useSystemStore()

    // 增加请求计数
    requestCount++

    // 显示加载状态
    if (requestCount === 1) {
      systemStore.isLoading = true
    }

    // 添加认证token
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }

    // 添加请求ID用于追踪
    config.headers['X-Request-ID'] = generateRequestId()

    return config
  },
  error => {
    const systemStore = useSystemStore()

    // 减少请求计数
    requestCount--
    if (requestCount <= 0) {
      requestCount = 0
      systemStore.isLoading = false
    }

    console.error('请求错误:', error)
    return Promise.reject(error)
  }
)

// 处理401错误的函数
const handle401Error = () => {
  if (isHandling401) {
    return Promise.reject(new Error('未授权'))
  }

  isHandling401 = true

  ElMessageBox.confirm('登录状态已过期，请重新登录', '系统提示', {
    confirmButtonText: '重新登录',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    localStorage.removeItem('token')
    window.location.href = '/login'
  }).catch(() => {
    // 用户取消登录，重置状态
    isHandling401 = false
  })

  return Promise.reject(new Error('未授权'))
}

// 响应拦截器
service.interceptors.response.use(
  response => {
    const systemStore = useSystemStore()

    // 减少请求计数
    requestCount--
    if (requestCount <= 0) {
      requestCount = 0
      systemStore.isLoading = false
    }

    // Handle file downloads: if the response is a blob, return the full response.
    if (response.request.responseType === 'blob' || (response.data instanceof Blob && response.data.size > 0)) {
      return response; // Return the full response object
    }

    const { code, message, data } = response.data

    // 根据业务状态码处理
    if (code === 200) {
      return data
    } else if (code === 401) {
      // 未授权，统一处理
      return handle401Error()
    } else {
      ElMessage.error(message || '请求失败')
      return Promise.reject(new Error(message || '请求失败'))
    }
  },
  error => {
    const systemStore = useSystemStore()

    // 减少请求计数
    requestCount--
    if (requestCount <= 0) {
      requestCount = 0
      systemStore.isLoading = false
    }

    let message = '网络错误'

    if (error.response) {
      const { status, data } = error.response
      switch (status) {
        case 400:
          message = data.message || '请求参数错误'
          break
        case 401:
          // 统一处理401错误，避免重复处理
          return handle401Error()
        case 403:
          message = '拒绝访问'
          break
        case 404:
          message = '请求资源不存在'
          break
        case 500:
          message = '服务器内部错误'
          break
        default:
          message = data.message || `连接错误${status}`
      }
    } else if (error.code === 'ECONNABORTED') {
      message = '请求超时'
    } else if (error.message) {
      message = error.message
    }

    // 只有非401错误才显示错误消息
    if (!error.response || error.response.status !== 401) {
      ElMessage.error(message)
    }

    console.error('响应错误:', error)
    return Promise.reject(error)
  }
)

// 生成请求ID
function generateRequestId() {
  return Date.now().toString(36) + Math.random().toString(36).substring(2)
}

export default service
