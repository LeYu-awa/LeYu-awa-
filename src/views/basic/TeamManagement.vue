<template>
  <div class="team-management-container">
    <el-row :gutter="20">
      <!-- 左侧：班组人员列表 -->
      <el-col :span="16">
        <el-card>
          <div class="page-title-container">
            <div class="page-title">班组人员列表</div>
            <div class="header-actions">
              <el-button type="danger" size="small" :disabled="!activeTeam" @click="handleDeleteTeam">删除当前班组</el-button>
              <el-button type="success" size="small" @click="openAddTeamDialog">新增班组</el-button>
              <el-button type="primary" size="small" @click="openAddDialog">新增人员</el-button>
            </div>
          </div>

          <el-tabs v-model="activeTeam" @tab-click="handleTabClick" type="card">
            <el-tab-pane
              v-for="team in displayTeams"
              :key="team.team_id"
              :label="team.team_name"
              :name="team.team_id"
            >
              <el-table :data="currentTeamMembers" border style="width: 100%" height="500">
                <el-table-column type="index" label="序号" width="80" align="center" />
                <el-table-column prop="name" label="姓名" min-width="120" />
                <el-table-column prop="employeeId" label="工号" width="120" />
                <el-table-column label="所属班组" width="120">
                  <template #default="scope">
                    {{ scope.row.teamName || team.team_name }}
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
          <div class="page-title">批量添加人员</div>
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

    <!-- 新增班组弹窗 -->
    <el-dialog v-model="teamDialogVisible" title="新增班组" width="400px">
      <el-form :model="teamForm" label-width="80px" @submit.prevent>
        <el-form-item label="班组名称">
          <el-input v-model="teamForm.teamName" placeholder="例如：研磨、抛光等" @keyup.enter="submitAddTeam" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="teamDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitAddTeam">确认</el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 弹窗 (用于列表页的新增人员) -->
    <el-dialog v-model="dialogVisible" title="新增人员" width="400px">
      <el-form :model="dialogForm" label-width="80px">
        <el-form-item label="班组">
          <el-select v-model="dialogForm.teamId" placeholder="请选择班组" style="width: 100%">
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
        <el-form-item label="工号">
          <el-input v-model="dialogForm.employeeNo" placeholder="可不填，自动生成" />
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
import { getTeamList, getTeamMembers, createEmployee, batchCreateEmployee, deleteEmployee, createTeam, deleteTeam } from '@/api/team'
import { getEmployeeList } from '@/api/employee'
import { normalizeEmployee } from '@/utils/employee'

// --- 数据定义 ---
interface Team {
  team_id: number | string
  team_name: string
}

interface Member {
  id: number
  employeeId: string
  name: string
  teamId: number
  teamName?: string
  position?: string
}

const teams = ref<Team[]>([])
const activeTeam = ref<number | string>('')
const allMembers = ref<Member[]>([])
const ungroupedMembers = ref<Member[]>([])
const loading = ref(false)
const UNGROUPED_TEAM_KEY = '__ungrouped__'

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
  name: '',
  employeeNo: ''
})

// 新增班组表单
const teamDialogVisible = ref(false)
const teamForm = reactive({
  teamName: ''
})

// --- 计算属性 ---
const currentTeamMembers = computed(() => {
  return activeTeam.value === UNGROUPED_TEAM_KEY ? ungroupedMembers.value : allMembers.value
})

const displayTeams = computed(() => {
  if (!ungroupedMembers.value.length) {
    return teams.value
  }
  return [...teams.value, { team_id: UNGROUPED_TEAM_KEY, team_name: '未分组人员' }]
})

// --- 方法 ---

const fetchTeams = async () => {
  try {
    const res = await getTeamList()
    if (res.code === 200) {
      teams.value = res.data || []
      await fetchUngroupedMembers()
      if (activeTeam.value === UNGROUPED_TEAM_KEY && !ungroupedMembers.value.length) {
        activeTeam.value = ''
      }
      if (teams.value.length > 0 && !activeTeam.value) {
        activeTeam.value = teams.value[0]?.team_id ?? ''
        addForm.teamId = activeTeam.value
        fetchMembers(Number(activeTeam.value))
      } else if (!activeTeam.value && ungroupedMembers.value.length > 0) {
        activeTeam.value = UNGROUPED_TEAM_KEY
      } else if (activeTeam.value === UNGROUPED_TEAM_KEY) {
        fetchUngroupedMembers()
      }
    }
  } catch (error) {
    ElMessage.error('获取班组失败')
  }
}

const fetchUngroupedMembers = async () => {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      ungroupedMembers.value = (res.data || [])
        .map((item: any) => normalizeEmployee(item))
        .filter((item: any) => !item.teamId)
        .map((item: any) => ({
          id: item.id,
          employeeId: item.employeeNo,
          name: item.name,
          teamId: 0,
          teamName: '',
          position: item.position
        }))
      return
    }
  } catch (_) {}
  ungroupedMembers.value = []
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
  const tabName = tab.props.name
  activeTeam.value = tabName
  if (tabName === UNGROUPED_TEAM_KEY) {
    fetchUngroupedMembers()
    return
  }
  const tId = Number(tabName)
  addForm.teamId = tId
  fetchMembers(tId)
}

const handleDelete = (row: Member) => {
  ElMessageBox.confirm(
    `确定要删除人员 "${row.name}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )
    .then(async () => {
      try {
        const res = await deleteEmployee(row.id)
        if (res.code === 200) {
          ElMessage.success('删除成功')
          if (activeTeam.value === UNGROUPED_TEAM_KEY) {
            fetchUngroupedMembers()
          } else {
            fetchMembers(Number(activeTeam.value))
          }
        } else {
          ElMessage.error(res.message || '删除失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '删除报错')
      }
    })
    .catch(() => {})
}

const handleDeleteTeam = () => {
  const team = teams.value.find(t => t.team_id === activeTeam.value)
  if (!team) return

  ElMessageBox.confirm(
    `确定要删除班组 "${team.team_name}" 吗？该班组下的人员会一并删除。`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )
    .then(async () => {
      try {
        const res = await deleteTeam(Number(team.team_id))
        if (res.code === 200) {
          ElMessage.success('班组删除成功')
          activeTeam.value = ''
          await fetchTeams()
        } else {
          ElMessage.error(res.message || '班组删除失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '班组删除报错')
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
          names: nameList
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
        const message = error.response?.data?.message || error.message || '批量添加报错'
        ElMessage.error(message)
      }
    }
  })
}

const openAddDialog = () => {
  if (teams.value.length === 0) {
    ElMessage.warning('请先新增班组')
    return
  }
  dialogForm.teamId = Number(activeTeam.value) || ''
  dialogForm.name = ''
  dialogForm.employeeNo = ''
  dialogVisible.value = true
}

const openAddTeamDialog = () => {
  teamForm.teamName = ''
  teamDialogVisible.value = true
}

const submitAddTeam = async () => {
  if (!teamForm.teamName.trim()) {
    ElMessage.warning('请输入班组名称')
    return
  }
  try {
    const res = await createTeam({ team_name: teamForm.teamName.trim() })
    if (res.code === 200) {
      ElMessage.success('班组创建成功')
      teamDialogVisible.value = false
      await fetchTeams()
    } else {
      ElMessageBox.alert(res.message || '班组创建失败', '班组创建失败', {
        type: 'error',
        confirmButtonText: '我知道了'
      })
    }
  } catch (error: any) {
    const message = error.response?.data?.message || error.message || '班组创建失败'
    ElMessageBox.alert(message, '班组创建失败', {
      type: 'error',
      confirmButtonText: '我知道了'
    })
  }
}

const submitDialogAdd = async () => {
  if (!dialogForm.teamId) {
    ElMessage.warning('请选择班组')
    return
  }
  if (!dialogForm.name) {
    ElMessage.warning('请输入姓名')
    return
  }
  
  try {
    const payload = {
      employee_name: dialogForm.name,
      team_id: Number(dialogForm.teamId),
      employee_no: dialogForm.employeeNo.trim(),
      position: '' // 传空字符串以匹配后端结构
    }
    const res = await createEmployee(payload)
    if (res.code === 200) {
      ElMessage.success('添加成功')
      dialogVisible.value = false
      if (Number(activeTeam.value) === dialogForm.teamId) {
        fetchMembers(Number(activeTeam.value))
      } else {
        activeTeam.value = dialogForm.teamId
        fetchMembers(Number(dialogForm.teamId))
      }
    } else {
      ElMessage.error(res.message || '添加失败')
    }
  } catch (error: any) {
    const message = error.response?.data?.message || error.message || '添加报错'
    ElMessage.error(message)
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
