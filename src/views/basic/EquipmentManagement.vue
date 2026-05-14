<template>
  <div class="equipment-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">设备机台管理</div>
        <el-button type="primary" @click="handleAdd">新增设备</el-button>
      </div>

      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="设备名称">
                <el-input v-model="searchForm.name" placeholder="请输入名称或编码" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="设备类别">
                <el-select
                  v-model="searchForm.category"
                  placeholder="全部类别"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option v-for="item in categoryOptions" :key="item" :label="item" :value="item" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="运行状态">
                <el-select v-model="searchForm.status" placeholder="全部状态" clearable style="width: 100%">
                  <el-option v-for="item in EQUIPMENT_STATUS_OPTIONS" :key="item.value" :label="item.label" :value="item.value" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item>
                <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-table :data="pagedTableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="equipment_code" label="设备编码" width="160" sortable />
        <el-table-column prop="equipment_name" label="设备名称" min-width="220" sortable />
        <el-table-column prop="category" label="类别" width="140" />
        <el-table-column prop="status" label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="equipmentStatusTagType(row.status)">
              {{ equipmentStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="location" label="位置" width="180" />
        <el-table-column prop="remark" label="备注" show-overflow-tooltip />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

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

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增设备' : '编辑设备'"
      width="640px"
      destroy-on-close
    >
      <el-form
        ref="equipmentFormRef"
        :model="equipmentForm"
        :rules="rules"
        label-width="120px"
        class="equipment-form"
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
              <el-select
                v-model="equipmentForm.category"
                placeholder="选择或输入类别"
                filterable
                allow-create
                default-first-option
                style="width: 100%"
              >
                <el-option v-for="item in categoryOptions" :key="item" :label="item" :value="item" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="运行状态" prop="status">
              <el-select v-model="equipmentForm.status" placeholder="选择状态" style="width: 100%">
                <el-option v-for="item in EQUIPMENT_STATUS_OPTIONS" :key="item.value" :label="item.label" :value="item.value" />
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
              <el-input v-model="equipmentForm.remark" type="textarea" :rows="3" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="submitForm(equipmentFormRef)">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { createEquipment, deleteEquipment, getEquipmentList, updateEquipment } from '@/api/equipment'
import {
  EQUIPMENT_STATUS_OPTIONS,
  equipmentStatusLabel,
  equipmentStatusTagType,
  normalizeEquipmentList,
  type EquipmentRecord,
  type EquipmentStatus
} from '@/utils/equipment'

type EquipmentFormModel = {
  id: number
  equipment_name: string
  equipment_code: string
  category: string
  status: EquipmentStatus
  location: string
  remark: string
}

const defaultCategories = ['切割机', '磨床', '抛光机', '清洗机', '检测仪', '包装机', '测试机']

const searchForm = reactive({
  name: '',
  category: '',
  status: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const equipmentFormRef = ref<FormInstance>()
const allTableData = ref<EquipmentRecord[]>([])

const equipmentForm = reactive<EquipmentFormModel>({
  id: 0,
  equipment_name: '',
  equipment_code: '',
  category: '',
  status: 'idle',
  location: '',
  remark: ''
})

const categoryOptions = computed(() => {
  const values = new Set<string>(defaultCategories)
  allTableData.value.forEach(item => {
    if (item.category) values.add(item.category)
  })
  if (searchForm.category) values.add(searchForm.category)
  if (equipmentForm.category) values.add(equipmentForm.category)
  return Array.from(values).filter(Boolean).sort((a, b) => a.localeCompare(b))
})

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return allTableData.value.slice(start, start + pageSize.value)
})

const rules = reactive<FormRules<EquipmentFormModel>>({
  equipment_name: [{ required: true, message: '请输入设备名称', trigger: 'blur' }],
  equipment_code: [{ required: true, message: '请输入设备编码', trigger: 'blur' }],
  category: [{ required: true, message: '请选择设备类别', trigger: 'change' }],
  status: [{ required: true, message: '请选择运行状态', trigger: 'change' }]
})

function resetEquipmentForm() {
  Object.assign(equipmentForm, {
    id: 0,
    equipment_name: '',
    equipment_code: '',
    category: '',
    status: 'idle',
    location: '',
    remark: ''
  })
}

function buildPayload() {
  return {
    equipment_name: equipmentForm.equipment_name.trim(),
    equipment_code: equipmentForm.equipment_code.trim(),
    category: equipmentForm.category.trim(),
    status: equipmentForm.status,
    location: equipmentForm.location.trim(),
    remark: equipmentForm.remark.trim()
  }
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getEquipmentList({
      name: searchForm.name.trim(),
      category: searchForm.category.trim(),
      status: searchForm.status.trim()
    })
    if (res.code === 200) {
      allTableData.value = normalizeEquipmentList(res.data)
      total.value = allTableData.value.length
      if ((currentPage.value - 1) * pageSize.value >= total.value && currentPage.value > 1) {
        currentPage.value = Math.max(1, Math.ceil(total.value / pageSize.value))
      }
      return
    }
    ElMessage.error(res.message || '获取设备列表失败')
  } catch (error: any) {
    ElMessage.error(error.message || '获取设备列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  currentPage.value = 1
  fetchList()
}

function handleSizeChange(value: number) {
  pageSize.value = value
}

function handleCurrentChange(value: number) {
  currentPage.value = value
}

function handleAdd() {
  dialogType.value = 'add'
  resetEquipmentForm()
  dialogVisible.value = true
}

function handleEdit(row: EquipmentRecord) {
  dialogType.value = 'edit'
  Object.assign(equipmentForm, {
    id: row.id,
    equipment_name: row.equipment_name,
    equipment_code: row.equipment_code,
    category: row.category,
    status: (row.status as EquipmentStatus) || 'idle',
    location: row.location,
    remark: row.remark
  })
  dialogVisible.value = true
}

function handleDelete(row: EquipmentRecord) {
  ElMessageBox.confirm(`确定要删除设备“${row.equipment_name || row.equipment_code}”吗？`, '提示', {
    type: 'warning'
  }).then(async () => {
    try {
      const res = await deleteEquipment(row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        await fetchList()
        return
      }
      ElMessage.error(res.message || '删除失败')
    } catch (error: any) {
      ElMessage.error(error.message || '删除失败')
    }
  })
}

async function submitForm(formEl?: FormInstance) {
  if (!formEl) return

  const valid = await formEl.validate().catch(() => false)
  if (!valid) {
    return
  }

  submitLoading.value = true
  try {
    const payload = buildPayload()
    const res =
      dialogType.value === 'add'
        ? await createEquipment(payload)
        : await updateEquipment(equipmentForm.id, payload)

    if (res.code === 200) {
      ElMessage.success(dialogType.value === 'add' ? '新增成功' : '保存成功')
      dialogVisible.value = false
      await fetchList()
      return
    }
    ElMessageBox.alert(res.message || '保存失败', '保存失败', {
      type: 'error',
      confirmButtonText: '我知道了'
    })
  } catch (error: any) {
    const message = error.response?.data?.message || error.message || '保存失败'
    ElMessageBox.alert(message, '保存失败', {
      type: 'error',
      confirmButtonText: '我知道了'
    })
  } finally {
    submitLoading.value = false
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.equipment-management-container {
  padding: 20px;
}

.search-bar {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-bottom: 20px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
