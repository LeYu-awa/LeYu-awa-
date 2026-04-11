<template>
  <div class="supplier-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">供应商管理</div>
        <el-button type="primary" @click="handleAdd">新增供应商</el-button>
      </div>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="供应商名称">
                <el-input v-model="searchForm.name" placeholder="请输入名称" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="供应商编码">
                <el-input v-model="searchForm.code" placeholder="请输入编码" clearable />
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

      <!-- 供应商表格 -->
      <el-table :data="tableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="supplier_code" label="供应商编码" width="150" sortable />
        <el-table-column prop="supplier_name" label="供应商名称" min-width="180" sortable />
        <el-table-column prop="contact_person" label="联系人" width="120" />
        <el-table-column prop="contact_phone" label="联系电话" width="150" />
        <el-table-column prop="remark" label="备注" show-overflow-tooltip />
        <el-table-column prop="is_enabled" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.is_enabled ? 'success' : 'info'">
              {{ scope.row.is_enabled ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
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
      :title="dialogType === 'add' ? '新增供应商' : '编辑供应商'"
      width="600px"
    >
      <el-form
        ref="supplierFormRef"
        :model="supplierForm"
        :rules="rules"
        label-width="120px"
        class="bold-form"
      >
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="供应商名称" prop="supplier_name">
              <el-input v-model="supplierForm.supplier_name" placeholder="请输入供应商名称" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="供应商编码" prop="supplier_code">
              <el-input v-model="supplierForm.supplier_code" placeholder="请输入供应商编码" :disabled="dialogType === 'edit'" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系人" prop="contact_person">
              <el-input v-model="supplierForm.contact_person" placeholder="请输入联系人" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话" prop="contact_phone">
              <el-input v-model="supplierForm.contact_phone" placeholder="请输入联系电话" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="是否启用">
              <el-switch v-model="supplierForm.is_enabled" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="supplierForm.remark" type="textarea" :rows="3" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm(supplierFormRef)">确认</el-button>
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
import { getSupplierList, createSupplier, updateSupplier, deleteSupplier } from '@/api/supplier'

const searchForm = reactive({
  name: '',
  code: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const supplierFormRef = ref<FormInstance>()

const supplierForm = reactive({
  id: 0,
  supplier_name: '',
  supplier_code: '',
  contact_person: '',
  contact_phone: '',
  remark: '',
  is_enabled: true
})

const rules = reactive<FormRules>({
  supplier_name: [{ required: true, message: '请输入供应商名称', trigger: 'blur' }],
  supplier_code: [{ required: true, message: '请输入供应商编码', trigger: 'blur' }]
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getSupplierList({
      name: searchForm.name,
      code: searchForm.code
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = tableData.value.length
    }
  } catch (error: any) {
    ElMessage.error('获取列表失败: ' + (error.message || '未知错误'))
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
  supplierForm.id = 0
  supplierForm.supplier_name = ''
  supplierForm.supplier_code = ''
  supplierForm.contact_person = ''
  supplierForm.contact_phone = ''
  supplierForm.remark = ''
  supplierForm.is_enabled = true
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogType.value = 'edit'
  supplierForm.id = row.id
  supplierForm.supplier_name = row.supplier_name
  supplierForm.supplier_code = row.supplier_code
  supplierForm.contact_person = row.contact_person
  supplierForm.contact_phone = row.contact_phone
  supplierForm.remark = row.remark
  supplierForm.is_enabled = row.is_enabled
  dialogVisible.value = true
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm(`确定要删除供应商 "${row.supplier_name}" 吗？`, '警告', {
    type: 'warning'
  }).then(async () => {
    try {
      const res = await deleteSupplier(row.id)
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
          const res = await createSupplier(supplierForm)
          if (res.code === 200) {
            ElMessage.success('新增成功')
            dialogVisible.value = false
            fetchList()
          }
        } else {
          const res = await updateSupplier(supplierForm.id, supplierForm)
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

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.supplier-management-container {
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

/* 统一字体偏好 */
:deep(.el-form-item__label) {
  font-size: 16px !important;
  font-weight: bold !important;
}
</style>
