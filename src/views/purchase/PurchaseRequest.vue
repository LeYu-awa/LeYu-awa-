<template>
  <div class="purchase-request-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">采购申请管理</div>
        <el-button type="primary" @click="handleAdd">新增申请</el-button>
      </div>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="申请单号">
                <el-input v-model="searchForm.request_no" placeholder="请输入单号" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="申请部门">
                <el-input v-model="searchForm.department" placeholder="请输入部门" clearable />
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

      <!-- 采购申请表格 -->
      <el-table :data="tableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="request_no" label="申请单号" width="180" sortable />
        <el-table-column prop="department" label="申请部门" width="150" />
        <el-table-column prop="request_date" label="申请日期" width="180">
          <template #default="scope">
            {{ formatDate(scope.row.request_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="request_status" label="状态" width="120">
          <template #default="scope">
            <el-tag :type="getStatusType(scope.row.request_status)">
              {{ getStatusLabel(scope.row.request_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" show-overflow-tooltip />
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="scope">
            <div class="operation-buttons">
              <el-button size="small" @click="handleView(scope.row)">查看</el-button>
              <el-button 
                size="small" 
                type="success" 
                v-if="scope.row.request_status === 'pending'"
                @click="handleApprove(scope.row)"
              >通过</el-button>
              <el-button 
                size="small" 
                type="warning" 
                v-if="scope.row.request_status === 'pending'"
                @click="handleReject(scope.row)"
              >拒绝</el-button>
              <el-button 
                size="small" 
                type="danger" 
                v-if="scope.row.request_status === 'pending'"
                @click="handleDelete(scope.row)"
              >删除</el-button>
            </div>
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

    <!-- 新增/查看详情弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增采购申请' : '采购申请详情'"
      width="800px"
    >
      <el-form
        ref="requestFormRef"
        :model="requestForm"
        :rules="rules"
        label-width="120px"
        class="bold-form"
        :disabled="dialogType === 'view'"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="申请部门" prop="department">
              <el-input v-model="requestForm.department" placeholder="请输入申请部门" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="申请日期" prop="request_date">
              <el-date-picker
                v-model="requestForm.request_date"
                type="date"
                placeholder="选择日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="requestForm.remark" type="textarea" :rows="2" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">采购明细</el-divider>
        
        <el-table :data="requestForm.items" border style="width: 100%">
          <el-table-column prop="material_name" label="物料名称">
            <template #default="scope">
              <el-input v-model="scope.row.material_name" placeholder="物料名称" />
            </template>
          </el-table-column>
          <el-table-column prop="specification" label="规格型号">
            <template #default="scope">
              <el-input v-model="scope.row.specification" placeholder="规格型号" />
            </template>
          </el-table-column>
          <el-table-column prop="quantity" label="数量" width="120">
            <template #default="scope">
              <el-input-number v-model="scope.row.quantity" :min="1" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column prop="unit" label="单位" width="100">
            <template #default="scope">
              <el-input v-model="scope.row.unit" placeholder="单位" />
            </template>
          </el-table-column>
          <el-table-column prop="delivery_date" label="交付日期" width="180">
            <template #default="scope">
              <el-date-picker
                v-model="scope.row.delivery_date"
                type="date"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
                placeholder="选择日期"
                style="width: 100%"
              />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" v-if="dialogType !== 'view'">
            <template #default="scope">
              <el-button type="danger" link @click="removeItem(scope.$index)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div style="margin-top: 10px" v-if="dialogType !== 'view'">
          <el-button type="primary" plain @click="addItem">添加明细</el-button>
        </div>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">关闭</el-button>
          <el-button type="primary" v-if="dialogType !== 'view'" @click="submitForm(requestFormRef)">提交申请</el-button>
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
import { 
  getPurchaseRequestList, 
  getPurchaseRequestDetail, 
  createPurchaseRequest, 
  deletePurchaseRequest,
  approvePurchaseRequest,
  rejectPurchaseRequest
} from '@/api/purchaseRequest'
import dayjs from 'dayjs'

const searchForm = reactive({
  request_no: '',
  department: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref([])
const loading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'view'>('add')
const requestFormRef = ref<FormInstance>()

const requestForm = reactive({
  department: '',
  request_date: new Date(),
  remark: '',
  items: [
    { material_name: '', specification: '', quantity: 1, unit: 'pcs', delivery_date: '' }
  ]
})

const rules = reactive<FormRules>({
  department: [{ required: true, message: '请输入申请部门', trigger: 'blur' }],
  request_date: [{ required: true, message: '请选择申请日期', trigger: 'change' }]
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getPurchaseRequestList({
      request_no: searchForm.request_no,
      department: searchForm.department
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
  requestForm.department = ''
  requestForm.request_date = new Date()
  requestForm.remark = ''
  requestForm.items = [{ material_name: '', specification: '', quantity: 1, unit: 'pcs', delivery_date: '' }]
  dialogVisible.value = true
}

const handleView = async (row: any) => {
  dialogType.value = 'view'
  try {
    const res = await getPurchaseRequestDetail(row.request_id)
    if (res.code === 200) {
      Object.assign(requestForm, {
        ...res.data,
        request_date: res.data.request_date ? dayjs(res.data.request_date).toDate() : new Date(),
        items: (res.data.items || []).map((item: any) => ({
          ...item,
          delivery_date: item.delivery_date ? dayjs(item.delivery_date).format('YYYY-MM-DD') : ''
        }))
      })
      dialogVisible.value = true
    }
  } catch (error: any) {
    ElMessage.error('获取详情失败: ' + error.message)
  }
}

const handleApprove = (row: any) => {
  ElMessageBox.confirm('确定批准该采购申请吗？', '提示', { type: 'success' }).then(async () => {
    try {
      const res = await approvePurchaseRequest(row.request_id)
      if (res.code === 200) {
        ElMessage.success('已批准')
        fetchList()
      }
    } catch (error: any) {
      ElMessage.error('操作失败: ' + error.message)
    }
  })
}

const handleReject = (row: any) => {
  ElMessageBox.confirm('确定拒绝该采购申请吗？', '提示', { type: 'warning' }).then(async () => {
    try {
      const res = await rejectPurchaseRequest(row.request_id)
      if (res.code === 200) {
        ElMessage.success('已拒绝')
        fetchList()
      }
    } catch (error: any) {
      ElMessage.error('操作失败: ' + error.message)
    }
  })
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm('确定删除该采购申请吗？', '警告', { type: 'warning' }).then(async () => {
    try {
      const res = await deletePurchaseRequest(row.request_id)
      if (res.code === 200) {
        ElMessage.success('已删除')
        fetchList()
      }
    } catch (error: any) {
      ElMessage.error('删除失败: ' + error.message)
    }
  })
}

const addItem = () => {
  requestForm.items.push({ material_name: '', specification: '', quantity: 1, unit: 'pcs', delivery_date: '' })
}

const removeItem = (index: number) => {
  requestForm.items.splice(index, 1)
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      if (requestForm.items.length === 0) {
        ElMessage.warning('请至少添加一个明细项')
        return
      }
      loading.value = true
      try {
        // 格式化日期数据
        const submitData = {
          department: requestForm.department,
          request_date: dayjs(requestForm.request_date).format('YYYY-MM-DD'),
          remark: requestForm.remark,
          items: requestForm.items.map(item => ({
            material_name: item.material_name,
            specification: item.specification,
            quantity: item.quantity,
            unit: item.unit,
            delivery_date: item.delivery_date
          }))
        }
        
        const res = await createPurchaseRequest(submitData)
        if (res.code === 200) {
          ElMessage.success('提交成功')
          dialogVisible.value = false
          fetchList()
        }
      } catch (error: any) {
        ElMessage.error('提交失败: ' + error.message)
      } finally {
        loading.value = false
      }
    }
  })
}

const formatDate = (date: any) => {
  return date ? dayjs(date).format('YYYY-MM-DD HH:mm') : '-'
}

const getStatusType = (status: string) => {
  const types: any = {
    pending: 'warning',
    approved: 'success',
    rejected: 'danger'
  }
  return types[status] || 'info'
}

const getStatusLabel = (status: string) => {
  const labels: any = {
    pending: '待审核',
    approved: '已通过',
    rejected: '已拒绝'
  }
  return labels[status] || status
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.purchase-request-container {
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
.operation-buttons {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: nowrap;
}
.operation-buttons :deep(.el-button) {
  margin-left: 0;
}
.batch-list-wrapper {
  border: 1px solid rgba(80, 121, 158, 0.12);
  padding: 12px;
  border-radius: 8px;
  background: #fafbfc;
}
</style>
