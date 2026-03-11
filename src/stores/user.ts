import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as loginApi } from '@/api/user'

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
    // 调用真实接口
    const res: any = await loginApi(loginData)
    
    // 根据 API 文档，res 已经是 response.data (因为拦截器返回了 response.data)
    if (res.code === 200) {
      token.value = res.data.token
      userInfo.value = res.data.user
      localStorage.setItem('token', res.data.token)
      localStorage.setItem('userInfo', JSON.stringify(res.data.user))
      return res.data
    }
    throw new Error(res.message || '登录失败')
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
