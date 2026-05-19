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

    <div style="display: none;">
      <div id="print-area">
        <div v-for="item in printList" :key="item.dispatch_id" class="dispatch-delivery-note">
          <div class="dispatch-delivery-header">
            <h1>铜陵智芯半导体有限公司</h1>
            <h2>送 货 单</h2>
          </div>

          <div class="dispatch-delivery-info">
            <div>收货单位：{{ getReceiverName(item) }}</div>
            <div>送货日期：{{ getDeliveryDate(item) }}</div>
            <div>送货单号：{{ item.dispatch_no }}</div>
          </div>

          <table class="dispatch-delivery-table">
            <thead>
              <tr>
                <th>序号</th>
                <th>客户合同编号</th>
                <th>客户物料编码</th>
                <th>产品名称</th>
                <th>规格</th>
                <th>单位</th>
                <th>数量</th>
                <th>备注</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td>1</td>
                <td>{{ item.customer_contract_no || item.contract_no || '' }}</td>
                <td>{{ item.customer_material_code || item.material_code || '' }}</td>
                <td>{{ item.product_name || '' }}</td>
                <td>{{ item.specification || item.product_spec || '' }}</td>
                <td>{{ item.unit || '' }}</td>
                <td>{{ item.plan_qty || 0 }}</td>
                <td>{{ getRemark(item) }}</td>
              </tr>
              <tr v-for="row in getBlankRowCount()" :key="`blank-${item.dispatch_id}-${row}`">
                <td>&nbsp;</td>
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

          <div class="dispatch-delivery-terms">
            <div class="terms-title">验收<br />说明</div>
            <div class="terms-content">
              <p>1、收到货物后请仔细核对，如有不符请48小时内与我司联系，谢谢！</p>
              <p>2、贵司收到货物请在一周内予以检验并确认产品品质，如有问题请及时退货或反馈，过期视为合格接收，我公司恕不负责。谢谢配合！</p>
            </div>
          </div>

          <div class="dispatch-delivery-signature">
            <div>发货人：{{ currentUser || '管理员' }}</div>
            <div>收货人：</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Printer } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import printJS from 'print-js'
import { getDispatchOrders, printDispatchOrder } from '@/api/dispatchOrder'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const userStore = useUserStore()
const currentUser = computed(() => userStore.userInfo?.username || '管理员')
const searchForm = reactive({
  dispatchNo: String(route.query.dispatchNo || ''),
  printStatus: ''
})

const loading = ref(false)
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

const getBlankRowCount = () => {
  return 8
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

const doPrint = async (items: any[]) => {
  printList.value = items
  // Wait for DOM update
  setTimeout(async () => {
    printJS({
      printable: 'print-area',
      type: 'html',
      targetStyles: ['*']
    })
    
    // Call backend to update print status
    for (const item of items) {
      if (item.print_status !== 'printed') {
        try {
          await printDispatchOrder(item.dispatch_id)
        } catch (e) {
          console.error(e)
        }
      }
    }
    
    ElMessage.success('打印任务已发送，并标记状态')
    loadData()
  }, 500)
}

const handlePrint = (row: any) => {
  doPrint([row])
}

const handleBatchPrint = () => {
  if (selectedRows.value.length === 0) return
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

.dispatch-delivery-note {
  width: 210mm;
  height: 140mm;
  padding: 8mm 14mm 7mm;
  color: #111;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
  background: #fff;
}

.dispatch-delivery-header {
  text-align: center;
  margin-bottom: 6mm;
}

.dispatch-delivery-header h1 {
  margin: 0 0 2mm;
  font-size: 24px;
  line-height: 1.2;
  font-weight: 700;
  letter-spacing: 2px;
}

.dispatch-delivery-header h2 {
  margin: 0;
  font-size: 20px;
  line-height: 1.2;
  font-weight: 500;
  letter-spacing: 8px;
}

.dispatch-delivery-info {
  display: grid;
  grid-template-columns: 1.35fr 1fr 1fr;
  gap: 8mm;
  margin-bottom: 2mm;
  font-size: 14px;
  line-height: 1.6;
}

.dispatch-delivery-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-size: 13px;
  text-align: center;
}

.dispatch-delivery-table th,
.dispatch-delivery-table td {
  height: 8mm;
  padding: 1mm 1.5mm;
  border: 1px solid #333;
  box-sizing: border-box;
  word-break: break-all;
  vertical-align: middle;
}

.dispatch-delivery-table th {
  font-weight: 700;
}

.dispatch-delivery-table th:nth-child(1),
.dispatch-delivery-table td:nth-child(1) {
  width: 9mm;
}

.dispatch-delivery-table th:nth-child(2),
.dispatch-delivery-table td:nth-child(2) {
  width: 31mm;
}

.dispatch-delivery-table th:nth-child(3),
.dispatch-delivery-table td:nth-child(3) {
  width: 32mm;
}

.dispatch-delivery-table th:nth-child(4),
.dispatch-delivery-table td:nth-child(4) {
  width: 31mm;
}

.dispatch-delivery-table th:nth-child(5),
.dispatch-delivery-table td:nth-child(5) {
  width: 29mm;
}

.dispatch-delivery-table th:nth-child(6),
.dispatch-delivery-table td:nth-child(6) {
  width: 15mm;
}

.dispatch-delivery-table th:nth-child(7),
.dispatch-delivery-table td:nth-child(7) {
  width: 20mm;
}

.dispatch-delivery-terms {
  display: flex;
  min-height: 18mm;
  border-right: 1px solid #333;
  border-bottom: 1px solid #333;
  border-left: 1px solid #333;
  font-size: 13px;
  line-height: 1.45;
}

.terms-title {
  display: flex;
  width: 9mm;
  align-items: center;
  justify-content: center;
  border-right: 1px solid #333;
  text-align: center;
  line-height: 1.4;
}

.terms-content {
  flex: 1;
  padding: 1.5mm 2mm;
}

.terms-content p {
  margin: 0;
}

.dispatch-delivery-signature {
  display: grid;
  grid-template-columns: 1fr 1fr;
  padding: 6mm 18mm 0 18mm;
  font-size: 15px;
}

.dispatch-delivery-signature div:last-child {
  text-align: center;
}

@media print {
  :global(@page) {
    size: A5 landscape;
    margin: 0;
  }

  .dispatch-delivery-note {
    width: 210mm;
    height: 140mm;
    margin: 0;
    padding: 8mm 14mm 7mm;
    overflow: hidden;
  }
}
</style>
