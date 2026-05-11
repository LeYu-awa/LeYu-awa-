<template>
  <div class="contract-review-list-container">
    <el-card class="list-card" v-loading="loading">
      <div class="page-title-container">
        <div>
          <div class="page-title">合同评审列表</div>
          <div class="page-subtitle">管理合同评审状态、审批结果和生产下达</div>
        </div>
        <el-button type="primary" @click="handleCreate">新增合同评审</el-button>
      </div>

      <div class="search-area">
        <el-form :inline="true" :model="searchForm" class="demo-form-inline">
          <el-form-item label="采购单号">
            <el-input v-model="searchForm.purchaseOrderNo" placeholder="请输入采购单号" clearable />
          </el-form-item>
          <el-form-item label="客户名称">
            <el-input v-model="searchForm.customerName" placeholder="请输入客户名称" clearable />
          </el-form-item>
          <el-form-item label="评审状态">
            <el-select v-model="searchForm.reviewStatus" placeholder="请选择" clearable style="width: 130px">
              <el-option label="草稿" value="draft" />
              <el-option label="评审中" value="reviewing" />
              <el-option label="已通过" value="approved" />
              <el-option label="已驳回" value="rejected" />
              <el-option label="已下达" value="issued" />
            </el-select>
          </el-form-item>
          <el-form-item label="审批状态">
            <el-select v-model="searchForm.approvalStatus" placeholder="请选择" clearable style="width: 130px">
              <el-option label="待审批" value="pending" />
              <el-option label="审批通过" value="approved" />
              <el-option label="审批驳回" value="rejected" />
              <el-option label="有条件通过" value="conditional" />
            </el-select>
          </el-form-item>
          <el-form-item label="下达状态">
            <el-select v-model="searchForm.issueStatus" placeholder="请选择" clearable style="width: 130px">
              <el-option label="未下达" value="not_issued" />
              <el-option label="已下达" value="issued" />
              <el-option label="已取消" value="cancelled" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-table
        :data="pagedData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="reviewNo" label="评审单号" width="160" fixed />
        <el-table-column prop="reviewStatus" label="评审状态" width="110">
          <template #default="scope">
            <el-tag :type="getReviewStatusType(scope.row.reviewStatus)">{{ getReviewStatusText(scope.row.reviewStatus) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="approvalStatus" label="审批状态" width="120">
          <template #default="scope">
            <el-tag :type="getApprovalStatusType(scope.row.approvalStatus)">{{ getApprovalStatusText(scope.row.approvalStatus) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="issueStatus" label="下达状态" width="110">
          <template #default="scope">
            <el-tag :type="scope.row.isIssued ? 'primary' : 'info'">{{ scope.row.isIssued ? '已下达' : '未下达' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="customerName" label="客户名称" width="150" />
        <el-table-column prop="purchaseOrderNo" label="采购单号" width="150" />
        <el-table-column prop="productName" label="产品名称" width="150" />
        <el-table-column prop="productSpec" label="产品规格" width="150" />
        <el-table-column prop="quantity" label="数量" width="90" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="deliveryDate" label="交期" width="120" />
        <el-table-column prop="productionConclusion" label="生产结论" width="110">
          <template #default="scope">{{ getConclusionText(scope.row.productionConclusion) }}</template>
        </el-table-column>
        <el-table-column prop="techConclusion" label="技术结论" width="110">
          <template #default="scope">{{ getConclusionText(scope.row.techConclusion) }}</template>
        </el-table-column>
        <el-table-column prop="qualityConclusion" label="品质结论" width="110">
          <template #default="scope">{{ getConclusionText(scope.row.qualityConclusion) }}</template>
        </el-table-column>
        <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" :disabled="scope.row.isIssued" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button type="primary" link size="small" @click="handleView(scope.row)">查看</el-button>
            <el-button type="success" link size="small" :disabled="scope.row.isIssued" @click="openApproval(scope.row)">审批</el-button>
            <el-button type="warning" link size="small" :disabled="!scope.row.isApproved || scope.row.isIssued" @click="openIssue(scope.row)">下达</el-button>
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

    <el-dialog v-model="approvalDialogVisible" title="合同评审审批" width="520px">
      <el-form :model="approvalForm" label-width="100px">
        <el-form-item label="审批结论">
          <el-select v-model="approvalForm.approvalStatus" style="width: 100%">
            <el-option label="审批通过" value="approved" />
            <el-option label="有条件通过" value="conditional" />
            <el-option label="审批驳回" value="rejected" />
          </el-select>
        </el-form-item>
        <el-form-item label="审批人">
          <el-input v-model="approvalForm.approvalUser" placeholder="请输入审批人" />
        </el-form-item>
        <el-form-item label="审批意见">
          <el-input v-model="approvalForm.approvalComment" type="textarea" :rows="3" placeholder="请输入审批意见" />
        </el-form-item>
        <el-form-item label="驳回原因" v-if="approvalForm.approvalStatus === 'rejected'">
          <el-input v-model="approvalForm.rejectReason" type="textarea" :rows="3" placeholder="驳回时必填" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="approvalDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="actionLoading" @click="handleApprove">确认审批</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="issueDialogVisible" title="下达生产" width="520px">
      <el-form :model="issueForm" label-width="100px">
        <el-form-item label="生产单号">
          <el-input v-model="issueForm.productionOrderNo" placeholder="请输入生产单号" />
        </el-form-item>
        <el-form-item label="下达人">
          <el-input v-model="issueForm.issuedBy" placeholder="请输入下达人" />
        </el-form-item>
        <el-form-item label="下达备注">
          <el-input v-model="issueForm.issueRemark" type="textarea" :rows="3" placeholder="请输入下达备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="issueDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="actionLoading" @click="handleIssue">确认下达</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { contractReviewApprove, contractReviewIssue, contractReviewList } from '@/api/contractReview'

const router = useRouter()

const searchForm = reactive({
  purchaseOrderNo: '',
  customerName: '',
  reviewStatus: '',
  approvalStatus: '',
  issueStatus: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const actionLoading = ref(false)
const tableData = ref<any[]>([])
const approvalDialogVisible = ref(false)
const issueDialogVisible = ref(false)
const currentRow = ref<any>(null)

const approvalForm = reactive({
  approvalStatus: 'approved',
  approvalUser: '',
  approvalComment: '',
  rejectReason: ''
})

const issueForm = reactive({
  productionOrderNo: '',
  issuedBy: '',
  issueRemark: ''
})

const pagedData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return tableData.value.slice(start, start + pageSize.value)
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await contractReviewList({
      purchaseOrderNo: searchForm.purchaseOrderNo || undefined,
      customerName: searchForm.customerName || undefined,
      reviewStatus: searchForm.reviewStatus || undefined,
      approvalStatus: searchForm.approvalStatus || undefined,
      issueStatus: searchForm.issueStatus || undefined
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = res.total || tableData.value.length
    } else {
      ElMessage.error(res.message || '获取列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleReset = () => {
  searchForm.purchaseOrderNo = ''
  searchForm.customerName = ''
  searchForm.reviewStatus = ''
  searchForm.approvalStatus = ''
  searchForm.issueStatus = ''
  handleSearch()
}

const handleCreate = () => {
  router.push('/basic/contract-review')
}

const handleEdit = (row: any) => {
  router.push({ path: '/basic/contract-review', query: { id: row.reviewId } })
}

const handleView = (row: any) => {
  router.push({ path: '/basic/contract-review', query: { id: row.reviewId, mode: 'view' } })
}

const openApproval = (row: any) => {
  currentRow.value = row
  approvalForm.approvalStatus = row.approvalStatus === 'rejected' ? 'rejected' : 'approved'
  approvalForm.approvalUser = row.approvalUser || ''
  approvalForm.approvalComment = row.approvalComment || ''
  approvalForm.rejectReason = row.rejectReason || ''
  approvalDialogVisible.value = true
}

const handleApprove = async () => {
  if (!currentRow.value) return
  if (!approvalForm.approvalUser.trim()) {
    ElMessage.warning('请填写审批人')
    return
  }
  if (approvalForm.approvalStatus === 'rejected' && !approvalForm.rejectReason.trim()) {
    ElMessage.warning('审批驳回时必须填写驳回原因')
    return
  }

  actionLoading.value = true
  try {
    const res = await contractReviewApprove(currentRow.value.reviewId, { ...approvalForm })
    if (res.code === 200) {
      ElMessage.success('审批成功')
      approvalDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '审批失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '审批失败')
  } finally {
    actionLoading.value = false
  }
}

const openIssue = (row: any) => {
  currentRow.value = row
  issueForm.productionOrderNo = row.productionOrderNo || ''
  issueForm.issuedBy = row.issuedBy || ''
  issueForm.issueRemark = row.issueRemark || ''
  issueDialogVisible.value = true
}

const handleIssue = async () => {
  if (!currentRow.value) return
  if (!issueForm.productionOrderNo.trim()) {
    ElMessage.warning('请填写生产单号')
    return
  }
  if (!issueForm.issuedBy.trim()) {
    ElMessage.warning('请填写下达人')
    return
  }

  actionLoading.value = true
  try {
    const res = await contractReviewIssue(currentRow.value.reviewId, {
      isIssued: true,
      productionOrderNo: issueForm.productionOrderNo,
      issuedBy: issueForm.issuedBy,
      issueRemark: issueForm.issueRemark
    })
    if (res.code === 200) {
      ElMessage.success('下达生产成功')
      issueDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '下达失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '下达失败')
  } finally {
    actionLoading.value = false
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  currentPage.value = 1
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const getReviewStatusText = (status: string) => {
  const map: Record<string, string> = {
    draft: '草稿',
    reviewing: '评审中',
    approved: '已通过',
    rejected: '已驳回',
    issued: '已下达',
    cancelled: '已作废'
  }
  return map[status] || status || '-'
}

const getReviewStatusType = (status: string) => {
  const map: Record<string, '' | 'success' | 'warning' | 'info' | 'primary' | 'danger'> = {
    draft: 'info',
    reviewing: 'warning',
    approved: 'success',
    rejected: 'danger',
    issued: 'primary',
    cancelled: 'info'
  }
  return map[status] || 'info'
}

const getApprovalStatusText = (status: string) => {
  const map: Record<string, string> = {
    pending: '待审批',
    approved: '审批通过',
    rejected: '审批驳回',
    conditional: '有条件通过'
  }
  return map[status] || status || '-'
}

const getApprovalStatusType = (status: string) => {
  const map: Record<string, '' | 'success' | 'warning' | 'info' | 'primary' | 'danger'> = {
    pending: 'info',
    approved: 'success',
    rejected: 'danger',
    conditional: 'warning'
  }
  return map[status] || 'info'
}

const getConclusionText = (value: string) => {
  const map: Record<string, string> = {
    pending: '待确认',
    pass: '通过',
    conditional: '有条件通过',
    reject: '不通过'
  }
  return map[value] || value || '-'
}
</script>

<style scoped>
.contract-review-list-container {
  padding: 20px;
}
.list-card {
  border-radius: 14px;
}
.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
  margin-bottom: 18px;
}
.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1d2129;
}
.page-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: #86909c;
}
.search-area {
  margin-bottom: 20px;
  background: #f8fafc;
  padding: 20px 24px;
  border-radius: 10px;
  border: 1px solid #e6edf3;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
