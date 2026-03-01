import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useUserStore = defineStore('user', () => {
  const token = ref(localStorage.getItem('token') || '')
  const userInfo = ref({
    username: 'admin',
    role: 'admin',
    name: '系统管理员'
  })

  const login = async (_loginForm: any) => {
    // 模拟登录请求
    return new Promise<boolean>((resolve) => {
      setTimeout(() => {
        token.value = 'mock-token-' + Date.now()
        localStorage.setItem('token', token.value)
        resolve(true)
      }, 500)
    })
  }

  const logout = () => {
    token.value = ''
    localStorage.removeItem('token')
  }

  return {
    token,
    userInfo,
    login,
    logout
  }
})
