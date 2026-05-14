<template>
  <div class="user-management">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">用户管理</div>
        <el-button type="primary" @click="handleAdd">新增用户</el-button>
      </div>
      <el-table :data="userList" v-loading="loading" border style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" align="center" />
        <el-table-column prop="username" label="用户名" min-width="120" />
        <el-table-column label="角色" width="120" align="center">
          <template #default="scope">
            <el-tag :type="scope.row.role_id === 1 ? 'danger' : 'primary'">
              {{ getRoleLabel(scope.row.role?.role_name || scope.row.role_name, scope.row.role_id) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="所属组别" width="150" align="center">
          <template #default="scope">
            {{ scope.row.team?.team_name || '未分配' }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100" align="center">
          <template #default="scope">
            <el-tag :type="scope.row.status === 1 ? 'success' : 'danger'">
              {{ scope.row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right" align="center">
          <template #default="scope">
            <el-button size="small" type="primary" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 用户编辑/新增弹窗 -->
    <el-dialog v-model="dialogVisible" :title="isEdit ? '编辑用户' : '新增用户'" width="500px">
      <el-form :model="userForm" ref="userFormRef" :rules="rules" label-width="100px">
        <el-form-item label="用户名" prop="username">
          <el-input v-model="userForm.username" :disabled="isEdit" placeholder="请输入用户名" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="密码" prop="password">
          <el-input v-model="userForm.password" type="password" show-password placeholder="请输入密码" />
        </el-form-item>
        <el-form-item label="角色权限" prop="role_id">
          <el-select v-model="userForm.role_id" placeholder="请选择角色" style="width: 100%">
            <el-option
              v-for="role in roleOptions"
              :key="role.role_id"
              :label="getRoleLabel(role.role_name, role.role_id)"
              :value="role.role_id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="所属组别" prop="team_id">
          <el-select v-model="userForm.team_id" placeholder="请选择组别" style="width: 100%" clearable>
            <el-option
              v-for="team in teams"
              :key="team.team_id"
              :label="team.team_name"
              :value="team.team_id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="userForm.status">
            <el-radio :label="1">启用</el-radio>
            <el-radio :label="0">禁用</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="submitForm(userFormRef)">
            确认
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getUserList, createUser, updateUser, deleteUser, getRoleList } from '@/api/user'
import { getTeamList } from '@/api/team'
import { ROLE_ADMIN, getRoleLabel } from '@/constants/roles'

const userList = ref([])
const teams = ref<any[]>([])
const roleOptions = ref<any[]>([])
const loading = ref(false)
const dialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const userFormRef = ref<FormInstance>()

const userForm = reactive({
  id: undefined as number | undefined,
  username: '',
  password: '',
  role_id: 0,
  team_id: undefined as number | undefined,
  status: 1
})

const rules = reactive<FormRules>({
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
  role_id: [{ required: true, message: '请选择角色', trigger: 'change' }]
})

const fetchUsers = async () => {
  loading.value = true
  try {
    const res = await getUserList()
    if (res.code === 200) {
      userList.value = res.data || []
    }
  } catch (error) {
    ElMessage.error('获取用户列表失败')
  } finally {
    loading.value = false
  }
}

const fetchTeams = async () => {
  try {
    const res = await getTeamList()
    if (res.code === 200) {
      teams.value = res.data || []
    }
  } catch (error) {
    console.error('获取班组失败')
  }
}

const fetchRoles = async () => {
  try {
    const res = await getRoleList()
    if (res.code === 200) {
      roleOptions.value = res.data || []
      if (!userForm.role_id) {
        const defaultRole = roleOptions.value.find((item: any) => item.role_name === 'workshop')
          || roleOptions.value.find((item: any) => item.role_name !== ROLE_ADMIN)
        userForm.role_id = defaultRole?.role_id || 0
      }
    }
  } catch (error) {
    console.error('获取角色失败', error)
  }
}

const handleAdd = () => {
  isEdit.value = false
  userForm.id = undefined
  userForm.username = ''
  userForm.password = ''
  userForm.role_id = roleOptions.value.find((item: any) => item.role_name === 'workshop')?.role_id
    || roleOptions.value.find((item: any) => item.role_name !== ROLE_ADMIN)?.role_id
    || 0
  userForm.team_id = undefined
  userForm.status = 1
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  isEdit.value = true
  userForm.id = row.id
  userForm.username = row.username
  userForm.password = ''
  userForm.role_id = row.role_id
  userForm.team_id = row.team_id
  userForm.status = row.status
  dialogVisible.value = true
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm(
    `确定要删除用户 "${row.username}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )
    .then(async () => {
      try {
        const res = await deleteUser(row.id)
        if (res.code === 200) {
          ElMessage.success('删除成功')
          fetchUsers()
        }
      } catch (error: any) {
        ElMessage.error(error.message || '删除失败')
      }
    })
    .catch(() => {})
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const payload = {
          username: userForm.username,
          password: userForm.password,
          role_id: userForm.role_id,
          team_id: userForm.team_id || null,
          status: userForm.status
        }
        
        let res
        if (isEdit.value && userForm.id) {
          res = await updateUser(userForm.id, payload)
        } else {
          res = await createUser(payload)
        }
        
        if (res.code === 200) {
          ElMessage.success(isEdit.value ? '更新成功' : '创建成功')
          dialogVisible.value = false
          fetchUsers()
        } else {
          ElMessage.error(res.message || '提交失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '提交报错')
      } finally {
        submitLoading.value = false
      }
    }
  })
}

onMounted(() => {
  fetchUsers()
  fetchTeams()
  fetchRoles()
})
</script>

<style scoped>
.user-management {
  padding: 20px;
}
</style>
