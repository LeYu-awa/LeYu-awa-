<template>
  <div class="login-container">
    <div class="login-card">
      <!-- 左侧背景图 -->
      <div class="left-side">
        <div class="bg-overlay"></div>
        
        <!-- 科技背景元素 -->
        <div class="tech-elements">
          <div class="circle circle-1"></div>
          <div class="circle circle-2"></div>
          <div class="circle circle-3"></div>
          <div class="line line-1"></div>
          <div class="line line-2"></div>
          <div class="line line-3"></div>
          <div class="dot dot-1"></div>
          <div class="dot dot-2"></div>
          <div class="dot dot-3"></div>
        </div>
        
        <div class="company-info">
          <h1>{{ $t('company.name') }}</h1>
          <p>{{ $t('company.slogan') }}</p>
        </div>
        
        <!-- 底部公司全称 -->
        <div class="company-name-overlay">{{ $t('company.fullName') }}</div>
      </div>
      
      <!-- 右侧登录表单 -->
      <div class="right-side">
        <div class="login-form-wrapper">
          <div class="form-header">
            <h2>{{ $t('login.title') }}</h2>
            <p>{{ $t('login.welcome') }}</p>
          </div>
          
          <el-form ref="loginFormRef" :model="loginForm" :rules="rules" class="login-form">
            <el-form-item prop="role">
              <el-select v-model="loginForm.role" :placeholder="$t('login.role')" style="width: 100%">
                <el-option :label="$t('login.roleAdmin')" value="admin" />
                <el-option :label="$t('login.roleUser')" value="user" />
              </el-select>
            </el-form-item>
            <el-form-item prop="username">
              <el-input 
                v-model="loginForm.username" 
                :placeholder="$t('login.usernamePlaceholder')"
                size="large"
              />
            </el-form-item>
            <el-form-item prop="password">
              <el-input 
                v-model="loginForm.password" 
                type="password" 
                :placeholder="$t('login.passwordPlaceholder')"
                size="large"
                show-password
                @keyup.enter="handleLogin"
              />
            </el-form-item>
            <div class="btn-group">
              <el-button type="primary" size="large" class="btn-login" :loading="loading" @click="handleLogin">
                {{ $t('login.loginBtn') }}
              </el-button>
              <el-button size="large" class="btn-cancel" @click="handleReset">
                {{ $t('login.cancelBtn') }}
              </el-button>
            </div>
          </el-form>
          
          <div class="language-wrap">
            <span>{{ $t('login.language') }}：</span>
            <select v-model="currentLocale" @change="changeLanguage">
              <option value="zh-CN">简体</option>
              <option value="zh-TW">繁体</option>
              <option value="en-US">English</option>
            </select>
          </div>
          
          <div class="version-info">CLR 4.0</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { useUserStore } from '../../stores/user'

const router = useRouter()
const { locale } = useI18n()
const userStore = useUserStore()
const loginFormRef = ref<FormInstance>()
const loading = ref(false)
const currentLocale = ref(localStorage.getItem('language') || 'zh-CN')

const loginForm = reactive({
  role: 'admin',
  username: '',
  password: ''
})

const rules = reactive<FormRules>({
  username: [{ required: true, message: '', trigger: 'blur' }],
  password: [{ required: true, message: '', trigger: 'blur' }]
})

const changeLanguage = () => {
  locale.value = currentLocale.value
  localStorage.setItem('language', currentLocale.value)
  updateRules()
}

const updateRules = () => {
  const { t } = useI18n()
  const usernameRules = rules.username as any
  const passwordRules = rules.password as any
  if (Array.isArray(usernameRules) && usernameRules[0]) {
    usernameRules[0].message = t('login.usernameRequired')
  }
  if (Array.isArray(passwordRules) && passwordRules[0]) {
    passwordRules[0].message = t('login.passwordRequired')
  }
}

onMounted(() => {
  if (userStore.token) {
    userStore.getUserInfo()
    router.push('/')
  }
  updateRules()
})

const handleLogin = async () => {
  if (!loginFormRef.value) return
  
  await loginFormRef.value.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        await userStore.login(loginForm)
        ElMessage.success('登录成功')
        router.push('/')
      } catch (error: any) {
        ElMessage.error(error.message || '登录失败')
      } finally {
        loading.value = false
      }
    }
  })
}

const handleReset = () => {
  loginForm.username = ''
  loginForm.password = ''
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  width: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  background: #f5f7fa;
}

.login-card {
  width: 1000px;
  height: 600px;
  display: flex;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.15);
}

/* 左侧背景 */
.left-side {
  flex: 1;
  background: url('https://pic2.zhimg.com/v2-8a3f4e5b9c1d2e3f4a5b6c7d8e9f0a1.jpg') center/cover no-repeat;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

.bg-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, rgba(21, 101, 192, 0.9) 0%, rgba(30, 64, 175, 0.95) 100%);
}

/* 科技背景元素 */
.tech-elements {
  position: absolute;
  inset: 0;
  overflow: hidden;
}

.circle {
  position: absolute;
  border: 1px solid rgba(255, 255, 255, 0.15);
  border-radius: 50%;
}

.circle-1 {
  width: 300px;
  height: 300px;
  top: -50px;
  left: -50px;
  animation: rotate 30s linear infinite;
}

.circle-2 {
  width: 200px;
  height: 200px;
  bottom: -30px;
  right: -30px;
  animation: rotate 25s linear infinite reverse;
}

.circle-3 {
  width: 150px;
  height: 150px;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  border-style: dashed;
  animation: rotate 20s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.line {
  position: absolute;
  background: linear-gradient(90deg, transparent, rgba(255,255,255,0.1), transparent);
  height: 1px;
}

.line-1 {
  width: 200px;
  top: 30%;
  left: 10%;
  transform: rotate(-30deg);
  animation: moveLine 8s ease-in-out infinite;
}

.line-2 {
  width: 150px;
  top: 60%;
  right: 15%;
  transform: rotate(45deg);
  animation: moveLine 10s ease-in-out infinite 2s;
}

.line-3 {
  width: 180px;
  bottom: 25%;
  left: 20%;
  transform: rotate(-15deg);
  animation: moveLine 12s ease-in-out infinite 4s;
}

@keyframes moveLine {
  0%, 100% { opacity: 0.3; transform: rotate(-30deg) translateX(0); }
  50% { opacity: 0.8; transform: rotate(-30deg) translateX(30px); }
}

.dot {
  position: absolute;
  width: 6px;
  height: 6px;
  background: rgba(255, 255, 255, 0.6);
  border-radius: 50%;
  animation: pulse 3s ease-in-out infinite;
}

.dot-1 { top: 20%; right: 25%; }
.dot-2 { bottom: 35%; left: 15%; animation-delay: 1s; }
.dot-3 { top: 45%; right: 10%; animation-delay: 2s; }

@keyframes pulse {
  0%, 100% { opacity: 0.3; transform: scale(1); }
  50% { opacity: 1; transform: scale(1.5); }
}

.company-info {
  position: relative;
  z-index: 1;
  text-align: center;
  color: white;
}

.company-info h1 {
  font-size: 36px;
  font-weight: 600;
  margin-bottom: 15px;
  letter-spacing: 4px;
}

.company-info p {
  font-size: 18px;
  opacity: 0.9;
  letter-spacing: 8px;
}

.company-name-overlay {
  position: absolute;
  bottom: 30px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 14px;
  color: rgba(255, 255, 255, 0.5);
  letter-spacing: 2px;
}

/* 右侧表单 */
.right-side {
  flex: 1;
  background: white;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 50px;
}

.login-form-wrapper {
  width: 100%;
  max-width: 360px;
}

.form-header {
  text-align: center;
  margin-bottom: 40px;
}

.form-header h2 {
  font-size: 28px;
  color: #1f2937;
  margin-bottom: 10px;
  font-weight: 600;
}

.form-header p {
  font-size: 14px;
  color: #9ca3af;
}

.login-form :deep(.el-input__wrapper),
.login-form :deep(.el-select .el-input__wrapper) {
  padding: 12px 15px;
  border-radius: 8px;
  box-shadow: none;
  border: 1px solid #e5e7eb;
}

.login-form :deep(.el-input__wrapper:hover),
.login-form :deep(.el-select .el-input__wrapper:hover) {
  border-color: #4080bf;
}

.login-form :deep(.el-input__wrapper.is-focus),
.login-form :deep(.el-select .el-input__wrapper.is-focus) {
  border-color: #4080bf;
  box-shadow: 0 0 0 3px rgba(64, 128, 191, 0.1);
}

.login-form :deep(.el-form-item) {
  margin-bottom: 24px;
}

.btn-group {
  display: flex;
  gap: 15px;
  margin-top: 30px;
}

.btn-login {
  flex: 1;
  height: 48px;
  background: linear-gradient(135deg, #4080bf 0%, #2563eb 100%);
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  letter-spacing: 4px;
}

.btn-login:hover {
  background: linear-gradient(135deg, #3070af 0%, #1d4ed8 100%);
}

.btn-cancel {
  flex: 1;
  height: 48px;
  background: #f3f4f6;
  color: #6b7280;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  font-size: 16px;
}

.btn-cancel:hover {
  background: #e5e7eb;
  color: #374151;
}

.language-wrap {
  text-align: right;
  margin-top: 25px;
  font-size: 12px;
  color: #9ca3af;
}

.language-wrap select {
  border: 1px solid #e5e7eb;
  padding: 3px 8px;
  font-size: 12px;
  border-radius: 4px;
  color: #6b7280;
  background: white;
  margin-left: 5px;
}

.version-info {
  text-align: right;
  margin-top: 15px;
  font-size: 12px;
  color: #d1d5db;
}
</style>
