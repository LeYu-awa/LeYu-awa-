<template>
  <div class="purchase-request-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">采购申请管理</div>
        <el-button type="primary" @click="handleAdd">新增申请</el-button>
      </div>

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

      <el-table :data="pagedTableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="request_no" label="申请单号" width="180" sortable />
        <el-table-column prop="purchase_name" label="采购名称" width="180" show-overflow-tooltip />
        <el-table-column prop="purchase_detail" label="采购明细" min-width="220" show-overflow-tooltip />
        <el-table-column prop="department" label="申请部门" width="150" />
        <el-table-column prop="request_date" label="申请日期" width="180">
          <template #default="{ row }">
            {{ formatDate(row.request_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="request_status" label="状态" width="120">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.request_status)">
              {{ getStatusLabel(row.request_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="220" show-overflow-tooltip />
        <el-table-column label="操作" width="320" fixed="right">
          <template #default="{ row }">
            <div class="operation-buttons">
              <el-button size="small" @click="handleView(row)">查看</el-button>
              <el-button
                v-if="row.request_status === 'pending'"
                size="small"
                type="success"
                @click="handleApprove(row)"
              >
                通过
              </el-button>
              <el-button
                v-if="row.request_status === 'pending'"
                size="small"
                type="warning"
                @click="handleReject(row)"
              >
                拒绝
              </el-button>
              <el-button
                v-if="row.request_status === 'pending'"
                size="small"
                type="danger"
                @click="handleDelete(row)"
              >
                删除
              </el-button>
            </div>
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
      :title="dialogType === 'add' ? '新增采购申请' : '采购申请详情'"
      width="980px"
    >
      <el-form
        ref="requestFormRef"
        :model="requestForm"
        :rules="rules"
        label-width="100px"
        :disabled="dialogType === 'view'"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="采购名称" prop="purchase_name">
              <el-input v-model="requestForm.purchase_name" placeholder="请输入采购名称" />
            </el-form-item>
          </el-col>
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
          <el-col :span="12">
            <el-form-item label="采购明细" prop="purchase_detail">
              <el-input
                v-model="requestForm.purchase_detail"
                type="textarea"
                :rows="2"
                placeholder="请输入采购明细"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="requestForm.remark" type="textarea" :rows="2" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">采购明细项</el-divider>

        <el-table :data="requestForm.items" border style="width: 100%">
          <el-table-column prop="material_name" label="物料名称" min-width="180">
            <template #default="{ row }">
              <el-input v-model="row.material_name" placeholder="物料名称" />
            </template>
          </el-table-column>
          <el-table-column prop="specification" label="规格型号" min-width="160">
            <template #default="{ row }">
              <el-input v-model="row.specification" placeholder="规格型号" />
            </template>
          </el-table-column>
          <el-table-column prop="quantity" label="数量" width="120">
            <template #default="{ row }">
              <el-input-number v-model="row.quantity" :min="1" style="width: 100%" />
            </template>
          </el-table-column>
          <el-table-column prop="unit" label="单位" width="100">
            <template #default="{ row }">
              <el-input v-model="row.unit" placeholder="单位" />
            </template>
          </el-table-column>
          <el-table-column prop="delivery_date" label="交付日期" width="180">
            <template #default="{ row }">
              <el-date-picker
                v-model="row.delivery_date"
                type="date"
                format="YYYY-MM-DD"
                value-format="YYYY-MM-DD"
                placeholder="选择日期"
                style="width: 100%"
              />
            </template>
          </el-table-column>
          <el-table-column label="操作" width="80" v-if="dialogType !== 'view'">
            <template #default="{ $index }">
              <el-button type="danger" link @click="removeItem($index)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <div v-if="dialogType !== 'view'" class="add-item-action">
          <el-button type="primary" plain @click="addItem">添加明细</el-button>
        </div>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">关闭</el-button>
          <el-button v-if="dialogType !== 'view'" type="primary" @click="submitForm(requestFormRef)">
            提交申请
          </el-button>
        </span>
      </template>
    </el-dialog>

    <el-dialog v-model="reviewDialogVisible" :title="reviewDialogTitle" width="620px">
      <el-descriptions :column="1" border class="review-descriptions">
        <el-descriptions-item label="申请单号">{{ reviewingRequest?.request_no || '-' }}</el-descriptions-item>
        <el-descriptions-item label="采购名称">{{ reviewingRequest?.purchase_name || '-' }}</el-descriptions-item>
        <el-descriptions-item label="采购明细">{{ reviewingRequest?.purchase_detail || '-' }}</el-descriptions-item>
      </el-descriptions>
      <el-form label-width="100px" class="review-form">
        <el-form-item v-if="reviewForm.action === 'reject'" label="处理选项">
          <el-radio-group v-model="reviewForm.result">
            <el-radio label="adjust_pass">调整通过</el-radio>
            <el-radio label="not_pass">不通过</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="审核备注">
          <el-input
            v-model="reviewForm.remark"
            type="textarea"
            :rows="4"
            placeholder="请输入需要导入备注的审核内容"
            maxlength="300"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="reviewDialogVisible = false">取消</el-button>
          <el-button :type="reviewForm.action === 'approve' ? 'success' : 'warning'" :loading="reviewing" @click="submitReview">
            {{ reviewForm.action === 'approve' ? '确认通过' : '确认提交' }}
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import dayjs from 'dayjs'

import {
  approvePurchaseRequest,
  createPurchaseRequest,
  deletePurchaseRequest,
  getPurchaseRequestDetail,
  getPurchaseRequestList,
  rejectPurchaseRequest
} from '@/api/purchaseRequest'

type DialogType = 'add' | 'view'

type RequestItem = {
  material_name: string
  specification: string
  quantity: number
  unit: string
  delivery_date: string
}

const createEmptyItem = (): RequestItem => ({
  material_name: '',
  specification: '',
  quantity: 1,
  unit: 'pcs',
  delivery_date: ''
})

const searchForm = reactive({
  request_no: '',
  department: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const loading = ref(false)

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return tableData.value.slice(start, start + pageSize.value)
})

const dialogVisible = ref(false)
const dialogType = ref<DialogType>('add')
const requestFormRef = ref<FormInstance>()

const requestForm = reactive({
  purchase_name: '',
  purchase_detail: '',
  department: '',
  request_date: new Date(),
  remark: '',
  items: [createEmptyItem()]
})

const reviewDialogVisible = ref(false)
const reviewing = ref(false)
const reviewingRequest = ref<any>()
const reviewForm = reactive({
  action: 'approve' as 'approve' | 'reject',
  result: 'adjust_pass',
  remark: ''
})

const reviewDialogTitle = computed(() => (reviewForm.action === 'approve' ? '通过采购申请' : '审核采购申请'))

const rules = reactive<FormRules>({
  purchase_name: [{ required: true, message: '请输入采购名称', trigger: 'blur' }],
  department: [{ required: true, message: '请输入申请部门', trigger: 'blur' }],
  request_date: [{ required: true, message: '请选择申请日期', trigger: 'change' }]
})

const resetRequestForm = () => {
  requestForm.purchase_name = ''
  requestForm.purchase_detail = ''
  requestForm.department = ''
  requestForm.request_date = new Date()
  requestForm.remark = ''
  requestForm.items = [createEmptyItem()]
}

const normalizeItem = (item: any): RequestItem => ({
  material_name: String(item.material_name || '').trim(),
  specification: String(item.specification || '').trim(),
  quantity: Number(item.quantity || 0),
  unit: String(item.unit || '').trim(),
  delivery_date: item.delivery_date ? dayjs(item.delivery_date).format('YYYY-MM-DD') : ''
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getPurchaseRequestList({
      request_no: searchForm.request_no,
      department: searchForm.department
    })
    if (res.code === 200) {
      tableData.value = Array.isArray(res.data) ? res.data : []
      total.value = tableData.value.length
    }
  } catch (error: any) {
    ElMessage.error(`获取列表失败: ${error.message}`)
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
  resetRequestForm()
  dialogVisible.value = true
}

const handleView = async (row: any) => {
  dialogType.value = 'view'
  try {
    const res = await getPurchaseRequestDetail(row.request_id)
    if (res.code === 200) {
      Object.assign(requestForm, {
        purchase_name: res.data.purchase_name || '',
        purchase_detail: res.data.purchase_detail || '',
        department: res.data.department || '',
        request_date: res.data.request_date ? dayjs(res.data.request_date).toDate() : new Date(),
        remark: res.data.remark || '',
        items: Array.isArray(res.data.items) && res.data.items.length > 0
          ? res.data.items.map((item: any) => normalizeItem(item))
          : [createEmptyItem()]
      })
      dialogVisible.value = true
    }
  } catch (error: any) {
    ElMessage.error(`获取详情失败: ${error.message}`)
  }
}

const openReviewDialog = (row: any, action: 'approve' | 'reject') => {
  reviewingRequest.value = row
  reviewForm.action = action
  reviewForm.result = 'adjust_pass'
  reviewForm.remark = ''
  reviewDialogVisible.value = true
}

const handleApprove = (row: any) => {
  openReviewDialog(row, 'approve')
}

const handleReject = (row: any) => {
  openReviewDialog(row, 'reject')
}

const submitReview = async () => {
  const requestId = Number(reviewingRequest.value?.request_id || 0)
  if (!requestId) return

  reviewing.value = true
  try {
    const payload = {
      result: reviewForm.result,
      remark: reviewForm.remark.trim()
    }
    const res = reviewForm.action === 'approve'
      ? await approvePurchaseRequest(requestId, { remark: payload.remark })
      : await rejectPurchaseRequest(requestId, payload)
    if (res.code === 200) {
      ElMessage.success(reviewForm.action === 'approve' ? '已通过' : '已提交审核结果')
      reviewDialogVisible.value = false
      fetchList()
    }
  } catch (error: any) {
    ElMessage.error(`操作失败: ${error.message}`)
  } finally {
    reviewing.value = false
  }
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
      ElMessage.error(`删除失败: ${error.message}`)
    }
  })
}

const addItem = () => {
  requestForm.items.push(createEmptyItem())
}

const removeItem = (index: number) => {
  requestForm.items.splice(index, 1)
}

const validateItems = () => {
  if (requestForm.items.length === 0) {
    ElMessage.warning('请至少添加一个明细项')
    return false
  }

  const hasInvalidItem = requestForm.items.some(item => !item.material_name.trim() || !item.unit.trim() || Number(item.quantity) <= 0)
  if (hasInvalidItem) {
    ElMessage.warning('请完善采购明细中的物料名称、数量和单位')
    return false
  }

  return true
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return

  await formEl.validate(async valid => {
    if (!valid || !validateItems()) return

    loading.value = true
    try {
      const submitData = {
        purchase_name: requestForm.purchase_name.trim(),
        purchase_detail: requestForm.purchase_detail.trim(),
        department: requestForm.department.trim(),
        request_date: dayjs(requestForm.request_date).format('YYYY-MM-DD'),
        remark: requestForm.remark.trim(),
        items: requestForm.items.map(item => ({
          material_name: item.material_name.trim(),
          specification: item.specification.trim(),
          quantity: item.quantity,
          unit: item.unit.trim(),
          delivery_date: item.delivery_date || undefined
        }))
      }

      const res = await createPurchaseRequest(submitData)
      if (res.code === 200) {
        ElMessage.success('提交成功')
        dialogVisible.value = false
        fetchList()
      }
    } catch (error: any) {
      ElMessage.error(`提交失败: ${error.message}`)
    } finally {
      loading.value = false
    }
  })
}

const formatDate = (date: any) => (date ? dayjs(date).format('YYYY-MM-DD HH:mm') : '-')

const getStatusType = (status: string): 'info' | 'success' | 'warning' | 'danger' => {
  const types: Record<string, 'success' | 'warning' | 'danger'> = {
    pending: 'warning',
    approved: 'success',
    rejected: 'danger'
  }
  return types[status] || 'info'
}

const getStatusLabel = (status: string) => {
  const labels: Record<string, string> = {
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

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.search-bar {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-top: 20px;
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

.add-item-action {
  margin-top: 10px;
}

.review-descriptions {
  margin-bottom: 18px;
}

.review-descriptions :deep(.el-descriptions__label) {
  width: 100px;
  color: #1f2d3d;
  font-weight: 600;
}

.review-form {
  margin-top: 6px;
}
</style>
