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

    <el-dialog v-model="deliveryDialogVisible" title="送货单预览" width="780px" class="delivery-dialog" top="4vh">
      <div class="shipper-floating-panel no-print">
        <span class="shipper-label">发货人</span>
        <el-input v-model="shipperName" placeholder="请输入实际发货人" clearable class="shipper-input" @input="applyShipperName" />
        <el-button type="primary" plain @click="applyShipperName">应用</el-button>
      </div>
      <div class="delivery-print-toolbar no-print">
        <el-radio-group v-model="deliveryPrintMode" size="small">
          <el-radio-button label="raw">南天针式打印</el-radio-button>
          <el-radio-button label="browser">普通打印机</el-radio-button>
        </el-radio-group>
        <el-popover placement="bottom-start" :width="390" trigger="click" :teleported="false">
          <template #reference>
            <el-button type="warning" plain>打印帮助</el-button>
          </template>
          <div class="print-help-content">
            <strong>打印失败时，请按下面处理：</strong>
            <ol>
              <li>本地打印服务未启动：启动或重启 nantian-print-proxy.exe。</li>
              <li>未找到针式打印机：检查电源、连接线，并安装 Windows 打印机驱动。</li>
              <li>只有 WPS PDF、Microsoft Print to PDF、OneNote：这些不能用于针式 RAW 打印。</li>
              <li>安装后将南天针式打印机设为默认打印机；仍无法识别时，请管理员设置 NANTIAN_PRINTER_NAME。</li>
              <li>使用激光、喷墨等普通打印机，请选择“普通打印机”。</li>
            </ol>
          </div>
        </el-popover>
        <div class="dialog-actions">
          <el-button type="primary" @click="printDeliveryNotes">
            {{ deliveryPrintMode === 'raw' ? '发送针式打印' : '普通打印' }}
          </el-button>
          <el-button type="success" @click="exportCurrentPdf">导出当前PDF</el-button>
        </div>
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
          <div class="delivery-meta">
            <div class="delivery-meta-item">收货单位：<span>{{ note.customerName }}</span></div>
            <div class="delivery-meta-item">送货日期：<span>{{ note.deliveryDate }}</span></div>
            <div class="delivery-meta-item">送货单号：<span>{{ note.documentNo }}</span></div>
            <div class="delivery-meta-item">明细数量：<span>{{ note.items.length }} 条</span></div>
            <div class="delivery-meta-item">合计数量：<span>{{ note.totalQuantity }}</span></div>
            <div class="delivery-meta-item">总金额：<span>{{ formatAmount(note.totalAmount) }}</span></div>
          </div>
          <table class="delivery-table">
            <thead>
              <tr>
                <th>序号</th>
                <th>客户合同编号</th>
                <th>客户物料编码</th>
                <th>产品名称</th>
                <th>规格</th>
                <th>单位</th>
                <th>数量</th>
                <th>金额</th>
                <th>备注</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(item, index) in note.items" :key="`${note.documentNo}-${index}`">
                <td>{{ index + 1 }}</td>
                <td>{{ item.customerContractNo || item.contractNo || '-' }}</td>
                <td>{{ item.customerMaterialCode || '-' }}</td>
                <td>{{ item.productName }}</td>
                <td>{{ item.productSpec }}</td>
                <td>{{ item.unit || '片' }}</td>
                <td>{{ item.quantity }}</td>
                <td>{{ formatAmount(item.amount) }}</td>
                <td>{{ item.remark || '' }}</td>
              </tr>
              <tr v-for="emptyIndex in Math.max(0, 8 - note.items.length)" :key="`${note.documentNo}-empty-${emptyIndex}`" class="empty-row">
                <td>{{ note.items.length + emptyIndex }}</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
                <td>&nbsp;</td>
              </tr>
              <tr class="delivery-summary-row">
                <td colspan="6">合计</td>
                <td>{{ note.totalQuantity }}</td>
                <td>{{ formatAmount(note.totalAmount) }}</td>
                <td>&nbsp;</td>
              </tr>
            </tbody>
          </table>
          <div class="delivery-notes-box">
            <div class="delivery-notes-label">验收说明</div>
            <div class="delivery-notes-content">
              <p>1、收货单位收到货物后，请于48小时内核对产品名称、规格、数量，如有异议请及时反馈。</p>
              <p>2、品质检验请在到货后一周内完成，逾期未反馈视为验收合格。</p>
            </div>
          </div>
          <div class="signature-area">
            <div>发货人：{{ note.shipper }}</div>
            <div>收货人：</div>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, computed, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { pendingShipment, markShipment } from '@/api/production'
import { useUserStore } from '@/stores/user'
import dayjs from 'dayjs'
import {
  exportA5LandscapePdfFromHtml,
  printA5LandscapeHtml,
  printDeliveryRawPrn
} from '@/utils/dispatchPrint'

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
  unitPrice: number
  amount: number
  remark?: string
}

type DeliveryNote = {
  documentNo: string
  customerName: string
  receiverName: string
  deliveryDate: string
  shipper: string
  totalQuantity: number
  totalAmount: number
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
const deliveryPrintMode = ref<'raw' | 'browser'>('raw')
const loading = ref(false)
const shipperName = ref('')
const selectedDate = ref<string | undefined>(dayjs().format('YYYY-MM-DD'))
const selectedDateDisplay = computed(() => selectedDate.value ? dayjs(selectedDate.value).format('YYYY/MM/DD') : '')
const currentDeliveryNote = computed(() => (
  deliveryNotes.value.find(note => note.documentNo === activeDocumentNo.value) || deliveryNotes.value[0]
))
const visibleDeliveryNotes = computed(() => currentDeliveryNote.value ? [currentDeliveryNote.value] : [])

const sumQuantity = (rows: ShipmentRow[]) => rows.reduce((total, row) => total + Number(row.quantity || 0), 0)
const sumAmount = (rows: ShipmentRow[]) => rows.reduce((total, row) => total + Number(row.amount || 0), 0)
const formatAmount = (value: number) => Number(value || 0).toFixed(2)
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
  quantity: Number(item.quantity || 0),
  unitPrice: Number(item.unitPrice || 0),
  amount: Number(item.amount || 0),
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
  const normalizedRows = rows.map(row => {
    const quantity = Number(row.quantity || 0)
    const unitPrice = Number(row.unitPrice || 0)
    const amount = Number(row.amount || unitPrice * quantity)
    return { ...row, quantity, unitPrice, amount }
  })
  const customerName = normalizedRows[0]?.customerName || '未知客户'

  return [{
    documentNo: buildDocumentNo(0),
    customerName,
    receiverName: customerName,
    deliveryDate: dayjs().format('YYYY-MM-DD'),
    shipper: getShipperName(),
    totalQuantity: sumQuantity(normalizedRows),
    totalAmount: sumAmount(normalizedRows),
    items: normalizedRows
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

const deliveryPrintStyle = `
  @page { size: A5 landscape; margin: 6mm; }
  html, body { margin: 0; padding: 0; color: #111827; font-family: SimSun, 'Microsoft YaHei', sans-serif; background: #fff; }
  .delivery-print-area { background: #fff; padding: 0; }
  .delivery-note { width: 188mm; min-height: 128mm; margin: 0 auto; padding: 6mm 7mm 5mm; box-sizing: border-box; page-break-after: always; break-after: page; background: #fff; }
  .delivery-note:last-child { page-break-after: auto; break-after: auto; }
  .delivery-header { text-align: center; margin-bottom: 10px; }
  .delivery-header h1 { margin: 0 0 6px; font-size: 17px; font-weight: 700; letter-spacing: 1px; }
  .delivery-header h2 { margin: 0; font-size: 16px; font-weight: 700; letter-spacing: 8px; }
  .delivery-meta { display: flex; align-items: center; justify-content: space-between; gap: 14px; margin-bottom: 10px; font-size: 11px; font-weight: 700; line-height: 1.5; white-space: nowrap; }
  .delivery-meta-item { flex: 0 0 auto; }
  .delivery-meta-item span { font-weight: 600; }
  .delivery-table { width: 100%; border-collapse: collapse; table-layout: fixed; font-size: 10px; }
  .delivery-table th, .delivery-table td { border: 1px solid #111827; padding: 4px 3px; text-align: center; word-break: break-all; vertical-align: middle; }
  .delivery-table th { font-weight: 700; background: #f8fafc; }
  .delivery-table th:nth-child(1) { width: 6%; }
  .delivery-table th:nth-child(2) { width: 15%; }
  .delivery-table th:nth-child(3) { width: 16%; }
  .delivery-table th:nth-child(4) { width: 16%; }
  .delivery-table th:nth-child(5) { width: 16%; }
  .delivery-table th:nth-child(6) { width: 12%; }
  .delivery-table th:nth-child(7) { width: 8%; }
  .delivery-table th:nth-child(8) { width: 9%; }
  .delivery-table th:nth-child(9) { width: 12%; }
  .delivery-table tbody tr { height: 24px; }
  .delivery-summary-row td { font-weight: 700; }
  .empty-row td { color: transparent; }
  .delivery-notes-box { display: grid; grid-template-columns: 36px 1fr; margin-top: 8px; border: 1px solid #111827; font-size: 10px; }
  .delivery-notes-label { display: flex; align-items: center; justify-content: center; border-right: 1px solid #111827; font-weight: 700; writing-mode: vertical-rl; text-orientation: upright; letter-spacing: 2px; }
  .delivery-notes-content { padding: 4px 6px; line-height: 1.55; }
  .delivery-notes-content p { margin: 0; }
  .signature-area { display: flex; justify-content: space-between; margin-top: 10px; padding: 0 10px; font-size: 12px; font-weight: 700; }
  .signature-area div { min-width: 40%; }
`

const printDeliveryNotes = async () => {
  if (!currentDeliveryNote.value) {
    ElMessage.warning('未找到当前送货单，无法执行打印')
    return
  }

  await nextTick()

  if (deliveryPrintMode.value === 'raw') {
    try {
      await printDeliveryRawPrn(deliveryNotes.value)
      ElMessage.success('南天针式 RAW 打印任务已发送')
    } catch (error: any) {
      ElMessage.error(error.message || '南天针式 RAW 打印失败，请检查本地打印代理和打印机连接')
    }
    return
  }

  const printArea = document.querySelector('.delivery-print-area')
  if (!printArea || !printArea.innerHTML.trim()) {
    ElMessage.warning('未找到普通打印内容，请重新打开送货单预览')
    return
  }

  try {
    await printA5LandscapeHtml({
      innerHtml: printArea.innerHTML,
      title: '送货单打印',
      styles: deliveryPrintStyle,
      rootClass: 'delivery-print-area'
    })
  } catch (error: any) {
    ElMessage.error(error.message || '普通打印失败，请检查浏览器弹窗和打印机设置')
  }
}

const exportCurrentPdf = async () => {
  const currentNote = currentDeliveryNote.value
  if (!currentNote) {
    ElMessage.warning('未找到当前送货单，无法导出 PDF')
    return
  }

  await nextTick()

  const printArea = document.querySelector('.delivery-print-area')
  if (!printArea || !printArea.innerHTML.trim()) {
    ElMessage.warning('未找到打印内容，无法导出 PDF')
    return
  }

  try {
    await exportA5LandscapePdfFromHtml({
      innerHtml: printArea.innerHTML,
      title: `送货单 ${currentNote.documentNo}`,
      filename: `${currentNote.documentNo || '送货单'}.pdf`,
      styles: deliveryPrintStyle,
      rootClass: 'delivery-print-area',
      output: 'save'
    })
  } catch (error: any) {
    ElMessage.error(error.message || '送货单 PDF 导出失败，请检查当前单据内容')
  }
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
  width: 740px;
  min-height: 520px;
  margin: 0 auto 20px;
  padding: 20px 24px 18px;
  background: #fff;
  color: #111827;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
}
.delivery-header {
  text-align: center;
  margin-bottom: 12px;
}
.delivery-header h1 {
  margin: 0 0 6px;
  font-size: 18px;
  font-weight: 900;
  letter-spacing: 1px;
}
.delivery-header h2 {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 8px;
}
.delivery-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 10px;
  font-size: 11px;
  font-weight: 700;
  line-height: 1.5;
  white-space: nowrap;
}
.delivery-meta-item {
  flex: 0 0 auto;
}
.delivery-meta-item span {
  font-weight: 600;
}
.delivery-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 10px;
}
.delivery-table th,
.delivery-table td {
  border: 1px solid #111827;
  padding: 4px 3px;
  text-align: center;
  word-break: break-all;
  vertical-align: middle;
}
.delivery-table th {
  font-weight: 700;
  background: #f8fafc;
}
.delivery-table th:nth-child(1) {
  width: 6%;
}
.delivery-table th:nth-child(2) {
  width: 15%;
}
.delivery-table th:nth-child(3) {
  width: 16%;
}
.delivery-table th:nth-child(4) {
  width: 16%;
}
.delivery-table th:nth-child(5) {
  width: 16%;
}
.delivery-table th:nth-child(6) {
  width: 12%;
}
.delivery-table th:nth-child(7) {
  width: 8%;
}
.delivery-table th:nth-child(8) {
  width: 9%;
}
.delivery-table th:nth-child(9) {
  width: 12%;
}
.delivery-table tbody tr {
  height: 24px;
}
.delivery-summary-row td {
  font-weight: 700;
}
.empty-row td {
  color: transparent;
}
.delivery-notes-box {
  display: grid;
  grid-template-columns: 36px 1fr;
  margin-top: 8px;
  border: 1px solid #111827;
  font-size: 10px;
}
.delivery-notes-label {
  display: flex;
  align-items: center;
  justify-content: center;
  border-right: 1px solid #111827;
  font-weight: 700;
  writing-mode: vertical-rl;
  text-orientation: upright;
  letter-spacing: 2px;
}
.delivery-notes-content {
  padding: 4px 6px;
  line-height: 1.55;
}
.delivery-notes-content p {
  margin: 0;
}
.signature-area {
  display: flex;
  justify-content: space-between;
  margin-top: 10px;
  padding: 0 10px;
  font-size: 12px;
  font-weight: 700;
}
.signature-area div {
  min-width: 40%;
}
@media print {
  :global(@page) {
    size: A5 landscape;
    margin: 6mm;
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
    width: 188mm;
    min-height: 128mm;
    margin: 0 auto;
    padding: 6mm 7mm 5mm;
    box-shadow: none;
    overflow: hidden;
  }
  .delivery-header {
    margin-bottom: 10px;
  }
  .delivery-header h1 {
    margin-bottom: 6px;
    font-size: 17px;
  }
  .delivery-header h2 {
    font-size: 16px;
    letter-spacing: 8px;
  }
  .delivery-meta {
    gap: 4px 18px;
    margin-bottom: 10px;
    font-size: 11px;
  }
  .delivery-table {
    font-size: 10px;
  }
  .delivery-table th,
  .delivery-table td {
    padding: 4px 3px;
  }
  .delivery-table tbody tr {
    height: 24px;
  }
  .delivery-notes-box {
    grid-template-columns: 36px 1fr;
    margin-top: 8px;
    font-size: 10px;
  }
  .delivery-notes-content {
    padding: 4px 6px;
    line-height: 1.55;
  }
  .signature-area {
    margin-top: 10px;
    padding: 0 10px;
    font-size: 12px;
  }
}
</style>
