<template>
  <div class="login-container">
    <div class="login-box">
      <div class="form-header">
        <h2>{{ $t('login.title') }}</h2>
        <p>{{ $t('login.welcome') }}</p>
      </div>

      <div class="login-tabs">
        <div 
          class="tab-item" 
          :class="{ active: loginMode === 'admin' && !isRegister }"
          @click="loginMode = 'admin'; isRegister = false"
        >
          管理员登录
        </div>
        <div 
          class="tab-item" 
          :class="{ active: loginMode === 'user' && !isRegister }"
          @click="loginMode = 'user'; isRegister = false"
        >
          用户登录
        </div>
        <div 
          class="tab-item" 
          :class="{ active: isRegister }"
          @click="isRegister = true; loginMode = 'user'"
        >
          用户注册
        </div>
      </div>
      
      <el-form v-if="!isRegister" ref="loginFormRef" :model="loginForm" :rules="rules" class="login-form">
        <el-form-item prop="username">
          <el-input 
            v-model="loginForm.username" 
            :placeholder="loginMode === 'admin' ? '请输入管理员账号' : '请输入员工账号'"
            size="large"
            :prefix-icon="User"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input 
            v-model="loginForm.password" 
            type="password" 
            :placeholder="loginMode === 'admin' ? '请输入管理员密码' : '请输入登录密码'"
            size="large"
            show-password
            :prefix-icon="Lock"
            @keyup.enter="handleLogin"
          />
        </el-form-item>
        <div class="btn-group">
          <el-button type="primary" size="large" class="btn-login" :loading="loading" @click="handleLogin">
            {{ loginMode === 'admin' ? '管理员登录' : '用户登录' }}
          </el-button>
        </div>
      </el-form>

      <!-- 注册表单 -->
      <el-form v-else ref="registerFormRef" :model="registerForm" :rules="registerRules" class="login-form">
        <el-form-item prop="username">
          <el-input 
            v-model="registerForm.username" 
            placeholder="请输入用户名"
            size="large"
            :prefix-icon="User"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input 
            v-model="registerForm.password" 
            type="password" 
            placeholder="请输入密码"
            size="large"
            show-password
            :prefix-icon="Lock"
          />
        </el-form-item>
        <el-form-item prop="confirmPassword">
          <el-input 
            v-model="registerForm.confirmPassword" 
            type="password" 
            placeholder="请确认密码"
            size="large"
            show-password
            :prefix-icon="Lock"
          />
        </el-form-item>
        <el-form-item prop="teamId">
          <el-select v-model="registerForm.teamId" placeholder="请选择所属身份/组别" size="large" style="width: 100%" @focus="fetchTeams">
            <el-option
              v-for="team in teams"
              :key="team.team_id"
              :label="team.team_name"
              :value="team.team_id"
            />
          </el-select>
        </el-form-item>
        <div class="btn-group">
          <el-button type="success" size="large" class="btn-login" :loading="loading" @click="handleRegister">
            立即注册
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
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { useUserStore } from '../../stores/user'
import { register, getPublicTeamList } from '@/api/user'

const router = useRouter()
const { locale } = useI18n()
const userStore = useUserStore()
const loginFormRef = ref<FormInstance>()
const registerFormRef = ref<FormInstance>()
const loading = ref(false)
const currentLocale = ref(localStorage.getItem('language') || 'zh-CN')
const loginMode = ref('admin') // 'admin' | 'user'
const isRegister = ref(false)
const teams = ref<any[]>([])

const loginForm = reactive({
  username: '',
  password: ''
})

const registerForm = reactive({
  username: '',
  password: '',
  confirmPassword: '',
  teamId: '' as number | string
})

const rules = reactive<FormRules>({
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }]
})

const registerRules = reactive<FormRules>({
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  confirmPassword: [
    { required: true, message: '请确认密码', trigger: 'blur' },
    {
      validator: (_rule: any, value: string, callback: any) => {
        if (value !== registerForm.password) {
          callback(new Error('两次输入密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  teamId: [{ required: true, message: '请选择身份/组别', trigger: 'change' }]
})

const fetchTeams = async () => {
  try {
    const res = await getPublicTeamList()
    if (res.code === 200) {
      teams.value = res.data || []
    }
  } catch (error) {
    console.error('获取班组失败', error)
  }
}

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
    router.push('/home')
  }
  updateRules()
  fetchTeams()
})

const handleLogin = async () => {
  if (!loginFormRef.value) return
  
  await loginFormRef.value.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        await userStore.login(loginForm)
        ElMessage.success(`${loginMode.value === 'admin' ? '管理员' : '用户'}登录成功`)
        router.push('/home')
      } catch (error: any) {
        ElMessage.error(error.message || '登录失败')
      } finally {
        loading.value = false
      }
    }
  })
}

const handleRegister = async () => {
  if (!registerFormRef.value) return
  await registerFormRef.value.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        const payload = {
          username: registerForm.username,
          password: registerForm.password,
          team_id: Number(registerForm.teamId)
        }
        const res = await register(payload)
        if (res.code === 200) {
          ElMessage.success('注册成功，请登录')
          isRegister.value = false
          loginForm.username = registerForm.username
          loginForm.password = ''
        } else {
          ElMessage.error(res.message || '注册失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '注册报错')
      } finally {
        loading.value = false
      }
    }
  })
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  width: 100%;
  position: relative;
  overflow: hidden;
  background:
    radial-gradient(circle at 18% 22%, rgba(64, 128, 191, 0.32) 0, rgba(64, 128, 191, 0) 24%),
    radial-gradient(circle at 82% 14%, rgba(37, 99, 235, 0.25) 0, rgba(37, 99, 235, 0) 26%),
    linear-gradient(135deg, #0f172a 0%, #173a63 40%, #e9f1fb 40%, #f8fbff 100%);
}

.login-container::before {
  content: '';
  position: absolute;
  inset: 0;
  background:
    linear-gradient(115deg, rgba(255, 255, 255, 0.08) 0%, rgba(255, 255, 255, 0) 42%),
    repeating-linear-gradient(
      135deg,
      rgba(255, 255, 255, 0.04) 0,
      rgba(255, 255, 255, 0.04) 12px,
      transparent 12px,
      transparent 26px
    );
  pointer-events: none;
}

.login-container::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(90deg, rgba(15, 23, 42, 0.34) 0%, rgba(15, 23, 42, 0.1) 34%, transparent 52%);
  pointer-events: none;
}

.login-box {
  position: absolute;
  top: 15%;
  right: 10%;
  width: 400px;
  background: rgba(255, 255, 255, 0.95);
  border-radius: 12px;
  padding: 40px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
  backdrop-filter: blur(10px);
  z-index: 1;
}

.login-tabs {
  display: flex;
  margin-bottom: 25px;
  border-bottom: 1px solid #e5e7eb;
}

.tab-item {
  flex: 1;
  text-align: center;
  padding: 12px 0;
  cursor: pointer;
  color: #6b7280;
  font-size: 15px;
  position: relative;
  transition: all 0.3s;
}

.tab-item.active {
  color: #4080bf;
  font-weight: 500;
}

.tab-item.active::after {
  content: '';
  position: absolute;
  bottom: -1px;
  left: 0;
  width: 100%;
  height: 2px;
  background-color: #4080bf;
}

.tab-item:hover {
  color: #4080bf;
}

.form-header {
  text-align: center;
  margin-bottom: 30px;
}

.form-header h2 {
  font-size: 28px;
  color: #1f2937;
  margin-bottom: 10px;
  font-weight: 600;
}

.form-header p {
  font-size: 14px;
  color: #6b7280;
}

.login-form :deep(.el-input__wrapper) {
  padding: 12px 15px;
  border-radius: 8px;
  box-shadow: none;
  border: 1px solid #e5e7eb;
}

.login-form :deep(.el-input__wrapper:hover) {
  border-color: #4080bf;
}

.login-form :deep(.el-input__wrapper.is-focus) {
  border-color: #4080bf;
  box-shadow: 0 0 0 3px rgba(64, 128, 191, 0.1);
}

.login-form :deep(.el-form-item) {
  margin-bottom: 24px;
}

.btn-group {
  margin-top: 20px;
}

.btn-login {
  width: 100%;
  height: 48px;
  background: linear-gradient(135deg, #4080bf 0%, #2563eb 100%);
  border: none;
  border-radius: 8px;
  font-size: 16px;
  font-weight: 500;
  letter-spacing: 2px;
}

.btn-login:hover {
  background: linear-gradient(135deg, #3070af 0%, #1d4ed8 100%);
}

.language-wrap {
  text-align: right;
  margin-top: 20px;
  font-size: 12px;
  color: #9ca3af;
  border-top: 1px solid #e5e7eb;
  padding-top: 15px;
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
  text-align: center;
  margin-top: 15px;
  font-size: 12px;
  color: #d1d5db;
}

@media (max-width: 768px) {
  .login-container {
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
    background:
      radial-gradient(circle at top, rgba(64, 128, 191, 0.3), transparent 42%),
      linear-gradient(180deg, #102038 0%, #173a63 45%, #edf3fb 100%);
  }

  .login-container::after {
    background: linear-gradient(180deg, rgba(15, 23, 42, 0.2) 0%, transparent 40%);
  }

  .login-box {
    position: relative;
    top: auto;
    right: auto;
    width: min(100%, 420px);
    padding: 28px 24px;
  }
}
</style>
