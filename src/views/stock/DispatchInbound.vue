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
        <el-table-column prop="good_qty" label="合格数量" width="100" />
        <el-table-column prop="inbound_qty" label="已入库数量" width="100" />
        <el-table-column prop="printed_at" label="打印时间" width="160">
          <template #default="scope">
            {{ formatDate(scope.row.printed_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="inbound_status" label="状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.inbound_status === 'completed' ? 'success' : (scope.row.inbound_status === 'partial' ? 'warning' : 'info')">
              {{ scope.row.inbound_status === 'completed' ? '已入库' : (scope.row.inbound_status === 'partial' ? '部分入库' : '待入库') }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button
              v-if="scope.row.inbound_status !== 'completed'"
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
        <el-form-item label="合格数量">
          <el-input v-model="inboundForm.goodQty" readonly />
        </el-form-item>
        <el-form-item label="可入库上限">
          <el-input v-model="inboundForm.maxInbound" readonly />
        </el-form-item>
        <el-form-item label="入库数量">
          <el-input-number v-model="inboundForm.inboundQty" :min="0" :max="inboundForm.maxInbound" style="width: 100%" />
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
import { ref, reactive, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { getDispatchInbounds, confirmDispatchInbound } from '@/api/dispatchOrder'

const route = useRoute()
const searchForm = reactive({
  dispatchNo: String(route.query.dispatchNo || ''),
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

watch(
  () => route.query.dispatchNo,
  newVal => {
    searchForm.dispatchNo = String(newVal || '')
    page.value = 1
    loadData()
  }
)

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
      if (searchForm.dispatchNo && tableData.value.length === 1) {
        openInboundDialog(tableData.value[0])
      }
    } else {
      ElMessage.error(res.message || '加载失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '请求异常')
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
  dispatchId: 0,
  dispatchNo: '',
  productName: '',
  planQty: 0,
  goodQty: 0,
  maxInbound: 0,
  inboundQty: 0,
  remark: ''
})

const openInboundDialog = (row: any) => {
  inboundForm.dispatchId = row.dispatch_id
  inboundForm.dispatchNo = row.dispatch_no
  inboundForm.productName = row.product_name
  inboundForm.planQty = row.plan_qty
  inboundForm.goodQty = row.good_qty || 0
  
  // 确保入库数量不能超过合格数量
  const currentPlanQty = Number(row.plan_qty) || 0
  const currentGoodQty = Number(row.good_qty) || 0
  const maxInboundBase = row.report_status === 'pending' ? currentPlanQty : currentGoodQty
  inboundForm.maxInbound = Math.max(0, maxInboundBase - Number(row.inbound_qty || 0))
  
  inboundForm.inboundQty = inboundForm.maxInbound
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
    const res = await confirmDispatchInbound(inboundForm.dispatchId, {
      inbound_qty: inboundForm.inboundQty,
      remark: inboundForm.remark
    })
    if (res.code === 200) {
      ElMessage.success('入库成功')
      inboundDialogVisible.value = false
      loadData()
    } else {
      ElMessage.error(res.message || '入库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '入库异常')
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
