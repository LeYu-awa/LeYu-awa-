import axios from 'axios'
import { ElMessage } from 'element-plus'

const rawBaseURL = import.meta.env.VITE_APP_BASE_API || ''
const isLocalHost = ['localhost', '127.0.0.1'].includes(window.location.hostname)
const baseURL =
  !isLocalHost && /^https?:\/\/(127\.0\.0\.1|localhost)(:\d+)?$/i.test(rawBaseURL)
    ? ''
    : rawBaseURL

const service: any = axios.create({
  // When the page is opened from a real server domain, do not call the end user's loopback address.
  baseURL,
  timeout: 5000
})

service.interceptors.request.use(
  (config: any) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error: any) => {
    console.log(error)
    return Promise.reject(error)
  }
)

service.interceptors.response.use(
  (response: any) => {
    const res = response.data
    if (res.code === 401) {
      ElMessage.error('登录已过期，请重新登录')
      localStorage.removeItem('token')
      window.location.href = '/login'
      return Promise.reject(new Error('Unauthorized'))
    }
    return res
  },
  (error: any) => {
    console.log('err' + error)
    const backendMsg = error.response?.data?.message
    ElMessage.error(backendMsg || error.message || '请求失败')
    return Promise.reject(error)
  }
)

export default service
