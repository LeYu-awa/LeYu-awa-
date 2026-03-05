import { defineStore } from 'pinia'
import { ref } from 'vue'
// 临时使用 axios 替代，需安装或创建 @/utils/request
import axios from 'axios'

const request = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || '',
  timeout: 10000
})

export default request

interface UserInfo {
  id: number
  username: string
  role_id: number
  role_name?: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref<UserInfo | null>(JSON.parse(localStorage.getItem('userInfo') || 'null'))

  const login = async (loginData: { username: string; password: string }) => {
    const res = await request({
      url: '/api/login',
      method: 'post',
      data: loginData
    })
    
    if (res.data.code === 200) {
      token.value = res.data.token
      userInfo.value = res.data.user
      localStorage.setItem('token', res.data.token)
      localStorage.setItem('userInfo', JSON.stringify(res.data.user))
      return res.data
    }
    throw new Error(res.data.message || '登录失败')
  }

  const logout = () => {
    token.value = ''
    userInfo.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('userInfo')
  }

  const getUserInfo = () => {
    const info = localStorage.getItem('userInfo')
    if (info) {
      userInfo.value = JSON.parse(info)
    }
  }

  return {
    token,
    userInfo,
    login,
    logout,
    getUserInfo
  }
})
