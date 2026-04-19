<template>
  <div class="role-management">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">角色管理</div>
        <el-button type="primary" @click="handleAdd">新增角色</el-button>
      </div>
      <el-table :data="roleList" v-loading="loading" border style="width: 100%">
        <el-table-column prop="role_id" label="ID" width="80" align="center" />
        <el-table-column prop="role_name" label="角色名称" width="150" align="center">
          <template #default="scope">
            <el-tag :type="scope.row.role_id === 1 ? 'danger' : 'primary'">{{ scope.row.role_name }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="200" />
        <el-table-column label="操作" width="280" fixed="right" align="center">
          <template #default="scope">
            <el-button size="small" type="primary" plain @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="success" plain @click="handlePermission(scope.row)">权限设置</el-button>
            <el-button size="small" type="danger" plain :disabled="scope.row.role_id === 1" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 角色编辑/新增弹窗 -->
    <el-dialog v-model="roleDialogVisible" :title="isEdit ? '编辑角色' : '新增角色'" width="500px">
      <el-form :model="roleForm" ref="roleFormRef" :rules="roleRules" label-width="100px">
        <el-form-item label="角色名称" prop="role_name">
          <el-input v-model="roleForm.role_name" placeholder="请输入角色名称" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="roleForm.description" type="textarea" placeholder="请输入角色描述" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitRoleForm(roleFormRef)">确认</el-button>
      </template>
    </el-dialog>

    <!-- 权限设置弹窗 -->
    <el-dialog v-model="permDialogVisible" title="权限设置" width="600px">
      <div v-loading="permLoading">
        <el-tree
          ref="treeRef"
          :data="permissionData"
          show-checkbox
          node-key="permission_id"
          :props="defaultProps"
          default-expand-all
        />
      </div>
      <template #footer>
        <el-button @click="permDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="submitPermissions">保存权限</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, nextTick } from 'vue'
import { getRoleList, createRole, updateRole, deleteRole, getPermissionList, setRolePermissions } from '@/api/user'
import { ElMessage, ElMessageBox, ElTree } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

interface RoleItem {
  role_id: number
  role_name: string
  description?: string
}

interface PermissionNode {
  permission_id: number | string
  permission_name: string
  permission_code: string
  description?: string
  children?: PermissionNode[]
}

const roleList = ref<RoleItem[]>([])
const loading = ref(false)
const roleDialogVisible = ref(false)
const permDialogVisible = ref(false)
const isEdit = ref(false)
const submitLoading = ref(false)
const permLoading = ref(false)
const roleFormRef = ref<FormInstance>()
const treeRef = ref<InstanceType<typeof ElTree>>()

const roleForm = reactive({
  role_id: undefined as number | undefined,
  role_name: '',
  description: ''
})

const roleRules = reactive<FormRules>({
  role_name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }]
})

const permissionData = ref<PermissionNode[]>([])
const defaultProps = {
  children: 'children',
  label: (data: any) => data.description || data.permission_name
}

// 将扁平化的权限列表转换为树形结构
const buildPermissionTree = (list: any[]) => {
  const root: any[] = []
  const map: { [key: string]: any } = {}

  list.forEach(item => {
    const parts = item.permission_code.split(':')
    let currentLevel = root
    let currentCode = ''

    parts.forEach((part: string, index: number) => {
      currentCode = currentCode ? `${currentCode}:${part}` : part
      
      if (!map[currentCode]) {
        const isLast = index === parts.length - 1
        const node = {
          permission_id: isLast ? item.permission_id : `parent_${currentCode}`,
          permission_name: isLast ? item.permission_name : part,
          permission_code: currentCode,
          description: isLast ? item.description : part,
          children: []
        }
        map[currentCode] = node
        currentLevel.push(node)
      }
      currentLevel = map[currentCode].children
    })
  })
  return root
}

const currentRoleId = ref<number | undefined>(undefined)

const fetchRoles = async () => {
  loading.value = true
  try {
    const res = await getRoleList()
    if (res.code === 200) {
      roleList.value = res.data || []
    }
  } catch (error) {
    ElMessage.error('获取角色列表失败')
  } finally {
    loading.value = false
  }
}

const fetchPermissions = async () => {
  permLoading.value = true
  try {
    const res = await getPermissionList()
    if (res.code === 200) {
      const flatList = res.data || []
      // 如果数据结构已经是树形，直接赋值；如果是扁平结构且带冒号，手动构建树
      if (flatList.length > 0 && !flatList[0].children) {
        permissionData.value = buildPermissionTree(flatList)
      } else {
        permissionData.value = flatList
      }
    }
  } catch (error) {
    ElMessage.error('获取权限列表失败')
  } finally {
    permLoading.value = false
  }
}

const handleAdd = () => {
  isEdit.value = false
  roleForm.role_id = undefined
  roleForm.role_name = ''
  roleForm.description = ''
  roleDialogVisible.value = true
}

const handleEdit = (row: any) => {
  isEdit.value = true
  roleForm.role_id = row.role_id
  roleForm.role_name = row.role_name
  roleForm.description = row.description
  roleDialogVisible.value = true
}

const handlePermission = async (row: any) => {
  currentRoleId.value = row.role_id
  permDialogVisible.value = true
  if (permissionData.value.length === 0) {
    await fetchPermissions()
  }
  
  nextTick(() => {
    if (treeRef.value) {
      const checkedIds = row.permissions?.map((p: any) => p.permission_id) || []
      treeRef.value.setCheckedKeys(checkedIds)
    }
  })
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm(`确定要删除角色 "${row.role_name}" 吗？`, '警告', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      const res = await deleteRole(row.role_id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        fetchRoles()
      }
    } catch (error: any) {
      ElMessage.error(error.message || '删除失败')
    }
  }).catch(() => {})
}

const submitRoleForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const payload = {
          role_name: roleForm.role_name,
          description: roleForm.description
        }
        let res
        if (isEdit.value && roleForm.role_id) {
          res = await updateRole(roleForm.role_id, payload)
        } else {
          res = await createRole(payload)
        }
        if (res.code === 200) {
          ElMessage.success(isEdit.value ? '更新成功' : '创建成功')
          roleDialogVisible.value = false
          fetchRoles()
        }
      } catch (error: any) {
        ElMessage.error(error.message || '提交失败')
      } finally {
        submitLoading.value = false
      }
    }
  })
}

const submitPermissions = async () => {
  if (!currentRoleId.value || !treeRef.value) return
  const checkedKeys = treeRef.value.getCheckedKeys() as (number | string)[]
  // 过滤掉虚拟父节点 (以 parent_ 开头的字符串)
  const actualPermissionIds = checkedKeys.filter(key => typeof key === 'number') as number[]
  
  submitLoading.value = true
  try {
    const res = await setRolePermissions(currentRoleId.value, actualPermissionIds)
    if (res.code === 200) {
      ElMessage.success('权限更新成功')
      permDialogVisible.value = false
      fetchRoles() // 刷新角色列表以更新权限显示
    }
  } catch (error: any) {
    ElMessage.error(error.message || '权限保存失败')
  } finally {
    submitLoading.value = false
  }
}

onMounted(() => {
  fetchRoles()
})
</script>

<style scoped>
.role-management {
  padding: 20px;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}
</style>
