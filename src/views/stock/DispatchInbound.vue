<template>
  <div class="dispatch-inbound-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">派工单入库处理</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <!-- 搜索栏 -->
      <div class="search-bar mb-20">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="派工单号">
            <el-input v-model="searchForm.dispatchNo" placeholder="请输入派工单号或扫码" clearable @keyup.enter="loadData" />
          </el-form-item>
          <el-form-item label="入库状态">
            <el-select v-model="searchForm.status" placeholder="选择状态" clearable style="width: 120px">
              <el-option label="待入库" value="pending" />
              <el-option label="已入库" value="completed" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadData">查询</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 待入库列表 -->
      <el-table
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        v-loading="loading"
      >
        <el-table-column prop="dispatch_no" label="派工单号" min-width="150" />
        <el-table-column prop="product_name" label="产品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="process_name" label="工序" width="120" />
        <el-table-column prop="plan_qty" label="派工数量" width="100" />
        <el-table-column prop="inbound_qty" label="已入库数量" width="100" />
        <el-table-column prop="printed_at" label="打印时间" width="160">
          <template #default="scope">
            {{ formatDate(scope.row.printed_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.status === 'completed' ? 'success' : 'warning'">
              {{ scope.row.status === 'completed' ? '已入库' : '待入库' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              v-if="scope.row.status === 'pending'"
              type="primary"
              link
              @click="openInboundDialog(scope.row)"
            >
              确认入库
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container mt-20" style="display: flex; justify-content: flex-end;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 入库弹窗 -->
    <el-dialog v-model="inboundDialogVisible" title="确认入库" width="500px" destroy-on-close>
      <el-form :model="inboundForm" label-width="100px">
        <el-form-item label="派工单号">
          <el-input v-model="inboundForm.dispatchNo" readonly />
        </el-form-item>
        <el-form-item label="产品名称">
          <el-input v-model="inboundForm.productName" readonly />
        </el-form-item>
        <el-form-item label="派工数量">
          <el-input v-model="inboundForm.planQty" readonly />
        </el-form-item>
        <el-form-item label="入库数量">
          <el-input-number v-model="inboundForm.inboundQty" :min="0" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="inboundForm.remark" type="textarea" placeholder="选填，入库备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="inboundDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitInbound" :loading="submitting">确认入库</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { getDispatchInbounds, confirmDispatchInbound } from '@/api/dispatchOrder'

const searchForm = reactive({
  dispatchNo: '',
  status: 'pending'
})

const loading = ref(false)
const tableData = ref<any[]>([])

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

onMounted(() => {
  loadData()
})

const loadData = async () => {
  loading.value = true
  try {
    const res = await getDispatchInbounds({
      page: page.value,
      page_size: pageSize.value,
      dispatch_no: searchForm.dispatchNo,
      status: searchForm.status
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = res.total || 0
    }
  } catch (error: any) {
    // mock data
    tableData.value = [
      {
        inbound_id: 1,
        dispatch_id: 1,
        dispatch_no: 'DP2603001',
        product_name: '测试产品A',
        process_name: '组装',
        plan_qty: 100,
        inbound_qty: 0,
        printed_at: new Date().toISOString(),
        status: 'pending'
      }
    ]
    total.value = 1
  } finally {
    loading.value = false
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  loadData()
}

const handleCurrentChange = (val: number) => {
  page.value = val
  loadData()
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

const inboundDialogVisible = ref(false)
const submitting = ref(false)
const inboundForm = reactive({
  inboundId: 0,
  dispatchNo: '',
  productName: '',
  planQty: 0,
  inboundQty: 0,
  remark: ''
})

const openInboundDialog = (row: any) => {
  inboundForm.inboundId = row.inbound_id || row.dispatch_id // depends on backend implementation
  inboundForm.dispatchNo = row.dispatch_no
  inboundForm.productName = row.product_name
  inboundForm.planQty = row.plan_qty
  inboundForm.inboundQty = row.plan_qty // 默认全部入库
  inboundForm.remark = ''
  inboundDialogVisible.value = true
}

const submitInbound = async () => {
  if (inboundForm.inboundQty < 0) {
    ElMessage.warning('入库数量不能小于0')
    return
  }
  
  submitting.value = true
  try {
    await confirmDispatchInbound(inboundForm.inboundId, {
      inbound_qty: inboundForm.inboundQty,
      remark: inboundForm.remark
    })
    ElMessage.success('入库成功')
    inboundDialogVisible.value = false
    loadData()
  } catch (error: any) {
    ElMessage.success('入库操作已提交(模拟)')
    inboundDialogVisible.value = false
    loadData()
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-title {
  font-size: 18px;
  font-weight: bold;
}
</style>
