<template>
  <div class="stock-out-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title-block">
          <div class="page-title">{{ pageTitle }}</div>
        </div>
        <div class="header-actions">
          <el-button type="success" @click="handleExport">
            <el-icon><Download /></el-icon> 导出 Excel
          </el-button>
        </div>
      </div>

      <!-- 查询区 -->
      <div class="query-section">
        <el-form :model="searchForm" label-width="80px" label-position="right">
          <el-row :gutter="20">
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="规格(mm)">
                <el-select
                  v-model="searchForm.specification"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in specificationOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="材料名称">
                <el-select
                  v-model="searchForm.materialName"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in materialNameOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="产品类型">
                <el-select
                  v-model="searchForm.productType"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in productTypeOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="生产单号">
                <el-input v-model="searchForm.workOrderNo" placeholder="输入生产单号" clearable @keyup.enter="handleSearch" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row class="mt-20 flex-end">
            <el-button type="primary" icon="Search" @click="handleSearch" class="mobile-full-width">查询</el-button>
            <el-button icon="Refresh" @click="resetSearch" class="mobile-full-width">重置</el-button>
          </el-row>
        </el-form>
      </div>

      <!-- 表格区域 -->
      <div class="table-section">
        <div class="delivery-toolbar">
        <div class="delivery-toolbar-info">
          {{ isReturnMode ? `当前可退库产品 ${stockOutList.length} 条` : `已选择 ${selectedRows.length} 条出库记录` }}
        </div>
        <div v-if="!isReturnMode" class="delivery-toolbar-actions">
          <el-button type="primary" :disabled="selectedRows.length !== 1" @click="handleSelectedDeliveryPreview">
            打印送货单
          </el-button>
          <el-button type="success" :disabled="selectedRows.length === 0" @click="handleBatchDeliveryNote">
            批量打印送货单
          </el-button>
        </div>
      </div>
        <el-table
          v-loading="loading"
          :data="stockOutList"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" fixed="left" />
          <el-table-column prop="workOrderNo" label="生产单号" width="140" fixed />
          <el-table-column prop="stockInNo" label="入库单号" width="140" />
          <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
          <el-table-column prop="customerMaterialCode" label="客户物料编码" width="140" />
          <el-table-column prop="internalMaterialCode" label="我司物料编码" width="140" />
          <el-table-column prop="customerCode" label="客户编码" width="140" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="100">
            <template #default="{ row }">
              {{ getProductTypeName(row.productType) }}
            </template>
          </el-table-column>
          <el-table-column prop="specification" label="规格(mm)" width="120" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inventoryQuantity" label="库存数量" width="100">
            <template #default="{ row }">
              <b :style="{ color: row.inventoryQuantity < 50 ? '#f56c6c' : 'inherit' }">{{ row.inventoryQuantity }}</b>
            </template>
          </el-table-column>

          <el-table-column label="操作" width="180" fixed="right">
            <template #default="scope">
              <div class="operation-actions">
                <el-button
                  v-if="!isReturnMode"
                  type="primary"
                  size="small"
                  :disabled="Number(scope.row.inventoryQuantity || 0) <= 0"
                  @click="openOutboundDialog(scope.row)"
                >出库</el-button>
                <el-button
                  v-else
                  type="danger"
                  size="small"
                  :disabled="!canReturn(scope.row)"
                  @click="openReturnDialog(scope.row)"
                >退库</el-button>
                <el-dropdown trigger="click" @command="command => handleRowCommand(command, scope.row)">
                  <el-button size="small" plain>
                    更多<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item v-if="!isReturnMode" command="return" :disabled="!canReturn(scope.row)">退库</el-dropdown-item>
                      <el-dropdown-item v-if="!isReturnMode" command="delivery" :disabled="!canPreviewDelivery(scope.row)">预览送货单</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>

          <!-- 信息列 -->
          <el-table-column prop="customer" label="客户" width="120" />
          <el-table-column prop="outboundQuantity" label="领用数量(PCS)" width="120" />
          <el-table-column prop="price" label="价格" width="100" />
          <el-table-column prop="receiver" label="领用人" width="100" />
          <el-table-column prop="outboundOperator" label="出库人" width="100" />
          <el-table-column prop="outboundDate" label="领用日期" width="120" />
          <el-table-column prop="outboundOrderNo" label="出库单号" width="140" />
          <el-table-column prop="returnQuantity" label="退库数量" width="100" />
          <el-table-column prop="returnOperator" label="退库人" width="100" />
          <el-table-column prop="returnDate" label="退库日期" width="120" />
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
      </div>
    </el-card>

    <!-- 出库弹窗 -->
    <el-dialog
      v-model="outboundDialogVisible"
      title="产品出库录入"
      width="450px"
      append-to-body
      class="styled-dialog"
    >
      <el-form :model="outboundForm" label-width="100px" label-position="right">
        <el-form-item label="生产单号">
          <el-input :model-value="currentRow?.workOrderNo" disabled />
        </el-form-item>
        <el-form-item label="当前库存">
          <el-input :model-value="currentRow?.inventoryQuantity" disabled />
        </el-form-item>
        <el-form-item label="对应客户" required>
          <el-input v-model="outboundForm.customer" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="出库数量" required>
          <el-input-number v-model="outboundForm.quantity" :min="1" :max="currentRow?.inventoryQuantity" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="outboundDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitting" @click="handleOutboundSubmit">确认出库</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 退库弹窗 -->
    <el-dialog
      v-model="returnDialogVisible"
      title="产品退库录入"
      width="450px"
      append-to-body
      class="styled-dialog"
    >
      <el-form :model="returnForm" label-width="100px" label-position="right">
        <el-form-item label="原出库单号">
          <el-input :model-value="currentRow?.latestStockOutNo || currentRow?.outboundOrderNo || '-'" disabled />
        </el-form-item>
        <el-form-item label="退库说明">
          <el-alert title="当前可退数量已扣减历史退库数量。" type="info" :closable="false" show-icon />
        </el-form-item>
        <el-form-item label="可退数量">
          <el-input :model-value="currentRow?.remainingReturnQuantity || currentRow?.outboundQuantity || 0" disabled />
        </el-form-item>
        <el-form-item label="退库数量" required>
          <el-input-number v-model="returnForm.quantity" :min="1" :max="Number(currentRow?.remainingReturnQuantity || currentRow?.outboundQuantity || 1)" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="returnDialogVisible = false">取消</el-button>
          <el-button type="danger" :loading="submitting" @click="handleReturnSubmit">确认退库</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 送货单弹窗 -->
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
          <div class="delivery-meta">
            <div class="delivery-meta-item">收货单位：<span>{{ note.customerName }}</span></div>
            <div class="delivery-meta-item">送货日期：<span>{{ note.deliveryDate }}</span></div>
            <div class="delivery-meta-item">送货单号：<span>{{ note.documentNo }}</span></div>
            <div class="delivery-meta-item">明细数量：<span>{{ note.items.length }} 条</span></div>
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
                <td>{{ item.unit || 'PCS' }}</td>
                <td>{{ item.quantity }}</td>
                <td>{{ item.remark || '' }}</td>
              </tr>
              <tr v-for="emptyIndex in Math.max(0, 9 - note.items.length)" :key="`${note.documentNo}-empty-${emptyIndex}`" class="empty-row">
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
import { ref, reactive, onMounted, computed, nextTick } from 'vue'
import { useRoute } from 'vue-router'
import { ArrowDown, Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productAvailableStock, productStockOutCreate, productStockOutList, productStockOutReturns, productStockReturnCreate } from '@/api/stock'
import { useUserStore } from '@/stores/user'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'
import html2pdf from 'html2pdf.js'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'
import dayjs from 'dayjs'

const userStore = useUserStore()
const route = useRoute()
const productTypeDict = useDict('product_type')

const isReturnMode = computed(() => route.name === 'ProductStockReturn')
const pageTitle = computed(() => isReturnMode.value ? '产品退库' : '产品出库')
const pageSubtitle = computed(() => isReturnMode.value
  ? '客户退货请走产品退库，退库后产品库存增加。'
  : '产品出库用于成品发货；客户退货请走产品退库，不要和生产退库、材料退库混用。')

const searchForm = reactive({
  workOrderNo: '',
  specification: '',
  materialName: '',
  productType: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const submitting = ref(false)

interface StockOutItem {
  id?: number
  stock_in_id?: number
  productId?: number
  productCode: string
  workOrderNo: string
  stockInNo: string
  purchaseOrderNo: string
  customerMaterialCode: string
  internalMaterialCode: string
  customerCode: string
  materialName: string
  productType: string
  specification: string
  unit: string
  inventoryQuantity: number
  availableStockId?: number
  latestStockOutId?: number
  latestStockOutNo?: string
  latestOutQuantity?: number
  remainingReturnQuantity?: number
  latestOutStatus?: string
  
  // 出库信息
  customer: string
  outboundQuantity: string
  price: string
  receiver: string
  outboundOperator: string
  outboundDate: string
  outboundOrderNo: string
  
  // 退库信息
  returnQuantity: string
  returnOperator: string
  returnDate: string
  outboundSortTime?: number
}

// 送货单相关类型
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

const stockOutList = ref<StockOutItem[]>([])

const getProductTypeName = (type: string) => getProductTypeLabel(productTypeDict.value, type, '-')

const buildOptions = (values: string[], labelFormatter?: (value: string) => string) => {
  return Array.from(new Set(values.filter(Boolean))).map(value => ({
    label: labelFormatter ? labelFormatter(value) : value,
    value
  }))
}

const specificationOptions = computed(() => buildOptions(stockOutList.value.map(item => item.specification)))
const materialNameOptions = computed(() => buildOptions(stockOutList.value.map(item => item.materialName)))
const productTypeOptions = computed(() => buildOptions(stockOutList.value.map(item => item.productType), getProductTypeName))

// 弹窗相关
const outboundDialogVisible = ref(false)
const returnDialogVisible = ref(false)
const currentRow = ref<StockOutItem | null>(null)

// 送货单相关状态
const deliveryNotes = ref<DeliveryNote[]>([])
const activeDocumentNo = ref('')
const deliveryDialogVisible = ref(false)
const shipperName = ref('')
const visibleDeliveryNotes = computed(() => deliveryNotes.value)
const selectedRows = ref<StockOutItem[]>([])
const deliveryPrintStyle = `
  @page { size: A5 landscape; margin: 6mm; }
  html, body { margin: 0; padding: 0; color: #111827; font-family: SimSun, 'Microsoft YaHei', sans-serif; background: #fff; }
  .delivery-print-area { background: #fff; padding: 0; }
  .delivery-note { width: 188mm; min-height: 128mm; margin: 0 auto; padding: 6mm 7mm 5mm; box-sizing: border-box; page-break-after: always; background: #fff; }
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
  .empty-row td { color: transparent; }
  .delivery-notes-box { display: grid; grid-template-columns: 36px 1fr; margin-top: 8px; border: 1px solid #111827; font-size: 10px; }
  .delivery-notes-label { display: flex; align-items: center; justify-content: center; border-right: 1px solid #111827; font-weight: 700; writing-mode: vertical-rl; text-orientation: upright; letter-spacing: 2px; }
  .delivery-notes-content { padding: 4px 6px; line-height: 1.55; }
  .delivery-notes-content p { margin: 0; }
  .signature-area { display: flex; justify-content: space-between; margin-top: 10px; padding: 0 10px; font-size: 12px; font-weight: 700; }
  .signature-area div { min-width: 40%; }
`

const handleSelectionChange = (rows: StockOutItem[]) => {
  selectedRows.value = rows
}

const outboundForm = reactive({
  customer: '',
  quantity: 0
})

const returnForm = reactive({
  quantity: 0
})

const handleRowCommand = (command: string, row: StockOutItem) => {
  if (command === 'outbound') {
    openOutboundDialog(row)
    return
  }
  if (command === 'return') {
    openReturnDialog(row)
    return
  }
  if (command === 'delivery' && !isReturnMode.value) {
    previewDeliveryNote(row)
  }
}

const normalizeDate = (value: string) => value && dayjs(value).isValid() ? dayjs(value).format('YYYY-MM-DD') : ''

const mapStockOutRow = (item: any): StockOutItem => ({
  id: item.stock_out_id,
  stock_in_id: item.stock_in_id || item.id,
  productId: item.product_id || 0,
  productCode: item.product_code || '',
  workOrderNo: item.production_no || '',
  stockInNo: item.stock_in_no || '',
  purchaseOrderNo: item.purchase_order_no || '',
  customerMaterialCode: item.customer_material_no || '',
  internalMaterialCode: item.material_code || item.product_code || '',
  customerCode: item.customer_code || '',
  materialName: item.material_name || '',
  productType: item.product_type || '',
  specification: item.specification || '',
  unit: item.unit || 'PCS',
  inventoryQuantity: Number(item.stock_quantity || 0),
  availableStockId: item.id,
  customer: item.customer || item.customer_name || item.customer_code || '',
  outboundQuantity: item.out_quantity != null ? String(item.out_quantity) : '',
  price: item.price != null ? String(item.price) : '',
  receiver: item.recipient?.employee_name || '',
  outboundOperator: item.out_person?.employee_name || '',
  outboundDate: normalizeDate(item.out_date || item.stock_in_date),
  outboundOrderNo: item.stock_out_no || '',
  returnQuantity: '',
  returnOperator: '',
  returnDate: '',
  outboundSortTime: item.out_date || item.stock_in_date ? dayjs(item.out_date || item.stock_in_date).valueOf() : 0
})

const attachLatestStockOut = async (row: StockOutItem, outRows: any[]): Promise<StockOutItem> => {
  const matchedRows = outRows
    .filter(item => Number(item.stock_in_id) === Number(row.stock_in_id))
    .sort((a, b) => dayjs(b.out_date || b.CreatedAt).valueOf() - dayjs(a.out_date || a.CreatedAt).valueOf())
  const latest = matchedRows[0]
  if (!latest) return row

  row.id = latest.stock_out_id
  row.latestStockOutId = latest.stock_out_id
  row.latestStockOutNo = latest.stock_out_no || ''
  row.latestOutQuantity = Number(latest.out_quantity || 0)
  row.latestOutStatus = latest.out_status || ''
  row.customer = latest.customer || row.customer
  row.outboundQuantity = latest.out_quantity != null ? String(latest.out_quantity) : row.outboundQuantity
  row.price = latest.price != null ? String(latest.price) : row.price
  row.receiver = latest.recipient?.employee_name || row.receiver
  row.outboundOperator = latest.out_person?.employee_name || row.outboundOperator
  row.outboundDate = normalizeDate(latest.out_date) || row.outboundDate
  row.outboundOrderNo = latest.stock_out_no || row.outboundOrderNo
  row.outboundSortTime = dayjs(latest.out_date || latest.CreatedAt).valueOf()

  const returnsRes = await productStockOutReturns(latest.stock_out_id)
  const returns = returnsRes.code === 200 ? returnsRes.data || [] : []
  const returnedQuantity = returns.reduce((sum: number, item: any) => sum + Number(item.return_quantity || 0), 0)
  const latestReturn = [...returns].sort((a, b) => dayjs(b.return_date || b.CreatedAt).valueOf() - dayjs(a.return_date || a.CreatedAt).valueOf())[0]

  row.remainingReturnQuantity = Math.max(Number(latest.out_quantity || 0) - returnedQuantity, 0)
  row.returnQuantity = returnedQuantity ? String(returnedQuantity) : ''
  row.returnOperator = latestReturn?.return_person?.employee_name || ''
  row.returnDate = latestReturn ? normalizeDate(latestReturn.return_date) : ''

  return row
}

const canReturn = (row: StockOutItem) => Boolean((row.latestStockOutId || row.id) && row.latestOutStatus === 'completed' && Number(row.remainingReturnQuantity || 0) > 0)

const canPreviewDelivery = (row: StockOutItem) => Number(row.outboundQuantity) > 0

const sortStockOutListByOutboundTime = (rows: StockOutItem[]) => {
  return [...rows].sort((a, b) => {
    const aTime = Number(a.outboundSortTime || 0)
    const bTime = Number(b.outboundSortTime || 0)

    if (aTime === bTime) {
      return String(b.outboundOrderNo || '').localeCompare(String(a.outboundOrderNo || ''))
    }

    if (!aTime) return 1
    if (!bTime) return -1
    return bTime - aTime
  })
}

const fetchList = async () => {
  loading.value = true
  try {
    const params = {
      production_no: searchForm.workOrderNo,
      specification: searchForm.specification,
      material_name: searchForm.materialName,
      product_type: searchForm.productType
    }
    const outRes = await productStockOutList(params)
    const outRows = outRes.code === 200 ? outRes.data || [] : []

    if (isReturnMode.value) {
      const completedRows = outRows.filter((item: any) => item.out_status === 'completed')
      const returnRows = await Promise.all(completedRows.map((item: any) => attachLatestStockOut(mapStockOutRow(item), [item])))
      const filteredRows = returnRows.filter(row => Number(row.remainingReturnQuantity || 0) > 0)
      stockOutList.value = sortStockOutListByOutboundTime(filteredRows)
      total.value = stockOutList.value.length
      return
    }

    const stockRes = await productAvailableStock(params)
    if (stockRes.code === 200) {
      const mergedRows = await Promise.all((stockRes.data || []).map((item: any) => attachLatestStockOut(mapStockOutRow(item), outRows)))
      stockOutList.value = sortStockOutListByOutboundTime(mergedRows)
      total.value = stockOutList.value.length
    } else {
      ElMessage.error(stockRes.message || '获取列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  if (route.query.productionNo || route.query.workOrderNo || route.query.materialName || route.query.specification || route.query.productType) {
    searchForm.workOrderNo = String(route.query.productionNo || route.query.workOrderNo || '')
    searchForm.materialName = String(route.query.materialName || '')
    searchForm.specification = String(route.query.specification || '')
    searchForm.productType = String(route.query.productType || '')
  }
  fetchList()
})

const handleSearch = () => {
  fetchList()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    workOrderNo: '',
    specification: '',
    materialName: '',
    productType: ''
  })
  handleSearch()
}

// 送货单相关方法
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

const openDeliveryDialog = (rows: ShipmentRow[], outboundOrderNo?: string) => {
  const defaultShipper = getShipperName()
  shipperName.value = defaultShipper
  
  const customers = Array.from(new Set(rows.map(row => row.customerName || '未知客户')))
  const customerName = customers.length === 1 ? customers[0] || '未知客户' : '多客户汇总'
  const receiverName = customers.length === 1 ? customers[0] || '未知客户' : '见明细收货单位'

  deliveryNotes.value = [{
    documentNo: outboundOrderNo || buildDocumentNo(0),
    customerName,
    receiverName,
    deliveryDate: dayjs().format('YYYY-MM-DD'),
    shipper: defaultShipper,
    items: rows
  }]
  activeDocumentNo.value = deliveryNotes.value[0]?.documentNo || ''
  deliveryDialogVisible.value = true
}

const printDeliveryNotes = async () => {
  await nextTick()
  const printArea = document.querySelector('.delivery-print-area')
  if (!printArea || !printArea.innerHTML.trim()) {
    ElMessage.warning('未找到送货单内容，请重新打开预览后再打印')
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
  <title>送货单打印</title>
  <style>${deliveryPrintStyle}</style>
</head>
<body>
  <div class="delivery-print-area">${printArea.innerHTML}</div>
</body>
</html>`)
  printWindow.document.close()
  printWindow.focus()
  setTimeout(() => {
    printWindow.print()
  }, 300)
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
    jsPDF: { unit: 'mm', format: 'a5', orientation: 'landscape' }
  }).from(target).save()
}

const openOutboundDialog = (row: StockOutItem) => {
  const inventoryQuantity = Number(row.inventoryQuantity || 0)
  if (inventoryQuantity <= 0) {
    ElMessage.warning('当前记录没有可出库库存')
    return
  }
  currentRow.value = row
  outboundForm.customer = row.customer || ''
  outboundForm.quantity = 1
  outboundDialogVisible.value = true
}

const handleOutboundSubmit = async () => {
  if (!currentRow.value || submitting.value) return
  const quantity = Number(outboundForm.quantity || 0)
  const inventoryQuantity = Number(currentRow.value.inventoryQuantity || 0)
  if (!outboundForm.customer || quantity < 1) {
    ElMessage.warning('请填写完整出库信息')
    return
  }
  if (quantity > inventoryQuantity) {
    ElMessage.warning(`出库数量不能超过当前库存 ${inventoryQuantity}`)
    return
  }
  if (!currentRow.value.stock_in_id) {
    ElMessage.warning('当前库存记录缺少入库来源，暂时无法出库')
    return
  }
  
  submitting.value = true
  try {
    const payload = {
      stock_in_id: currentRow.value.stock_in_id || 0,
      production_no: currentRow.value.workOrderNo,
      stock_in_no: currentRow.value.stockInNo,
      purchase_order_no: currentRow.value.purchaseOrderNo,
      customer_code: currentRow.value.customerCode,
      product_id: currentRow.value.productId || 0,
      product_code: currentRow.value.productCode,
      material_code: currentRow.value.internalMaterialCode || currentRow.value.productCode,
      material_name: currentRow.value.materialName,
      product_type: currentRow.value.productType,
      specification: currentRow.value.specification,
      unit: currentRow.value.unit,
      stock_quantity: Number(currentRow.value.inventoryQuantity || 0),
      price: Number(currentRow.value.price || 0),
      out_quantity: quantity,
      customer: outboundForm.customer
    }
    const res = await productStockOutCreate(payload)
    if (res.code === 200) {
      ElMessage.success('出库成功')
      outboundDialogVisible.value = false
      fetchList()
      
      // 生成送货单并展示打印预览
      const shipmentRow: ShipmentRow = {
        deliveryDate: dayjs().format('YYYY-MM-DD'),
        customerName: outboundForm.customer,
        productionOrderNo: currentRow.value.workOrderNo,
        contractNo: currentRow.value.purchaseOrderNo || '',
        customerContractNo: currentRow.value.purchaseOrderNo || '',
        customerMaterialCode: currentRow.value.customerMaterialCode,
        productName: currentRow.value.materialName,
        productSpec: currentRow.value.specification,
        unit: currentRow.value.unit,
        quantity
      }
      openDeliveryDialog([shipmentRow], res.data?.stock_out_no)
    } else {
      ElMessage.error(res.message || '出库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '出库报错')
  } finally {
    submitting.value = false
  }
}

// 打开退库弹窗
const openReturnDialog = (row: StockOutItem) => {
  if (!canReturn(row)) {
    ElMessage.warning('当前记录没有可退数量，或出库单尚未完成')
    return
  }
  currentRow.value = row
  returnForm.quantity = 1
  returnDialogVisible.value = true
}

// 提交退库
const handleReturnSubmit = async () => {
  if (!currentRow.value || submitting.value) return
  const quantity = Number(returnForm.quantity || 0)
  const remainingQty = Number(currentRow.value.remainingReturnQuantity || currentRow.value.outboundQuantity || 0)
  const stockOutId = Number(currentRow.value.latestStockOutId || currentRow.value.id || 0)

  if (!stockOutId) {
    ElMessage.warning('当前记录缺少原出库单，暂时无法退库')
    return
  }
  if (quantity < 1) {
    ElMessage.warning('请填写退库数量')
    return
  }
  if (quantity > remainingQty) {
    ElMessage.warning(`退库数量不能超过可退数量 ${remainingQty}`)
    return
  }

  submitting.value = true
  try {
    const payload = {
      stock_out_id: stockOutId,
      return_quantity: quantity,
      return_person_id: Number(userStore.userInfo?.employee_id || userStore.userInfo?.id || 0),
      return_date: dayjs().format('YYYY-MM-DD'),
      remark: `产品退库，原出库单号：${currentRow.value.latestStockOutNo || currentRow.value.outboundOrderNo || ''}`
    }
    const res = await productStockReturnCreate(payload)
    if (res.code === 200) {
      ElMessage.success('退库成功')
      returnDialogVisible.value = false
      await fetchList()
    } else {
      ElMessage.error(res.message || '退库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '退库报错')
  } finally {
    submitting.value = false
  }
}

const buildShipmentRow = (row: StockOutItem): ShipmentRow => ({
  deliveryDate: row.outboundDate || dayjs().format('YYYY-MM-DD'),
  customerName: row.customer || '未知客户',
  productionOrderNo: row.workOrderNo,
  contractNo: row.purchaseOrderNo || '',
  customerContractNo: row.purchaseOrderNo || '',
  customerMaterialCode: row.customerMaterialCode,
  productName: row.materialName,
  productSpec: row.specification,
  unit: row.unit,
  quantity: Number(row.outboundQuantity) || 0
})

const previewDeliveryNote = (row: StockOutItem) => {
  openDeliveryDialog([buildShipmentRow(row)], row.outboundOrderNo)
}

const handleSelectedDeliveryPreview = () => {
  if (selectedRows.value.length !== 1) {
    ElMessage.warning('请选择一条出库记录后再打印送货单')
    return
  }
  const row = selectedRows.value[0]
  if (!row) {
    ElMessage.warning('请选择一条出库记录后再打印送货单')
    return
  }
  previewDeliveryNote(row)
}

const handleBatchDeliveryNote = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先勾选需要生成送货单的记录')
    return
  }

  const shipmentRows: ShipmentRow[] = selectedRows.value.map(buildShipmentRow)
  openDeliveryDialog(shipmentRows)
}

const handleExport = async () => {
  const exportData = stockOutList.value.map(item => ({
    ...item,
    productType: getProductTypeName(item.productType)
  }))

  if (!exportData.length) {
    ElMessage.warning('当前没有可导出的数据')
    return
  }

  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet(pageTitle.value)
  sheet.columns = [
    { header: '生产单号', key: 'workOrderNo', width: 18 },
    { header: '入库单号', key: 'stockInNo', width: 18 },
    { header: '采购单号', key: 'purchaseOrderNo', width: 18 },
    { header: '客户物料编码', key: 'customerMaterialCode', width: 18 },
    { header: '我司物料编码', key: 'internalMaterialCode', width: 18 },
    { header: '客户编码', key: 'customerCode', width: 18 },
    { header: '材料名称', key: 'materialName', width: 20 },
    { header: '产品类型', key: 'productType', width: 16 },
    { header: '规格(mm)', key: 'specification', width: 18 },
    { header: '单位', key: 'unit', width: 10 },
    { header: '库存数量', key: 'inventoryQuantity', width: 12 },
    { header: '出库数量', key: 'outboundQuantity', width: 12 },
    { header: '出库单号', key: 'outboundOrderNo', width: 20 },
    { header: '出库日期', key: 'outboundDate', width: 14 },
    { header: '退库数量', key: 'returnQuantity', width: 12 },
    { header: '可退数量', key: 'remainingReturnQuantity', width: 12 },
    { header: '退库日期', key: 'returnDate', width: 14 }
  ]
  stockOutList.value.forEach(row => {
    sheet.addRow({
      ...row,
      productType: getProductTypeName(row.productType),
      remainingReturnQuantity: row.remainingReturnQuantity ?? ''
    })
  })
  sheet.getRow(1).font = { bold: true }
  sheet.eachRow(row => {
    row.eachCell(cell => {
      cell.alignment = { vertical: 'middle', horizontal: 'center', wrapText: true }
    })
  })
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), `${pageTitle.value}_${dayjs().format('YYYYMMDDHHmmss')}.xlsx`)
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  handleSearch()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  handleSearch()
}
</script>

<style scoped>
.stock-out-container {
  padding: 20px;
  background-color: var(--page-bg);
  min-height: calc(100vh - 64px);
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 22px;
}

.page-title-block {
  display: flex;
  align-items: center;
}

.page-title {
  padding-left: 14px;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.2;
  color: #1f2d3d;
  border-left: 4px solid #4f7da5;
}

.header-actions {
  display: flex;
  gap: 15px;
  align-items: center;
}

.query-section {
  margin-bottom: 24px;
  padding: 20px 24px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.table-section {
  margin-top: 20px;
}

.delivery-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 15px;
  padding: 12px 16px;
  background: #f8fafc;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}

.delivery-toolbar-info {
  color: #606266;
  font-size: 14px;
}

.delivery-toolbar-actions {
  display: flex;
  gap: 10px;
}

.operation-actions {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}

.operation-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}

.mt-20 {
  margin-top: 20px;
}

.flex-end {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  align-items: flex-end;
}

@media screen and (max-width: 768px) {
  .mobile-full-width {
    width: 100% !important;
    margin-left: 0 !important;
    margin-top: 10px;
  }
  .flex-end {
    flex-direction: column;
    align-items: stretch;
  }
}

.pagination-container {
  margin-top: 25px;
  display: flex;
  justify-content: flex-end;
}

.styled-dialog :deep(.el-dialog__header) {
  margin-right: 0;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.styled-dialog :deep(.el-dialog__body) {
  padding: 30px 20px;
}

.styled-dialog :deep(.el-dialog__footer) {
  border-top: 1px solid #f0f0f0;
  padding-top: 15px;
}

/* 移除表格滚动条 */
:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}
:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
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
  width: 900px;
  min-height: 610px;
  margin: 0 auto 20px;
  padding: 28px 34px 24px;
  background: #fff;
  color: #111827;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
}
.delivery-header {
  text-align: center;
  margin-bottom: 16px;
}
.delivery-header h1 {
  margin: 0 0 8px;
  font-size: 28px;
  font-weight: 700;
  letter-spacing: 1px;
}
.delivery-header h2 {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 10px;
}
.delivery-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 22px;
  margin-bottom: 12px;
  font-size: 16px;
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
  font-size: 14px;
}
.delivery-table th,
.delivery-table td {
  border: 1px solid #111827;
  padding: 6px 4px;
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
  height: 34px;
}
.empty-row td {
  color: transparent;
}
.delivery-notes-box {
  display: grid;
  grid-template-columns: 44px 1fr;
  margin-top: 10px;
  border: 1px solid #111827;
  font-size: 15px;
}
.delivery-notes-label {
  display: flex;
  align-items: center;
  justify-content: center;
  border-right: 1px solid #111827;
  font-weight: 700;
  writing-mode: vertical-rl;
  text-orientation: upright;
  letter-spacing: 3px;
}
.delivery-notes-content {
  padding: 6px 8px;
  line-height: 1.65;
}
.delivery-notes-content p {
  margin: 0;
}
.signature-area {
  display: flex;
  justify-content: space-between;
  margin-top: 16px;
  padding: 0 28px;
  font-size: 17px;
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
