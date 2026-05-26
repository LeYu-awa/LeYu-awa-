<template>
  <div class="dispatch-print-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">派工单打印</div>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="handleBatchPrint" :disabled="selectedRows.length === 0">
            <el-icon><Printer /></el-icon>
            批量打印
          </el-button>
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <!-- 搜索栏 -->
      <div class="search-bar mb-20">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="派工单号">
            <el-input v-model="searchForm.dispatchNo" placeholder="请输入派工单号" clearable @keyup.enter="loadData" />
          </el-form-item>
          <el-form-item label="打印状态">
            <el-select v-model="searchForm.printStatus" placeholder="选择状态" clearable style="width: 120px">
              <el-option label="未打印" value="unprinted" />
              <el-option label="已打印" value="printed" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadData">查询</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 派工单列表 -->
      <el-table
        :data="tableData"
        border
        stripe
        style="width: 100%"
        @selection-change="handleSelectionChange"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        v-loading="loading"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="dispatch_no" label="派工单号" min-width="150" />
        <el-table-column prop="product_name" label="产品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="process_name" label="工序" width="120" />
        <el-table-column prop="operator_name" label="人员/班组" width="120" />
        <el-table-column prop="plan_qty" label="计划数量" width="100" />
        <el-table-column prop="plan_start_at" label="排产时间" width="160">
          <template #default="scope">
            {{ formatDate(scope.row.plan_start_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="print_status" label="打印状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.print_status === 'printed' ? 'success' : 'info'">
              {{ scope.row.print_status === 'printed' ? '已打印' : '未打印' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="inbound_status" label="入库状态" width="100">
          <template #default="scope">
            <el-tag :type="getInboundStatusType(scope.row.inbound_status)">
              {{ getInboundStatusText(scope.row.inbound_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="report_status" label="报工状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.report_status === 'reported' ? 'success' : 'info'">
              {{ scope.row.report_status === 'reported' ? '已报工' : '未报工' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="handlePrint(scope.row)">
              打印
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

    <el-dialog v-model="printDialogVisible" title="派工单打印预览" width="1100px" top="4vh" class="dispatch-print-dialog">
      <div class="dialog-actions no-print">
        <el-form :inline="true" class="print-settings">
          <el-form-item label="制单人">
            <el-input v-model="preparedBy" placeholder="请输入制单人" clearable style="width: 180px" />
          </el-form-item>
        </el-form>
        <el-button type="primary" @click="printDispatchList">
          <el-icon><Printer /></el-icon>
          打印
        </el-button>
      </div>
      <div class="dispatch-print-area">
        <div v-for="(item, index) in printList" :key="`${item.dispatch_id}-${index}`" class="dispatch-delivery-note">
          <div class="dispatch-delivery-header">
            <h1>铜陵智芯半导体有限公司</h1>
            <h2>派 工 单</h2>
          </div>

          <div class="dispatch-basic-info">
            <div>派工单号：{{ item.dispatch_no || '-' }}</div>
            <div>生产单号：{{ item.production_order_no || '-' }}</div>
            <div>排产时间：{{ formatDate(item.plan_start_at) }}</div>
            <div>打印时间：{{ dayjs().format('YYYY-MM-DD HH:mm') }}</div>
          </div>

          <table class="dispatch-detail-table">
            <tbody>
              <tr>
                <th>产品名称</th>
                <td>{{ item.product_name || '-' }}</td>
                <th>产品规格</th>
                <td>{{ item.product_spec || '-' }}</td>
              </tr>
              <tr>
                <th>工序</th>
                <td>{{ item.process_name || '-' }}</td>
                <th>人员/班组</th>
                <td>{{ item.operator_name || '-' }}</td>
              </tr>
              <tr>
                <th>计划数量</th>
                <td>{{ item.plan_qty || 0 }}</td>
                <th>单位</th>
                <td>{{ item.unit || '-' }}</td>
              </tr>
              <tr>
                <th>打印状态</th>
                <td>{{ getPrintStatusText(item.print_status) }}</td>
                <th>报工状态</th>
                <td>{{ getReportStatusText(item.report_status) }}</td>
              </tr>
              <tr>
                <th>入库状态</th>
                <td>{{ getInboundStatusText(item.inbound_status) }}</td>
                <th>客户名称</th>
                <td>{{ getReceiverName(item) || '-' }}</td>
              </tr>
              <tr>
                <th>客户合同编号</th>
                <td>{{ item.customer_contract_no || '-' }}</td>
                <th>客户物料编码</th>
                <td>{{ item.customer_material_code || '-' }}</td>
              </tr>
              <tr>
                <th>交付日期</th>
                <td>{{ getDeliveryDate(item) || '-' }}</td>
                <th>备注</th>
                <td>{{ getRemark(item) || '-' }}</td>
              </tr>
            </tbody>
          </table>

          <div class="dispatch-work-table-title">生产执行记录</div>
          <table class="dispatch-work-table">
            <thead>
              <tr>
                <th>序号</th>
                <th>开始时间</th>
                <th>结束时间</th>
                <th>完工数量</th>
                <th>合格数量</th>
                <th>不良数量</th>
                <th>操作人签名</th>
                <th>备注</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="row in 6" :key="`work-${item.dispatch_id}-${row}`">
                <td>{{ row }}</td>
                <td></td>
                <td></td>
                <td></td>
                <td></td>
                <td></td>
                <td></td>
                <td></td>
              </tr>
            </tbody>
          </table>

          <div class="dispatch-delivery-signature">
            <div>制单人：{{ preparedBy || '管理员' }}</div>
            <div>接收人：</div>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch, computed, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Printer } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { getDispatchOrders, printDispatchOrder } from '@/api/dispatchOrder'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const userStore = useUserStore()
const currentUser = computed(() => userStore.userInfo?.username || '管理员')
const preparedBy = ref(currentUser.value)
const searchForm = reactive({
  dispatchNo: String(route.query.dispatchNo || ''),
  printStatus: ''
})

const loading = ref(false)
const printDialogVisible = ref(false)
const tableData = ref<any[]>([])
const selectedRows = ref<any[]>([])
const printList = ref<any[]>([])

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

onMounted(() => {
  loadData()
})

watch(() => route.query.dispatchNo, (newVal) => {
  if (newVal) {
    searchForm.dispatchNo = String(newVal)
    loadData()
  }
})

const loadData = async () => {
  loading.value = true
  try {
    const res = await getDispatchOrders({
      page: page.value,
      page_size: pageSize.value,
      dispatch_no: searchForm.dispatchNo,
      print_status: searchForm.printStatus
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = res.total || 0
    } else {
      ElMessage.error(res.message || '加载失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '请求异常')
  } finally {
    loading.value = false
  }
}

const handleSelectionChange = (val: any[]) => {
  selectedRows.value = val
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

const getReceiverName = (item: any) => {
  return item.customer_name || item.customerName || ''
}

const getDeliveryDate = (item: any) => {
  const value = item.delivery_date || item.deliveryDate
  return value ? dayjs(value).format('YYYY年MM月DD日') : ''
}

const getRemark = (item: any) => {
  return item.remark || ''
}

const getPrintStatusText = (status: string) => {
  const map: Record<string, string> = {
    unprinted: '未打印',
    printed: '已打印'
  }
  return map[status] || '未打印'
}

const getReportStatusText = (status: string) => {
  const map: Record<string, string> = {
    pending: '未报工',
    reported: '已报工'
  }
  return map[status] || '未报工'
}

const getInboundStatusType = (status: string): "info" | "warning" | "success" => {
  const map: Record<string, "info" | "warning" | "success"> = {
    none: 'info',
    pending: 'warning',
    completed: 'success'
  }
  return map[status] || 'info'
}

const getInboundStatusText = (status: string) => {
  const map: Record<string, string> = {
    none: '未入库',
    pending: '待入库',
    completed: '已入库'
  }
  return map[status] || '未知'
}

const dispatchPrintStyle = `
  @page { size: A5 landscape; margin: 0; }
  body { margin: 0; color: #111; font-family: SimSun, 'Microsoft YaHei', sans-serif; background: #fff; }
  .dispatch-print-area { background: #fff; }
  .dispatch-delivery-note { width: 210mm; height: 148mm; margin: 0 auto; padding: 6mm 10mm 4mm; color: #111; box-sizing: border-box; page-break-after: always; background: #fff; overflow: hidden; }
  .dispatch-delivery-header { text-align: center; margin-bottom: 3mm; }
  .dispatch-delivery-header h1 { margin: 0 0 1mm; font-size: 21px; line-height: 1.15; font-weight: 700; letter-spacing: 2px; }
  .dispatch-delivery-header h2 { margin: 0; font-size: 18px; line-height: 1.15; font-weight: 500; letter-spacing: 8px; }
  .dispatch-basic-info { display: grid; grid-template-columns: 1fr 1fr; gap: 1mm 6mm; margin-bottom: 2mm; font-size: 12px; line-height: 1.35; }
  .dispatch-detail-table, .dispatch-work-table { width: 100%; border-collapse: collapse; table-layout: fixed; color: #111; font-size: 12px; text-align: center; }
  .dispatch-detail-table th, .dispatch-detail-table td, .dispatch-work-table th, .dispatch-work-table td { height: 6.3mm; padding: 0.6mm 1.5mm; border: 1px solid #333; box-sizing: border-box; word-break: break-all; vertical-align: middle; }
  .dispatch-detail-table th { width: 24mm; background: #f7f7f7; font-weight: 700; }
  .dispatch-detail-table td { width: 66mm; }
  .dispatch-work-table-title { margin: 2mm 0 1mm; font-size: 12px; font-weight: 700; }
  .dispatch-work-table th { font-weight: 700; background: #f7f7f7; }
  .dispatch-work-table th:nth-child(1), .dispatch-work-table td:nth-child(1) { width: 9mm; }
  .dispatch-work-table th:nth-child(2), .dispatch-work-table td:nth-child(2), .dispatch-work-table th:nth-child(3), .dispatch-work-table td:nth-child(3) { width: 27mm; }
  .dispatch-work-table th:nth-child(4), .dispatch-work-table td:nth-child(4), .dispatch-work-table th:nth-child(5), .dispatch-work-table td:nth-child(5), .dispatch-work-table th:nth-child(6), .dispatch-work-table td:nth-child(6) { width: 18mm; }
  .dispatch-work-table th:nth-child(7), .dispatch-work-table td:nth-child(7) { width: 24mm; }
  .dispatch-delivery-signature { display: grid; grid-template-columns: 1fr 1fr; padding: 2mm 18mm 0; font-size: 13px; }
  .dispatch-delivery-signature div:last-child { text-align: center; }
`

const markPrinted = async (items: any[]) => {
  const pendingItems = items.filter(item => item.print_status !== 'printed' && item.dispatch_id)
  await Promise.all(pendingItems.map(item => printDispatchOrder(item.dispatch_id)))
}

const printDispatchList = async () => {
  await nextTick()
  const printArea = document.querySelector('.dispatch-print-area')
  if (!printArea || !printArea.innerHTML.trim()) {
    ElMessage.warning('未找到派工单内容，请重新打开预览后再打印')
    return
  }

  const printWindow = window.open('', '_blank', 'width=1100,height=800')
  if (!printWindow) {
    ElMessage.warning('浏览器拦截了打印窗口，请允许弹出窗口后重试')
    return
  }

  printWindow.document.open()
  printWindow.document.write(`<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>派工单打印</title>
  <style>${dispatchPrintStyle}</style>
</head>
<body>
  <div class="dispatch-print-area">${printArea.innerHTML}</div>
</body>
</html>`)
  printWindow.document.close()
  printWindow.focus()
  setTimeout(() => {
    printWindow.print()
  }, 300)

  try {
    await markPrinted(printList.value)
    ElMessage.success('打印任务已发送，并标记状态')
    loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '打印状态更新失败')
  }
}

const doPrint = (items: any[]) => {
  printList.value = items.map(item => ({ ...item }))
  printDialogVisible.value = true
}

const handlePrint = (row: any) => {
  doPrint([row])
}

const handleBatchPrint = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先勾选需要打印的派工单')
    return
  }
  doPrint(selectedRows.value)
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

.dialog-actions {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
  margin-bottom: 12px;
}

.print-settings :deep(.el-form-item) {
  margin-bottom: 0;
}

.dispatch-print-area {
  max-height: 70vh;
  overflow: auto;
  padding: 12px 0;
  background: #f5f7fa;
}

.dispatch-delivery-note {
  width: 210mm;
  height: 148mm;
  margin: 0 auto 16px;
  padding: 6mm 10mm 4mm;
  color: #111;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
  background: #fff;
  overflow: hidden;
}

.dispatch-delivery-header {
  text-align: center;
  margin-bottom: 3mm;
}

.dispatch-delivery-header h1 {
  margin: 0 0 1mm;
  font-size: 21px;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: 2px;
}

.dispatch-delivery-header h2 {
  margin: 0;
  font-size: 18px;
  line-height: 1.15;
  font-weight: 500;
  letter-spacing: 8px;
}

.dispatch-basic-info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1mm 6mm;
  margin-bottom: 2mm;
  font-size: 12px;
  line-height: 1.35;
}

.dispatch-detail-table,
.dispatch-work-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-size: 12px;
  text-align: center;
}

.dispatch-detail-table th,
.dispatch-detail-table td,
.dispatch-work-table th,
.dispatch-work-table td {
  height: 6.3mm;
  padding: 0.6mm 1.5mm;
  border: 1px solid #333;
  box-sizing: border-box;
  word-break: break-all;
  vertical-align: middle;
}

.dispatch-detail-table th {
  width: 24mm;
  background: #f7f7f7;
  font-weight: 700;
}

.dispatch-detail-table td {
  width: 66mm;
}

.dispatch-work-table-title {
  margin: 2mm 0 1mm;
  font-size: 12px;
  font-weight: 700;
}

.dispatch-work-table th {
  font-weight: 700;
  background: #f7f7f7;
}

.dispatch-work-table th:nth-child(1),
.dispatch-work-table td:nth-child(1) {
  width: 9mm;
}

.dispatch-work-table th:nth-child(2),
.dispatch-work-table td:nth-child(2),
.dispatch-work-table th:nth-child(3),
.dispatch-work-table td:nth-child(3) {
  width: 27mm;
}

.dispatch-work-table th:nth-child(4),
.dispatch-work-table td:nth-child(4),
.dispatch-work-table th:nth-child(5),
.dispatch-work-table td:nth-child(5),
.dispatch-work-table th:nth-child(6),
.dispatch-work-table td:nth-child(6) {
  width: 18mm;
}

.dispatch-work-table th:nth-child(7),
.dispatch-work-table td:nth-child(7) {
  width: 24mm;
}

.dispatch-delivery-signature {
  display: grid;
  grid-template-columns: 1fr 1fr;
  padding: 2mm 18mm 0;
  font-size: 13px;
}

.dispatch-delivery-signature div:last-child {
  text-align: center;
}

@media print {
  :global(@page) {
    size: A5 landscape;
    margin: 0;
  }

  .no-print {
    display: none !important;
  }

  .dispatch-print-area {
    max-height: none;
    overflow: visible;
    padding: 0;
    background: #fff;
  }

  .dispatch-delivery-note {
    width: 210mm;
    height: 148mm;
    margin: 0;
    padding: 6mm 10mm 4mm;
    overflow: hidden;
  }
}
</style>
