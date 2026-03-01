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
              :key="team.id"
              :label="team.name"
              :name="team.id"
            >
              <el-table :data="currentTeamMembers" border style="width: 100%" height="500">
                <el-table-column type="index" label="序号" width="80" align="center" />
                <el-table-column prop="name" label="姓名" min-width="120" />
                <el-table-column prop="employeeId" label="工号" width="120" />
                <el-table-column prop="teamName" label="所属班组" width="120" />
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
                  :key="team.id"
                  :label="team.name"
                  :value="team.id"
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
                  :key="team.id"
                  :label="team.name"
                  :value="team.id"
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

// --- 数据定义 ---
interface Team {
  id: string
  name: string
}

interface Member {
  id: number
  name: string
  employeeId: string
  teamId: string
  teamName: string
}

// 6个班组
const teams = ref<Team[]>([
  { id: 'slicing', name: '切片组' },
  { id: 'grinding', name: '研磨组' },
  { id: 'polishing', name: '抛光组' },
  { id: 'cleaning', name: '清洗组' },
  { id: 'inspection', name: '检验组' },
  { id: 'packaging', name: '包装组' }
])

const activeTeam = ref('slicing')

// 模拟人员数据
const allMembers = ref<Member[]>([
  { id: 1, name: '张三', employeeId: 'E001', teamId: 'slicing', teamName: '切片组' },
  { id: 2, name: '李四', employeeId: 'E002', teamId: 'slicing', teamName: '切片组' },
  { id: 3, name: '王五', employeeId: 'E003', teamId: 'grinding', teamName: '研磨组' },
  { id: 4, name: '赵六', employeeId: 'E004', teamId: 'polishing', teamName: '抛光组' },
  { id: 5, name: '孙七', employeeId: 'E005', teamId: 'cleaning', teamName: '清洗组' },
])

// 右侧批量添加表单
const addFormRef = ref<FormInstance>()
const addForm = reactive({
  teamId: '',
  names: ''
})

const addRules = reactive<FormRules>({
  teamId: [{ required: true, message: '请选择班组', trigger: 'change' }],
  names: [{ required: true, message: '请输入人员姓名', trigger: 'blur' }]
})

// 弹窗表单
const dialogVisible = ref(false)
const dialogForm = reactive({
  teamId: '',
  name: ''
})

// --- 计算属性 ---
const currentTeamMembers = computed(() => {
  return allMembers.value.filter(m => m.teamId === activeTeam.value)
})

// --- 方法 ---
const handleTabClick = (tab: any) => {
  // 切换 tab 时，同步更新右侧表单的默认班组
  addForm.teamId = tab.props.name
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
    .then(() => {
      const index = allMembers.value.findIndex(m => m.id === row.id)
      if (index !== -1) {
        allMembers.value.splice(index, 1)
        ElMessage.success('删除成功')
      }
    })
    .catch(() => {})
}

const submitAdd = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid) => {
    if (valid) {
      const nameList = addForm.names.split(/[\n,，\s]+/).filter(n => n.trim())
      if (nameList.length === 0) {
        ElMessage.warning('请输入有效的人员姓名')
        return
      }

      const team = teams.value.find(t => t.id === addForm.teamId)
      if (!team) return

      let count = 0
      nameList.forEach(name => {
        const newId = allMembers.value.length + 1 + count
        const newMember: Member = {
          id: newId,
          name: name.trim(),
          employeeId: `E${String(newId).padStart(3, '0')}`, // 模拟工号
          teamId: team.id,
          teamName: team.name
        }
        allMembers.value.push(newMember)
        count++
      })

      ElMessage.success(`成功添加 ${count} 名人员到 ${team.name}`)
      addForm.names = '' // 清空输入
      // 如果当前不在该班组 Tab，自动切换过去查看
      activeTeam.value = addForm.teamId
    }
  })
}

const openAddDialog = () => {
  dialogForm.teamId = activeTeam.value
  dialogForm.name = ''
  dialogVisible.value = true
}

const submitDialogAdd = () => {
  if (!dialogForm.name) {
    ElMessage.warning('请输入姓名')
    return
  }
  const team = teams.value.find(t => t.id === dialogForm.teamId)
  if (!team) return

  const newId = allMembers.value.length + 1
  const newMember: Member = {
    id: newId,
    name: dialogForm.name,
    employeeId: `E${String(newId).padStart(3, '0')}`,
    teamId: team.id,
    teamName: team.name
  }
  allMembers.value.push(newMember)
  ElMessage.success('添加成功')
  dialogVisible.value = false
}

// 初始化
onMounted(() => {
  addForm.teamId = activeTeam.value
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
