<template>
  <div class="pending-shipment-container">
    <el-card class="mb-20">
      <div class="page-title-container">
        <div class="page-title">
          待发货明细
          <el-tag type="danger" effect="plain" style="margin-left: 10px; font-weight: normal;">显示所有未完成订单明细</el-tag>
        </div>
        <div class="toolbar-actions">
          <el-button type="primary" :disabled="selectedRows.length === 0" @click="handleBatchDeliveryNote">批量生成送货单</el-button>
        </div>
      </div>
      
      <el-table 
        :data="overdueList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" fixed="left" />
        <el-table-column prop="deliveryDate" label="交货日期" width="150" sortable>
          <template #default="scope">
            <span :class="{ 'text-danger': isOverdue(scope.row.deliveryDate) }">{{ scope.row.deliveryDate }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="customerName" label="客户名称" width="180" />
        <el-table-column prop="productionOrderNo" label="生产单号" width="180">
          <template #default="scope">
            <el-link type="primary" @click="handleOrderClick(scope.row)">{{ scope.row.productionOrderNo }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="contractNo" label="合同号" width="180" />
        <el-table-column prop="productName" label="产品名称" width="180" />
        <el-table-column prop="productSpec" label="产品规格" width="200" />
        <el-table-column prop="quantity" label="数量" width="120" />
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleSingleDeliveryNote(scope.row)">打印送货单</el-button>
            <el-button type="primary" link size="small" @click="handleShip(scope.row)">标记发货</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-card class="mb-20">
      <div class="page-title-container">
        <div class="page-title">
          今日待交货明细
          <el-tag type="success" effect="plain" style="margin-left: 10px; font-weight: normal;">{{ selectedDateDisplay }}</el-tag>
        </div>
        <div style="margin: 10px 0;">
          <el-date-picker v-model="selectedDate" type="date" placeholder="选择交期" format="YYYY/MM/DD" value-format="YYYY-MM-DD" style="margin-right: 10px;" />
          <el-button type="primary" @click="fetchList(selectedDate)">查询</el-button>
        </div>
      </div>

      <el-table 
        :data="todayList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="deliveryDate" label="交货日期" width="150" />
        <el-table-column prop="customerName" label="客户名称" width="180" />
        <el-table-column prop="productionOrderNo" label="生产单号" width="180">
          <template #default="scope">
            <el-link type="primary" @click="handleOrderClick(scope.row)">{{ scope.row.productionOrderNo }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="contractNo" label="合同号" width="180" />
        <el-table-column prop="productName" label="产品名称" width="180" />
        <el-table-column prop="productSpec" label="产品规格" width="200" />
        <el-table-column prop="quantity" label="数量" width="120" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleShip(scope.row)">标记发货</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="table-summary-bar">
        <span>合计</span>
        <span>数量：{{ todayPendingTotalQuantity }}</span>
      </div>
    </el-card>

    <el-card>
      <div class="page-title-container">
        <div class="page-title">
          今日发货明细
          <el-tag type="primary" effect="plain" style="margin-left: 10px; font-weight: normal;">{{ selectedDateDisplay }}</el-tag>
        </div>
      </div>

      <el-table 
        :data="todayShippedList" 
        border 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="deliveryDate" label="交货日期" width="150" />
        <el-table-column prop="customerName" label="客户名称" width="180" />
        <el-table-column prop="productionOrderNo" label="生产单号" width="180">
          <template #default="scope">
            <el-link type="primary" @click="handleOrderClick(scope.row)">{{ scope.row.productionOrderNo }}</el-link>
          </template>
        </el-table-column>
        <el-table-column prop="contractNo" label="合同号" width="180" />
        <el-table-column prop="productName" label="产品名称" width="180" />
        <el-table-column prop="productSpec" label="产品规格" width="200" />
        <el-table-column prop="quantity" label="数量" width="120" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleSingleDeliveryNote(scope.row)">打印送货单</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="table-summary-bar">
        <span>合计</span>
        <span>数量：{{ todayShippedTotalQuantity }}</span>
      </div>
    </el-card>

    <el-dialog v-model="deliveryDialogVisible" title="送货单预览" width="980px" class="delivery-dialog" top="4vh">
      <div class="shipper-floating-panel no-print">
        <span class="shipper-label">发货人</span>
        <el-input v-model="shipperName" placeholder="请输入实际发货人" clearable class="shipper-input" @input="applyShipperName" />
        <el-button type="primary" plain @click="applyShipperName">应用</el-button>
      </div>
      <div class="dialog-actions no-print">
        <el-button type="primary" @click="printDeliveryNotes">打印送货单</el-button>
        <el-button type="success" @click="exportCurrentPdf">导出当前PDF</el-button>
      </div>
      <el-tabs v-if="deliveryNotes.length > 1" v-model="activeDocumentNo" class="delivery-tabs no-print">
        <el-tab-pane
          v-for="(note, index) in deliveryNotes"
          :key="note.documentNo"
          :label="`${index + 1}. ${note.customerName}`"
          :name="note.documentNo"
        />
      </el-tabs>
      <div class="delivery-print-area">
        <div
          v-for="note in visibleDeliveryNotes"
          :id="`delivery-note-${note.documentNo}`"
          :key="note.documentNo"
          class="delivery-note"
        >
          <div class="delivery-header">
            <h1>铜陵智芯半导体有限公司</h1>
            <h2>送货单</h2>
          </div>
          <div class="delivery-info">
            <div>收货单位：{{ note.customerName }}</div>
            <div>送货日期：{{ note.deliveryDate }}</div>
            <div>送货单号：{{ note.documentNo }}</div>
            <div>明细数量：{{ note.items.length }} 条</div>
          </div>
          <table class="delivery-table">
            <thead>
              <tr>
                <th>序号</th>
                <th>收货单位</th>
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
              <tr v-for="(item, index) in note.items" :key="`${note.documentNo}-${index}`">
                <td>{{ index + 1 }}</td>
                <td>{{ item.customerName || '-' }}</td>
                <td>{{ item.customerContractNo || item.contractNo || '-' }}</td>
                <td>{{ item.customerMaterialCode || '-' }}</td>
                <td>{{ item.productName }}</td>
                <td>{{ item.productSpec }}</td>
                <td>{{ item.unit || '片' }}</td>
                <td>{{ item.quantity }}</td>
                <td>{{ item.remark || '' }}</td>
              </tr>
            </tbody>
          </table>
          <div class="delivery-terms">
            <p>1、收货单位收到货物后，请于48小时内核对产品名称、规格、数量，如有异议请及时反馈。</p>
            <p>2、品质检验请在到货后一周内完成，逾期未反馈视为验收合格。</p>
          </div>
          <div class="signature-area">
            <div>发货人：{{ note.shipper }}</div>
            <div>收货人：{{ note.receiverName }}</div>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { pendingShipment, markShipment } from '@/api/production'
import { useUserStore } from '@/stores/user'
import html2pdf from 'html2pdf.js'
import dayjs from 'dayjs'

type ShipmentRow = {
  deliveryDate: string
  customerName: string
  productionOrderNo: string
  contractNo: string
  customerContractNo: string
  customerMaterialCode: string
  productName: string
  productSpec: string
  unit: string
  quantity: number
  remark?: string
}

type DeliveryNote = {
  documentNo: string
  customerName: string
  receiverName: string
  deliveryDate: string
  shipper: string
  items: ShipmentRow[]
}

const router = useRouter()
const userStore = useUserStore()

const overdueList = ref<ShipmentRow[]>([])
const todayList = ref<ShipmentRow[]>([])
const todayShippedList = ref<ShipmentRow[]>([])
const selectedRows = ref<ShipmentRow[]>([])
const deliveryNotes = ref<DeliveryNote[]>([])
const activeDocumentNo = ref('')
const deliveryDialogVisible = ref(false)
const loading = ref(false)
const shipperName = ref('')
const selectedDate = ref<string | undefined>(dayjs().format('YYYY-MM-DD'))
const selectedDateDisplay = computed(() => selectedDate.value ? dayjs(selectedDate.value).format('YYYY/MM/DD') : '')
const visibleDeliveryNotes = computed(() => deliveryNotes.value)

const sumQuantity = (rows: ShipmentRow[]) => rows.reduce((total, row) => total + Number(row.quantity || 0), 0)
const todayPendingTotalQuantity = computed(() => sumQuantity(todayList.value))
const todayShippedTotalQuantity = computed(() => sumQuantity(todayShippedList.value))

const isOverdue = (dateStr: string) => {
  if (!dateStr) return false
  return dayjs(dateStr).isBefore(dayjs(), 'day')
}

const normalizeShipmentRow = (item: any): ShipmentRow => ({
  deliveryDate: item.deliveryDate || '',
  customerName: item.customerName || '未知客户',
  productionOrderNo: item.productionOrderNo || '',
  contractNo: item.contractNo || '',
  customerContractNo: item.customerContractNo || item.contractNo || '',
  customerMaterialCode: item.customerMaterialCode || '',
  productName: item.productName || '',
  productSpec: item.productSpec || '',
  unit: item.unit || '片',
  quantity: item.quantity || 0,
  remark: item.remark || ''
})

const fetchList = async (date?: string) => {
  loading.value = true
  try {
    const res = await pendingShipment(date)
    if (res.code === 200) {
      const data = res.data || {}
      overdueList.value = (data.overdueList || []).map(normalizeShipmentRow)
      todayList.value = (data.todayList || []).map(normalizeShipmentRow)
      todayShippedList.value = (data.todayShippedList || []).map(normalizeShipmentRow)
    } else {
      ElMessage.error(res.message || '获取待发货数据失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取待发货数据报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList(selectedDate.value)
})

const handleSelectionChange = (rows: ShipmentRow[]) => {
  selectedRows.value = rows
}

const handleOrderClick = (row: ShipmentRow) => {
  router.push({
    path: '/production/plan',
    query: { orderNo: row.productionOrderNo }
  })
}

const buildDocumentNo = (index: number) => {
  const dateText = dayjs().format('YYYYMMDD')
  const sequence = String(index + 1).padStart(3, '0')
  return `XS-${dateText}-${sequence}`
}

const getShipperName = () => {
  const username = userStore.userInfo?.username || ''
  return username && username !== 'admin' ? username : '发货人'
}

const applyShipperName = () => {
  const name = shipperName.value.trim() || '发货人'
  deliveryNotes.value = deliveryNotes.value.map(note => ({
    ...note,
    shipper: name
  }))
}

const buildDeliveryNotes = (rows: ShipmentRow[]) => {
  const customers = Array.from(new Set(rows.map(row => row.customerName || '未知客户')))
  const customerName = customers.length === 1 ? customers[0] || '未知客户' : '多客户汇总'
  const receiverName = customers.length === 1 ? customers[0] || '未知客户' : '见明细收货单位'

  return [{
    documentNo: buildDocumentNo(0),
    customerName,
    receiverName,
    deliveryDate: dayjs().format('YYYY-MM-DD'),
    shipper: getShipperName(),
    items: rows
  }]
}

const openDeliveryDialog = (rows: ShipmentRow[]) => {
  const defaultShipper = getShipperName()
  shipperName.value = defaultShipper
  deliveryNotes.value = buildDeliveryNotes(rows)
  activeDocumentNo.value = deliveryNotes.value[0]?.documentNo || ''
  deliveryDialogVisible.value = true
}

const handleSingleDeliveryNote = (row: ShipmentRow) => {
  openDeliveryDialog([row])
}

const handleBatchDeliveryNote = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先勾选需要生成送货单的记录')
    return
  }
  openDeliveryDialog(selectedRows.value)
}

const printDeliveryNotes = () => {
  window.print()
}

const exportCurrentPdf = async () => {
  const target = document.getElementById(`delivery-note-${activeDocumentNo.value}`)
  if (!target) {
    ElMessage.warning('未找到当前送货单内容')
    return
  }
  const currentNote = deliveryNotes.value.find(note => note.documentNo === activeDocumentNo.value)
  await html2pdf().set({
    margin: 8,
    filename: `${currentNote?.documentNo || '送货单'}.pdf`,
    image: { type: 'jpeg', quality: 0.98 },
    html2canvas: { scale: 2, useCORS: true },
    jsPDF: { unit: 'mm', format: 'a4', orientation: 'portrait' }
  }).from(target).save()
}

const handleShip = async (row: ShipmentRow) => {
  try {
    const res = await markShipment({ productionOrderNo: row.productionOrderNo })
    if (res.code === 200) {
      ElMessage.success(`订单 ${row.productionOrderNo} 已标记为发货`)
      fetchList(selectedDate.value)
    } else {
      ElMessage.error(res.message || '发货标记失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '发货操作报错')
  }
}
</script>

<style scoped>
.pending-shipment-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
}
.title {
  font-size: 16px;
  font-weight: 700;
  color: #1d2129;
}
.mb-20 {
  margin-bottom: 20px;
}
.ml-10 {
  margin-left: 10px;
}
.text-danger {
  color: #F56C6C;
  font-weight: bold;
}
.toolbar-actions {
  margin: 10px 0;
}
.table-summary-bar {
  display: flex;
  justify-content: flex-end;
  gap: 36px;
  padding: 12px 18px;
  border: 1px solid #ebeef5;
  border-top: none;
  background: #fafafa;
  color: #303133;
  font-size: 16px;
  font-weight: 700;
}
.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-bottom: 12px;
}
.shipper-floating-panel {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 12px;
  padding: 12px;
  background: #ffffff;
  border: 1px solid #dcdfe6;
  border-radius: 8px;
  box-shadow: 0 6px 18px rgba(15, 23, 42, 0.12);
}
.shipper-label {
  font-size: 16px;
  font-weight: 700;
  color: #1f2937;
  white-space: nowrap;
}
.shipper-input {
  width: 220px;
}
.delivery-tabs {
  margin-bottom: 12px;
}
.delivery-print-area {
  background: #f5f7fa;
  padding: 16px;
  max-height: 70vh;
  overflow: auto;
}
.delivery-note {
  width: 760px;
  min-height: 1075px;
  margin: 0 auto 20px;
  padding: 34px 36px;
  background: #fff;
  color: #111827;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
}
.delivery-header {
  text-align: center;
  margin-bottom: 26px;
}
.delivery-header h1 {
  margin: 0 0 12px;
  font-size: 26px;
  font-weight: 700;
}
.delivery-header h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: 10px;
}
.delivery-info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px 28px;
  margin-bottom: 18px;
  font-size: 16px;
  font-weight: 700;
}
.delivery-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 14px;
}
.delivery-table th,
.delivery-table td {
  border: 1px solid #111827;
  padding: 8px 6px;
  text-align: center;
  word-break: break-all;
}
.delivery-table th {
  font-weight: 700;
  background: #f8fafc;
}
.delivery-table th:nth-child(1) {
  width: 40px;
}
.delivery-table th:nth-child(2) {
  width: 92px;
}
.delivery-table th:nth-child(7),
.delivery-table th:nth-child(8) {
  width: 52px;
}
.delivery-table th:nth-child(9) {
  width: 68px;
}
.delivery-terms {
  margin-top: 34px;
  line-height: 1.9;
  font-size: 15px;
}
.delivery-terms p {
  margin: 0 0 8px;
}
.signature-area {
  display: flex;
  justify-content: space-between;
  margin-top: 70px;
  padding: 0 40px;
  font-size: 16px;
  font-weight: 700;
}
@media print {
  :global(@page) {
    size: A4 portrait;
    margin: 8mm;
  }
  :global(body *) {
    visibility: hidden;
  }
  :global(.delivery-print-area),
  :global(.delivery-print-area *) {
    visibility: visible;
  }
  :global(.delivery-print-area) {
    position: absolute;
    left: 0;
    top: 0;
    width: 100%;
    max-height: none;
    overflow: visible;
    padding: 0;
    background: #fff;
  }
  .no-print {
    display: none !important;
  }
  .delivery-note {
    width: 194mm;
    min-height: auto;
    margin: 0 auto;
    padding: 10mm 8mm;
    box-shadow: none;
    overflow: hidden;
  }
  .delivery-table {
    font-size: 12px;
  }
  .delivery-table th,
  .delivery-table td {
    padding: 6px 4px;
  }
}
</style>
