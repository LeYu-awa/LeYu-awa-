<template>
  <div class="user-layout">
    <el-card class="box-card">
      <div class="header">
        <img src="@/assets/logo.png" width="100" class="logo" />
        <div class="title">ERP进销存管理系统</div>
      </div>
      
      <el-form 
        ref="formRef" 
        :model="form" 
        :rules="rules" 
        label-width="80px"
        class="set-password-form"
      >
        <el-form-item label="用户名" prop="username">
          <el-input v-model="form.username" size="large" />
        </el-form-item>
        <el-form-item label="旧密码" prop="old_password">
          <el-input 
            v-model="form.old_password" 
            type="password" 
            size="large" 
            show-password
          />
        </el-form-item>
        <el-form-item label="新密码" prop="new_password">
          <el-input 
            v-model="form.new_password" 
            type="password" 
            size="large" 
            show-password
          />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirm">
          <el-input 
            v-model="form.confirm" 
            type="password" 
            size="large" 
            show-password
          />
        </el-form-item>
        
        <div class="form-footer">
          <el-button link @click="$router.push('/login')">返回登录</el-button>
        </div>
        
        <el-button 
          type="primary" 
          size="large" 
          :loading="isLoading" 
          class="submit-btn" 
          @click="handleSubmit"
        >
          修改密码
        </el-button>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { setPassword } from '@/api/user'

const router = useRouter()
const formRef = ref<FormInstance>()
const isLoading = ref(false)

const form = reactive({
  username: '',
  old_password: '',
  new_password: '',
  confirm: ''
})

const validateConfirm = (rule: any, value: any, callback: any) => {
  void rule
  if (value === '') {
    callback(new Error('请再次输入新密码'))
  } else if (value !== form.new_password) {
    callback(new Error('两次输入密码不一致'))
  } else {
    callback()
  }
}

const rules = reactive<FormRules>({
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  old_password: [{ required: true, message: '请输入旧密码', trigger: 'blur' }],
  new_password: [{ required: true, message: '请输入新密码', trigger: 'blur' }],
  confirm: [{ validator: validateConfirm, trigger: 'blur' }]
})

const handleSubmit = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (valid) {
      isLoading.value = true
      try {
        await setPassword(form)
        ElMessage.success('设置成功')
        router.push('/login')
      } catch (error: any) {
        ElMessage.error(error.message || '修改失败')
      } finally {
        isLoading.value = false
      }
    }
  })
}
</script>

<style scoped>
.user-layout {
  min-height: 100vh;
  padding: 10vh 0;
  display: flex;
  justify-content: center;
  align-items: flex-start;
  background:
    radial-gradient(circle at top center, rgba(80, 121, 158, 0.24) 0, rgba(80, 121, 158, 0) 30%),
    linear-gradient(180deg, #eef5fb 0%, #dfeaf7 42%, #f7fbff 100%);
}

.box-card {
  width: 480px;
  border-radius: 8px;
  padding-bottom: 32px;
  border: 1px solid rgba(80, 121, 158, 0.12);
  box-shadow: 0 20px 45px rgba(80, 121, 158, 0.14);
}

.header {
  text-align: center;
  padding-top: 16px;
}

.logo {
  cursor: pointer;
  margin-top: 16px;
}

.title {
  text-align: center;
  font-size: 20px;
  color: #50799e;
  margin-top: 8px;
  margin-bottom: 24px;
  font-weight: bold;
}

.set-password-form {
  padding: 0 20px;
}

.form-footer {
  margin-bottom: 16px;
  padding-left: 80px; /* Align with label width */
}

.submit-btn {
  width: 100%;
}

@media (max-width: 768px) {
  .user-layout {
    padding: 32px 16px;
    align-items: center;
  }

  .box-card {
    width: min(100%, 480px);
  }
}
</style>
