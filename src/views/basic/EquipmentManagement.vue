<template>
  <div class="equipment-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">设备机台管理</div>
        <el-button type="primary" @click="handleAdd">新增设备</el-button>
      </div>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="设备名称">
                <el-input v-model="searchForm.name" placeholder="请输入名称" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="设备类别">
                <el-select v-model="searchForm.category" placeholder="请选择类别" clearable>
                  <el-option label="研磨机" value="研磨机" />
                  <el-option label="抛光机" value="抛光机" />
                  <el-option label="清洗机" value="清洗机" />
                  <el-option label="检测仪" value="检测仪" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item>
                <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <!-- 设备表格 -->
      <el-table :data="tableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="equipment_code" label="设备编码" width="150" sortable />
        <el-table-column prop="equipment_name" label="设备名称" min-width="180" sortable />
        <el-table-column prop="category" label="类别" width="120" />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="scope">
            <el-tag :type="getStatusType(scope.row.status)">
              {{ getStatusLabel(scope.row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="location" label="位置" width="150" />
        <el-table-column prop="remark" label="备注" show-overflow-tooltip />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增设备' : '编辑设备'"
      width="600px"
    >
      <el-form
        ref="equipmentFormRef"
        :model="equipmentForm"
        :rules="rules"
        label-width="120px"
        class="bold-form"
      >
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="设备名称" prop="equipment_name">
              <el-input v-model="equipmentForm.equipment_name" placeholder="请输入设备名称" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="设备编码" prop="equipment_code">
              <el-input v-model="equipmentForm.equipment_code" placeholder="请输入设备编码" :disabled="dialogType === 'edit'" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="设备类别" prop="category">
              <el-select v-model="equipmentForm.category" placeholder="选择类别" style="width: 100%">
                <el-option label="研磨机" value="研磨机" />
                <el-option label="抛光机" value="抛光机" />
                <el-option label="清洗机" value="清洗机" />
                <el-option label="检测仪" value="检测仪" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="运行状态" prop="status">
              <el-select v-model="equipmentForm.status" placeholder="选择状态" style="width: 100%">
                <el-option label="空闲 (Idle)" value="idle" />
                <el-option label="运行中 (Running)" value="running" />
                <el-option label="维护中 (Maintenance)" value="maintenance" />
                <el-option label="故障 (Fault)" value="fault" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="存放位置" prop="location">
              <el-input v-model="equipmentForm.location" placeholder="请输入存放位置" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="equipmentForm.remark" type="textarea" :rows="2" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm(equipmentFormRef)">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getEquipmentList, createEquipment, updateEquipment, deleteEquipment } from '@/api/equipment'

const searchForm = reactive({
  name: '',
  category: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const equipmentFormRef = ref<FormInstance>()

const equipmentForm = reactive({
  id: 0,
  equipment_name: '',
  equipment_code: '',
  category: '',
  status: 'idle',
  location: '',
  remark: ''
})

const rules = reactive<FormRules>({
  equipment_name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  equipment_code: [{ required: true, message: '请输入设备编码', trigger: 'blur' }],
  category: [{ required: true, message: '请选择类别', trigger: 'change' }]
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getEquipmentList({
      name: searchForm.name,
      category: searchForm.category
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = tableData.value.length
    }
  } catch (error: any) {
    ElMessage.error('获取列表失败: ' + error.message)
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const handleAdd = () => {
  dialogType.value = 'add'
  Object.assign(equipmentForm, {
    id: 0,
    equipment_name: '',
    equipment_code: '',
    category: '',
    status: 'idle',
    location: '',
    remark: ''
  })
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogType.value = 'edit'
  Object.assign(equipmentForm, row)
  dialogVisible.value = true
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm(`确定要删除设备 "${row.equipment_name}" 吗？`, '警告', {
    type: 'warning'
  }).then(async () => {
    try {
      const res = await deleteEquipment(row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        fetchList()
      }
    } catch (error: any) {
      ElMessage.error('删除失败: ' + error.message)
    }
  })
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        if (dialogType.value === 'add') {
          const res = await createEquipment(equipmentForm)
          if (res.code === 200) {
            ElMessage.success('新增成功')
            dialogVisible.value = false
            fetchList()
          }
        } else {
          const res = await updateEquipment(equipmentForm.id, equipmentForm)
          if (res.code === 200) {
            ElMessage.success('修改成功')
            dialogVisible.value = false
            fetchList()
          }
        }
      } catch (error: any) {
        ElMessage.error('保存失败: ' + error.message)
      } finally {
        loading.value = false
      }
    }
  })
}

const getStatusType = (status: string) => {
  const types: any = {
    idle: 'success',
    running: 'primary',
    maintenance: 'warning',
    fault: 'danger'
  }
  return types[status] || 'info'
}

const getStatusLabel = (status: string) => {
  const labels: any = {
    idle: '空闲',
    running: '运行中',
    maintenance: '维护中',
    fault: '故障'
  }
  return labels[status] || status
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.equipment-management-container {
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
}
.search-bar {
  background-color: #f5f7fa;
  padding: 20px;
  border-radius: 4px;
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-form-item__label) {
  font-size: 16px !important;
  font-weight: bold !important;
}
</style>
