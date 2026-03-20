<template>
  <div class="team-management-container">
    <el-row :gutter="20">
      <!-- 左侧：班组人员列表 -->
      <el-col :span="16">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>班组人员列表</span>
              <el-button type="primary" size="small" @click="openAddDialog">新增人员</el-button>
            </div>
          </template>

          <el-tabs v-model="activeTeam" @tab-click="handleTabClick" type="card">
            <el-tab-pane
              v-for="team in teams"
              :key="team.team_id"
              :label="team.team_name"
              :name="team.team_id"
            >
              <el-table :data="currentTeamMembers" border style="width: 100%" height="500">
                <el-table-column type="index" label="序号" width="80" align="center" />
                <el-table-column prop="employee_name" label="姓名" min-width="120" />
                <el-table-column prop="employee_no" label="工号" width="120" />
                <el-table-column label="所属班组" width="120">
                  <template #default="scope">
                    {{ scope.row.team?.team_name || team.team_name }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="100" fixed="right" align="center">
                  <template #default="scope">
                    <el-button
                      type="danger"
                      size="small"
                      :icon="Delete"
                      circle
                      @click="handleDelete(scope.row)"
                    />
                  </template>
                </el-table-column>
              </el-table>
            </el-tab-pane>
          </el-tabs>
        </el-card>
      </el-col>

      <!-- 右侧：批量添加组件 -->
      <el-col :span="8">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>批量添加人员</span>
            </div>
          </template>
          <el-form :model="addForm" ref="addFormRef" :rules="addRules" label-position="top">
            <el-form-item label="选择班组" prop="teamId">
              <el-select v-model="addForm.teamId" placeholder="请选择班组" style="width: 100%">
                <el-option
                  v-for="team in teams"
                  :key="team.team_id"
                  :label="team.team_name"
                  :value="team.team_id"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="人员姓名 (支持批量)" prop="names">
              <el-input
                v-model="addForm.names"
                type="textarea"
                :rows="6"
                placeholder="请输入人员姓名，多个姓名请用换行、逗号或空格分隔"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" style="width: 100%" @click="submitAdd(addFormRef)">
                确认添加
              </el-button>
            </el-form-item>
          </el-form>
          <div class="tips">
            <p><el-icon><InfoFilled /></el-icon> 说明：</p>
            <p>1. 选择班组后，输入人员姓名。</p>
            <p>2. 支持一次性输入多个姓名，系统将自动识别并批量添加。</p>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 弹窗 (用于列表页的新增按钮，复用右侧逻辑，为了方便手机端或单一视图，这里也可以直接引导去右侧，但为了完整性，这里也可以做一个简单的单条添加弹窗) -->
    <el-dialog v-model="dialogVisible" title="新增人员" width="400px">
      <el-form :model="dialogForm" label-width="80px">
        <el-form-item label="班组">
          <el-select v-model="dialogForm.teamId" placeholder="请选择班组" style="width: 100%" disabled>
             <el-option
                  v-for="team in teams"
                  :key="team.team_id"
                  :label="team.team_name"
                  :value="team.team_id"
                />
          </el-select>
        </el-form-item>
        <el-form-item label="姓名">
          <el-input v-model="dialogForm.name" placeholder="请输入姓名" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitDialogAdd">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { Delete, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getTeamList, getTeamMembers, createEmployee, batchCreateEmployee, deleteEmployee } from '@/api/team'

// --- 数据定义 ---
interface Team {
  team_id: number
  team_name: string
}

interface Member {
  employee_id: number
  employee_no: string
  employee_name: string
  team_id: number
  team?: Team
}

const teams = ref<Team[]>([])
const activeTeam = ref<number | string>('')
const allMembers = ref<Member[]>([])
const loading = ref(false)

// 右侧批量添加表单
const addFormRef = ref<FormInstance>()
const addForm = reactive({
  teamId: '' as number | string,
  names: ''
})

const addRules = reactive<FormRules>({
  teamId: [{ required: true, message: '请选择班组', trigger: 'change' }],
  names: [{ required: true, message: '请输入人员姓名', trigger: 'blur' }]
})

// 弹窗表单
const dialogVisible = ref(false)
const dialogForm = reactive({
  teamId: '' as number | string,
  name: ''
})

// --- 计算属性 ---
const currentTeamMembers = computed(() => {
  return allMembers.value // 因为现在每次点击都会调接口获取当前组人员，所以这里直接返回
})

// --- 方法 ---

const fetchTeams = async () => {
  try {
    const res = await getTeamList()
    if (res.code === 200) {
      teams.value = res.data || []
      if (teams.value.length > 0 && !activeTeam.value) {
        activeTeam.value = teams.value[0].team_id
        addForm.teamId = activeTeam.value
        fetchMembers(activeTeam.value as number)
      }
    }
  } catch (error) {
    ElMessage.error('获取班组失败')
  }
}

const fetchMembers = async (teamId: number) => {
  loading.value = true
  try {
    const res = await getTeamMembers(teamId)
    if (res.code === 200) {
      allMembers.value = res.data || []
    }
  } catch (error) {
    ElMessage.error('获取组员失败')
  } finally {
    loading.value = false
  }
}

const handleTabClick = (tab: any) => {
  const tId = Number(tab.props.name)
  activeTeam.value = tId
  addForm.teamId = tId
  fetchMembers(tId)
}

const handleDelete = (row: Member) => {
  ElMessageBox.confirm(
    `确定要删除人员 "${row.employee_name}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )
    .then(async () => {
      try {
        const res = await deleteEmployee(row.employee_id)
        if (res.code === 200) {
          ElMessage.success('删除成功')
          fetchMembers(activeTeam.value as number)
        } else {
          ElMessage.error(res.message || '删除失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '删除报错')
      }
    })
    .catch(() => {})
}

const submitAdd = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      const nameList = addForm.names.split(/[\n,，\s]+/).filter(n => n.trim())
      if (nameList.length === 0) {
        ElMessage.warning('请输入有效的人员姓名')
        return
      }

      try {
        const payload = {
          team_id: Number(addForm.teamId),
          employee_names: nameList
        }
        const res = await batchCreateEmployee(payload)
        if (res.code === 200) {
          ElMessage.success(`成功添加 ${nameList.length} 名人员`)
          addForm.names = ''
          if (activeTeam.value === addForm.teamId) {
            fetchMembers(activeTeam.value as number)
          } else {
            activeTeam.value = addForm.teamId
            fetchMembers(Number(addForm.teamId))
          }
        } else {
          ElMessage.error(res.message || '批量添加失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '批量添加报错')
      }
    }
  })
}

const openAddDialog = () => {
  dialogForm.teamId = activeTeam.value
  dialogForm.name = ''
  dialogVisible.value = true
}

const submitDialogAdd = async () => {
  if (!dialogForm.name) {
    ElMessage.warning('请输入姓名')
    return
  }
  
  try {
    const payload = {
      employee_name: dialogForm.name,
      team_id: Number(dialogForm.teamId)
    }
    const res = await createEmployee(payload)
    if (res.code === 200) {
      ElMessage.success('添加成功')
      dialogVisible.value = false
      if (activeTeam.value === dialogForm.teamId) {
        fetchMembers(activeTeam.value as number)
      } else {
        activeTeam.value = dialogForm.teamId
        fetchMembers(Number(dialogForm.teamId))
      }
    } else {
      ElMessage.error(res.message || '添加失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '添加报错')
  }
}

// 初始化
onMounted(() => {
  fetchTeams()
})
</script>

<style scoped>
.team-management-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.tips {
  margin-top: 20px;
  color: #909399;
  font-size: 13px;
  line-height: 1.6;
}
.tips p {
  margin: 5px 0;
  display: flex;
  align-items: center;
}
.tips .el-icon {
  margin-right: 5px;
}
</style>
