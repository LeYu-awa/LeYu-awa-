import axios from 'axios'
import { ElMessage } from 'element-plus'

const service: any = axios.create({
  baseURL: import.meta.env.VITE_APP_BASE_API || '', // 默认使用相对路径，由 Nginx 代理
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
