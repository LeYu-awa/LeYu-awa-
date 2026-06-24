<template>
  <div class="stock-in-container">
    <el-card class="stock-in-card">
      <div class="stock-in-hero">
        <div>
          <div class="eyebrow">库存管理</div>
          <div class="page-title modern-title">产品入库</div>
          <div class="hero-desc">聚合订单、产品与仓库信息，快速完成产品入库登记。</div>
        </div>
        <div class="hero-actions">
          <el-upload
            ref="importUploadRef"
            class="excel-import-upload"
            accept=".xlsx,.xls"
            :auto-upload="false"
            :show-file-list="false"
            :on-change="handleImportFileChange"
          >
            <el-button type="warning" plain :loading="importing">批量导入</el-button>
          </el-upload>
          <el-button plain @click="importGuideVisible = true">使用说明</el-button>
          <el-button type="success" plain @click="downloadImportTemplate">下载模板</el-button>
          <el-button @click="handleCancel">返回</el-button>
          <el-button type="primary" size="large" @click="submitForm(stockInFormRef)">确认入库</el-button>
        </div>
      </div>

      <div class="stock-in-layout">
        <el-form
          ref="stockInFormRef"
          :model="stockInForm"
          :rules="rules"
          label-width="104px"
          class="stock-in-form"
          label-position="right"
        >
          <div class="form-section primary-section">
            <div class="section-head">
              <div>
                <div class="section-title">基础信息</div>
                <div class="section-subtitle">确定入库类型与系统单号</div>
              </div>
            </div>
            <el-row :gutter="18">
              <el-col :xs="24" :lg="8">
                <el-form-item label="入库类别" prop="category">
                  <el-radio-group v-model="stockInForm.category" class="category-tabs">
                    <el-radio-button label="self_made">自制</el-radio-button>
                    <el-radio-button label="purchased">外购</el-radio-button>
                  </el-radio-group>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="入库单号">
                  <template #label>
                    <span>入库单号</span>
                    <el-tooltip content="格式：RK + 日期 + 3位序号，例如 RK20250306001" placement="top">
                      <el-icon class="info-icon"><QuestionFilled /></el-icon>
                    </el-tooltip>
                  </template>
                  <el-input v-model="stockInForm.stockInNo" disabled placeholder="自动生成" />
                </el-form-item>
              </el-col>
            </el-row>
          </div>

          <div class="form-section">
            <div class="section-head">
              <div>
                <div class="section-title">订单关联</div>
                <div class="section-subtitle">选择生产单后自动带出产品资料，入库数量按实际待入库数量填写</div>
              </div>
            </div>
            <el-row :gutter="18">
              <el-col :xs="24" :lg="8">
                <el-form-item label="生产单号" prop="orderNo">
                  <QuickCreateSelect
                    v-model="stockInForm.orderNo"
                    :options="orderNoOptions"
                    placeholder="请选择或输入生产单号"
                    add-dialog-title="新增生产单号"
                    add-dialog-message="请输入新的生产单号"
                    @change="handleOrderChange"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="客户名称">
                  <QuickCreateSelect
                    v-model="currentOrder.customerName"
                    :options="customerNameOptions"
                    placeholder="请选择或输入客户名称"
                    add-dialog-title="新增客户名称"
                    add-dialog-message="请输入客户名称"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="产品名称">
                  <QuickCreateSelect
                    v-model="currentOrder.productName"
                    :options="productNameOptions"
                    placeholder="请选择或输入产品名称"
                    add-dialog-title="新增产品名称"
                    add-dialog-message="请输入产品名称"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="产品编码">
                  <QuickCreateSelect
                    v-model="currentOrder.productCode"
                    :options="productCodeOptions"
                    placeholder="请选择或输入产品编码"
                    add-dialog-title="新增产品编码"
                    add-dialog-message="请输入产品编码"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="规格型号">
                  <QuickCreateSelect
                    v-model="currentOrder.specification"
                    :options="specificationOptions"
                    placeholder="请选择或输入规格型号"
                    add-dialog-title="新增规格型号"
                    add-dialog-message="请输入规格型号"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="单位">
                  <QuickCreateSelect
                    v-model="currentOrder.unit"
                    :options="unitOptions"
                    placeholder="请选择或输入单位"
                    add-dialog-title="新增单位"
                    add-dialog-message="请输入单位"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="入库数量" prop="quantity">
                  <el-input-number
                    v-model="stockInForm.quantity"
                    :min="0"
                    :max="inputMaxQty"
                    class="full-input"
                    :disabled="!stockInForm.orderNo || (!isManualOrder && remainingQty <= 0)"
                  />
                  <div v-if="!isManualOrder && stockInForm.quantity >= 0" class="qty-hint">
                    合格数：{{ displayGoodQty }}，已入库：{{ displayStockedQty }}，剩余可入库：{{ remainingQty }}
                  </div>
                </el-form-item>
              </el-col>
            </el-row>
          </div>

          <div class="form-section">
            <div class="section-head">
              <div>
                <div class="section-title">仓库详情</div>
                <div class="section-subtitle">完善入库日期、经办人与备注信息</div>
              </div>
            </div>
            <el-row :gutter="18">
              <el-col :xs="24" :lg="8">
                <el-form-item label="入库日期" prop="stockDate">
                  <el-date-picker
                    v-model="stockInForm.stockDate"
                    type="date"
                    placeholder="选择日期"
                    value-format="YYYY-MM-DD"
                    class="full-input"
                    :disabled-date="disabledFutureDate"
                  />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :lg="8">
                <el-form-item label="操作员" prop="operator">
                  <QuickCreateSelect
                    v-model="stockInForm.operator"
                    :options="operatorOptions"
                    placeholder="请选择或输入操作员"
                    add-dialog-title="新增操作员"
                    add-dialog-message="请输入操作员名称"
                  />
                </el-form-item>
              </el-col>
              <el-col :span="24">
                <el-form-item label="备注" prop="remark">
                  <el-input v-model="stockInForm.remark" type="textarea" :rows="3" placeholder="请输入备注" />
                </el-form-item>
              </el-col>
            </el-row>
          </div>
        </el-form>
      </div>

      <div class="records-preview">
        <div class="table-header">
          <div class="header-left">
            <div class="section-title">
              入库明细
              <span class="current-date-span">{{ currentDate }}</span>
            </div>
            <div class="section-subtitle">便于核对最近录入的产品入库数据</div>
          </div>
          <div class="header-right">
            <el-date-picker
              v-model="searchDateRange"
              type="daterange"
              range-separator="-"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
              class="search-date-picker"
            />
            <el-button type="primary" @click="handleSearch">查询</el-button>
          </div>
        </div>
        <el-table
          :data="recentRecords"
          border
          stripe
          class="modern-table"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
          show-summary
          :summary-method="getSummaries"
        >
          <el-table-column prop="stockInNo" label="入库单号" width="180" />
          <el-table-column prop="productionNo" label="生产单号" width="160" />
          <el-table-column prop="customerName" label="客户名称" width="140" />
          <el-table-column prop="productName" label="产品名称" min-width="150" />
          <el-table-column prop="specification" label="规格(mm)" width="140" />
          <el-table-column prop="unit" label="单位" width="80" />
          <el-table-column prop="quantity" label="入库数量" width="120" />
          <el-table-column prop="operator" label="操作员" width="120" />
          <el-table-column prop="stockDate" label="入库日期" width="150" />
        </el-table>
      </div>
    </el-card>
    <el-dialog v-model="importGuideVisible" title="产品入库Excel导入说明" width="760px" top="8vh" class="import-guide-dialog">
      <div class="import-guide-panel">
        <div class="import-guide-intro">用于批量生成产品入库记录。适合车间已经完成多批产品，需要一次性登记入库时使用。导入前建议先下载模板，按模板列名填写。</div>
        <div class="import-guide-section">
          <div class="import-guide-title">支持格式</div>
          <div class="import-guide-item"><span>1</span>支持 .xlsx 和 .xls 文件。</div>
          <div class="import-guide-item"><span>2</span>只读取第一个工作表，第一行是表头，第二行开始是入库数据。</div>
          <div class="import-guide-item"><span>3</span>日期建议填写为 YYYY-MM-DD，例如 2026-05-13。</div>
        </div>
        <div class="import-guide-section">
          <div class="import-guide-title">主要列要求</div>
          <div class="import-guide-text">必填列：入库日期、生产单号、产品名称、入库数量。建议填写：客户编码/名称、产品编码、产品类型、规格型号、单位、总数量、备注、操作员。</div>
        </div>
        <div class="import-guide-section">
          <div class="import-guide-title">系统兼容的英文列名</div>
          <div class="import-guide-text">stock_in_date、production_no、customer_code、product_code、material_name、product_type、specification、unit、stock_in_quantity、total_quantity、remark、operator_name。</div>
        </div>
        <div class="import-guide-tip">入库数量必须大于 0；导入前系统会提示确认导入条数，确认后才会写入入库记录。</div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import type { FormInstance, FormRules, UploadInstance, UploadRawFile } from 'element-plus'
import { ElMessage, ElMessageBox } from 'element-plus'
import { QuestionFilled } from '@element-plus/icons-vue'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'
import dayjs from 'dayjs'
import { useRoute, useRouter } from 'vue-router'
import { productionOrderList } from '@/api/production'
import { productStockInBatchCreate, productStockInCreate, productStockInList } from '@/api/stock'
import { inspectionList } from '@/api/inspection'
import { getWorkReportList } from '@/api/dispatchOrder'
import { getEmployeeList } from '@/api/employee'
import { getProductList } from '@/api/product'
import { useUserStore } from '@/stores/user'
import QuickCreateSelect from '@/components/QuickCreateSelect.vue'
import { normalizeAssignedEmployees } from '@/utils/employee'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const stockInFormRef = ref<FormInstance>()
const importUploadRef = ref<UploadInstance>()
const importing = ref(false)
const importGuideVisible = ref(false)

interface StockInForm {
  stockInNo: string
  category: string
  dispatchNo: string
  orderNo: string
  stockDate: string
  quantity: number
  remark: string
  operator: string
}

interface DispatchOption {
  dispatchNo: string
  orderNo: string
  productName: string
  specification: string
  qualifiedQty: number
  operator: string
}

interface CurrentUserOption {
  label: string
  value: string
}

interface OrderOption {
  orderNo: string
  purchaseOrderNo: string
  customerCode: string
  customerName: string
  productId: number
  productCode: string
  productName: string
  specification: string
  unit: string
  totalQty: number
  stockedQty: number
  goodQty: number
  productType: string
  rawOrder?: any
  isManual?: boolean
}

interface SelectOption {
  label: string
  value: string | number
}

const stockInForm = reactive<StockInForm>({
  stockInNo: '',
  category: 'self_made',
  dispatchNo: '',
  orderNo: '',
  stockDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  remark: '',
  operator: ''
})

const currentUserName = computed(() => userStore.userInfo?.username || '')

const currentOrder = reactive({
  purchaseOrderNo: '',
  customerCode: '',
  customerName: '',
  productId: 0,
  productCode: '',
  productName: '',
  specification: '',
  unit: '',
  totalQty: 0,
  stockedQty: 0,
  goodQty: 0,
  productType: '',
  isManual: false
})

const routeScopedMode = ref(false)
const routeScopedGoodQty = ref(0)
const routeScopedStockedQty = ref(0)

const isManualOrder = computed(() => Boolean(currentOrder.isManual))

const displayGoodQty = computed(() => {
  if (routeScopedMode.value && routeScopedGoodQty.value > 0) return routeScopedGoodQty.value
  return currentOrder.goodQty
})

const displayStockedQty = computed(() => {
  if (routeScopedMode.value && routeScopedStockedQty.value >= 0) return routeScopedStockedQty.value
  return currentOrder.stockedQty
})

const remainingQty = computed(() => {
  if (isManualOrder.value) return Number.MAX_SAFE_INTEGER
  const goodQty = routeScopedMode.value && routeScopedGoodQty.value > 0 ? routeScopedGoodQty.value : currentOrder.goodQty
  const stockedQty = routeScopedMode.value ? routeScopedStockedQty.value : currentOrder.stockedQty
  return Math.max(0, goodQty - stockedQty)
})

const inputMaxQty = computed(() => {
  if (isManualOrder.value) return undefined
  return Math.max(0, remainingQty.value)
})

const toSelectOptions = (values: Array<string | number | undefined | null>) => {
  const seen = new Set<string>()
  const options: SelectOption[] = []
  values.forEach(value => {
    const normalized = String(value || '').trim()
    if (!normalized || seen.has(normalized)) return
    seen.add(normalized)
    options.push({ label: normalized, value: normalized })
  })
  return options
}

const userList = ref<any[]>([])
const currentUserOption = ref<CurrentUserOption | null>(null)
const recentRecords = ref<any[]>([])
const orderList = ref<OrderOption[]>([])
const dispatchOptions = ref<DispatchOption[]>([])
const globalProductList = ref<any[]>([])

const searchDateRange = ref<[string, string] | null>(null)
const currentDate = dayjs().format('YYYY-MM-DD')

const handleSearch = () => {
  fetchInitialData()
}

const getSummaries = (param: any) => {
  const { columns, data } = param
  const sums: string[] = []
  columns.forEach((column: any, index: number) => {
    if (index === 0) {
      sums[index] = '汇总'
      return
    }
    if (column.property === 'quantity') {
      const values = data.map((item: any) => Number(item[column.property]))
      if (!values.every((value: any) => Number.isNaN(value))) {
        sums[index] = `${values.reduce((prev: number, curr: number) => {
          const value = Number(curr)
          if (!Number.isNaN(value)) {
            return prev + curr
          } else {
            return prev
          }
        }, 0)}`
      } else {
        sums[index] = '0'
      }
    } else {
      sums[index] = ''
    }
  })
  return sums
}

const orderNoOptions = computed(() => toSelectOptions(orderList.value.map(item => item.orderNo)))
const customerNameOptions = computed(() => toSelectOptions(orderList.value.map(item => item.customerName)))
const productNameOptions = computed(() => {
  const options = [
    ...orderList.value.map(item => item.productName),
    ...recentRecords.value.map(item => item.productName),
    ...globalProductList.value.map(item => item.productName)
  ]
  return toSelectOptions(options)
})
const productCodeOptions = computed(() => {
  const options = [
    ...orderList.value.map(item => item.productCode),
    ...recentRecords.value.map(item => item.productCode),
    ...globalProductList.value.map(item => item.productCode)
  ]
  return toSelectOptions(options)
})
const specificationOptions = computed(() => {
  const options = [
    ...orderList.value.map(item => item.specification),
    ...globalProductList.value.map(item => item.specification)
  ]
  return toSelectOptions(options)
})
const unitOptions = computed(() => {
  const options = [
    ...orderList.value.map(item => item.unit),
    ...globalProductList.value.map(item => item.unit)
  ]
  return toSelectOptions(options)
})
const operatorOptions = computed<SelectOption[]>(() => {
  const seen = new Set<string>()
  const options = userList.value.map(item => ({ label: String(item.label || '').trim(), value: String(item.value || '').trim() }))
  if (currentUserOption.value) {
    options.unshift(currentUserOption.value)
  }
  return options.filter(item => {
    if (!item.label || !item.value || seen.has(item.value)) return false
    seen.add(item.value)
    return true
  })
})

const resetCurrentOrder = (overrides: Partial<OrderOption> = {}) => {
  Object.assign(currentOrder, {
    purchaseOrderNo: '',
    customerCode: '',
    customerName: '',
    productId: 0,
    productCode: '',
    productName: '',
    specification: '',
    unit: '',
    totalQty: 0,
    stockedQty: 0,
    goodQty: 0,
    productType: '',
    isManual: false,
    ...overrides
  })
}

const buildManualOrder = (orderNo: string): OrderOption => ({
  orderNo,
  purchaseOrderNo: '',
  customerCode: '',
  customerName: '',
  productId: 0,
  productCode: '',
  productName: '',
  specification: '',
  unit: '',
  totalQty: 0,
  stockedQty: 0,
  goodQty: 0,
  productType: '',
  isManual: true
})

const ensureOrderOption = (orderNo: string) => {
  const normalized = String(orderNo || '').trim()
  if (!normalized) return null
  const existed = orderList.value.find(item => item.orderNo === normalized)
  if (existed) return existed
  const manualOrder = buildManualOrder(normalized)
  orderList.value = [manualOrder, ...orderList.value]
  return manualOrder
}

const fetchInitialData = async () => {
  try {
    const userRes = await getEmployeeList()
    if (userRes.code === 200) {
      userList.value = normalizeAssignedEmployees(userRes.data || []).map(user => ({
        label: user.name,
        value: user.id
      }))
      const matchedUser = userList.value.find((u: any) => String(u.label || '') === currentUserName.value || String(u.value || '') === currentUserName.value || String(u.value || '') === String(userStore.userInfo?.id || ''))
      currentUserOption.value = matchedUser
        ? { label: String(matchedUser.label), value: String(matchedUser.value) }
        : currentUserName.value
          ? { label: currentUserName.value, value: currentUserName.value }
          : null
      if (!stockInForm.operator && currentUserOption.value) {
        stockInForm.operator = String(currentUserOption.value.value)
      }
    }

    const productRes = await getProductList()
    if (productRes.code === 200) {
      globalProductList.value = (productRes.data || []).map((p: any) => ({
        productId: Number(p.product_id || p.id || 0) || 0,
        productName: p.product_name || '',
        productCode: p.product_code || '',
        specification: p.specification || '',
        unit: p.unit || ''
      }))
    }

    const orderRes = await productionOrderList()
    if (orderRes.code === 200) {
      orderList.value = (orderRes.data || []).map((o: any) => {
        const productId = Number(o.product_id || o.product?.product_id || o.product?.id || 0) || 0
        const matchedProduct = globalProductList.value.find((p: any) =>
          (productId && Number(p.productId || 0) === productId) ||
          (String(p.productName || '').trim() === String(o.product_name || o.product?.product_name || '').trim() && String(p.specification || '').trim() === String(o.specification || o.product?.specification || '').trim())
        )
        const rawProductCode = String(o.product?.product_code || o.product_code || '').trim()
        const customerOrderNo = String(o.customer_order_no || o.order_no || '').trim()
        const productCode = rawProductCode && rawProductCode !== customerOrderNo ? rawProductCode : matchedProduct?.productCode || ''
        return {
          orderNo: o.production_no,
          purchaseOrderNo: o.customer_order_no || o.order_no || '',
          customerCode: o.customer?.customer_code || o.customer_code || o.customer_name || '',
          customerName: o.customer_name || o.customer?.customer_name || '',
          productId,
          productCode,
          productName: o.product_name || o.product?.product_name || matchedProduct?.productName || '',
          specification: o.specification || o.product?.specification || matchedProduct?.specification || '',
          productType: o.product_type || o.product?.product_type || '',
          unit: o.product?.unit || o.unit || matchedProduct?.unit || 'PCS',
          totalQty: o.quantity || 0,
          stockedQty: o.completed_quantity || 0,
          goodQty: o.completed_quantity || 0,
          rawOrder: o,
          isManual: false
        }
      })
    }

    try {
      const inspectionRes = await inspectionList()
      if (inspectionRes.code === 200) {
        dispatchOptions.value = (inspectionRes.data || [])
          .filter((i: any) => i.result === '合格' || i.result === '部分合格')
          .map((i: any) => ({
            dispatchNo: i.dispatch_no,
            orderNo: i.order_no,
            productName: i.product_name,
            specification: i.specification,
            qualifiedQty: i.qualified_qty || 0,
            operator: i.operator_name || i.operator
          }))
      }
    } catch (e) {
      console.error('Fetch inspection error', e)
    }

    const params: any = {}
    if (searchDateRange.value && searchDateRange.value.length === 2) {
      params.start_date = searchDateRange.value[0]
      params.end_date = searchDateRange.value[1]
    }

    const recordsRes = await productStockInList(params)
    if (recordsRes.code === 200) {
      const rawRecords = recordsRes.data || []
      recentRecords.value = rawRecords.map((r: any) => ({
        stockInNo: r.stock_in_no || `RK${dayjs(r.stock_in_date).format('YYYYMMDD')}${String(r.stock_in_id || r.id || 0).padStart(3, '0')}`,
        productionNo: r.production_no || '',
        customerName: r.customer_name || r.customer_code || '',
        productName: r.material_name || '',
        specification: r.specification || '',
        unit: r.unit || '',
        quantity: r.stock_in_quantity || 0,
        operator: r.operator_name || r.operator?.employee_name || (r.operator_id ? String(r.operator_id) : ''),
        stockDate: dayjs(r.stock_in_date).format('YYYY-MM-DD')
      }))

      const inboundMap = rawRecords.reduce((map: Record<string, number>, item: any) => {
        const productionNo = String(item.production_no || '').trim()
        if (!productionNo) return map
        map[productionNo] = (map[productionNo] || 0) + Number(item.stock_in_quantity || 0)
        return map
      }, {})

      let qualifiedQtyMap: Record<string, number> = {}
      try {
        const workReportRes = await getWorkReportList()
        if (workReportRes.code === 200 && Array.isArray(workReportRes.data)) {
          qualifiedQtyMap = workReportRes.data.reduce((map: Record<string, number>, item: any) => {
            const productionNo = String(item.production_no || item.production_order_no || '').trim()
            if (!productionNo) return map
            map[productionNo] = (map[productionNo] || 0) + Number(item.qualified_qty || 0)
            return map
          }, {})
        }
      } catch (_) {}

      orderList.value = orderList.value.map(item => {
        if (item.isManual) return item
        const stockedQty = Number(inboundMap[item.orderNo] || 0)
        const reportedQty = qualifiedQtyMap[item.orderNo] || 0
        return {
          ...item,
          stockedQty,
          goodQty: Math.max(stockedQty, Number(item.rawOrder?.completed_quantity || item.goodQty || 0), reportedQty)
        }
      })
    }
  } catch (error) {
    console.error('Fetch data error', error)
  }
}

const disabledFutureDate = (time: Date) => {
  return time.getTime() > Date.now()
}

const downloadImportTemplate = async () => {
  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('产品入库模板')
  sheet.columns = [
    { header: '入库日期', key: 'stock_in_date', width: 16 },
    { header: '生产单号', key: 'production_no', width: 22 },
    { header: '客户编码/名称', key: 'customer_code', width: 22 },
    { header: '产品编码', key: 'product_code', width: 18 },
    { header: '产品名称', key: 'material_name', width: 20 },
    { header: '产品类型', key: 'product_type', width: 16 },
    { header: '规格型号', key: 'specification', width: 16 },
    { header: '单位', key: 'unit', width: 12 },
    { header: '入库数量', key: 'stock_in_quantity', width: 14 },
    { header: '总数量', key: 'total_quantity', width: 14 },
    { header: '备注', key: 'remark', width: 24 },
    { header: '操作员', key: 'operator_name', width: 14 }
  ]
  sheet.addRow({
    stock_in_date: dayjs().format('YYYY-MM-DD'),
    production_no: 'SC202605110001',
    customer_code: 'CUST001',
    product_code: 'P001',
    material_name: '示例产品',
    product_type: '标准品',
    specification: '100*200',
    unit: 'PCS',
    stock_in_quantity: 10,
    total_quantity: 10,
    remark: '示例数据',
    operator_name: '张三'
  })
  sheet.getRow(1).font = { bold: true }
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), '产品入库导入模板.xlsx')
}

const normalizeImportedRows = (rows: Array<Record<string, any>>) => {
  return rows
    .map(row => ({
      stock_in_date: String(row['入库日期'] || row['stock_in_date'] || '').trim(),
      production_no: String(row['生产单号'] || row['production_no'] || '').trim(),
      customer_code: String(row['客户编码/名称'] || row['customer_code'] || '').trim(),
      product_code: String(row['产品编码'] || row['product_code'] || '').trim(),
      material_name: String(row['产品名称'] || row['material_name'] || '').trim(),
      product_type: String(row['产品类型'] || row['product_type'] || '').trim(),
      specification: String(row['规格型号'] || row['specification'] || '').trim(),
      unit: String(row['单位'] || row['unit'] || '').trim(),
      stock_in_quantity: Number(row['入库数量'] || row['stock_in_quantity'] || 0),
      total_quantity: Number(row['总数量'] || row['total_quantity'] || 0),
      remark: String(row['备注'] || row['remark'] || '').trim(),
      operator_name: String(row['操作员'] || row['operator_name'] || '').trim(),
      product_id: Number(row['product_id'] || row['产品ID'] || 0) || 0,
      operator_id: Number(row['operator_id'] || row['操作员ID'] || 0) || 0
    }))
    .filter(item => item.stock_in_date && item.production_no && item.material_name && item.stock_in_quantity > 0)
}

const handleImportFileChange = async (uploadFile: any) => {
  const rawFile = uploadFile?.raw as UploadRawFile | undefined
  if (!rawFile) return

  importing.value = true
  try {
    const workbook = new ExcelJS.Workbook()
    await workbook.xlsx.load(await rawFile.arrayBuffer())
    const sheet = workbook.worksheets[0]
    if (!sheet) {
      ElMessage.warning('Excel 中未找到工作表')
      return
    }

    const headers = sheet.getRow(1).values as Array<string | undefined>
    const dataRows: Array<Record<string, any>> = []
    sheet.eachRow((row, rowNumber) => {
      if (rowNumber === 1) return
      const record: Record<string, any> = {}
      row.eachCell((cell, colNumber) => {
        const header = String(headers[colNumber] || '').trim()
        if (header) {
          record[header] = cell.text || cell.value || ''
        }
      })
      dataRows.push(record)
    })

    const payload = normalizeImportedRows(dataRows)
    if (!payload.length) {
      ElMessage.warning('未解析到有效的入库数据')
      return
    }

    await ElMessageBox.confirm(`确认导入 ${payload.length} 条产品入库记录吗？`, '批量导入', { type: 'warning' })
    const res = await productStockInBatchCreate({ items: payload })
    if (res.code === 200) {
      ElMessage.success(`导入成功 ${res.data?.count || payload.length} 条`)
      await fetchInitialData()
    } else {
      ElMessage.error(res.message || '导入失败')
    }
  } catch (error: any) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error(error?.message || '导入失败')
    }
  } finally {
    importing.value = false
    importUploadRef.value?.clearFiles()
  }
}

const rules = computed<FormRules>(() => {
  const baseRules: FormRules = {
    category: [{ required: true, message: '请选择入库类别', trigger: 'change' }],
    quantity: [
      { required: true, message: '请输入入库数量', trigger: 'blur' },
      {
        validator: (_rule: any, value: number, callback: any) => {
          if (value <= 0) {
            callback(new Error('入库数量必须大于 0'))
          } else {
            callback()
          }
        },
        trigger: 'blur'
      }
    ],
    stockDate: [{ required: true, message: '请选择入库日期', trigger: 'change' }],
    operator: [{ required: true, message: '请选择或输入操作员', trigger: 'change' }],
    orderNo: [{ required: true, message: '请选择或输入生产单号', trigger: 'change' }]
  }

  return baseRules
})

const generateStockInNo = () => {
  const date = dayjs().format('YYYYMMDD')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  stockInForm.stockInNo = `RK${date}${random}`
}

const syncFromRoute = () => {
  const productionOrderNo = String(route.query.productionOrderNo || '').trim()
  const inboundQty = Number(route.query.inboundQty || 0)
  const goodQty = Number(route.query.goodQty || 0)
  const currentInboundQty = Number(route.query.currentInboundQty || 0)
  const dispatchNo = String(route.query.dispatchNo || '').trim()
  const remark = String(route.query.remark || '').trim()

  if (productionOrderNo) {
    stockInForm.orderNo = productionOrderNo
    void handleOrderChange(productionOrderNo)
  }
  if (inboundQty > 0) {
    stockInForm.quantity = inboundQty
  }
  routeScopedMode.value = Boolean(dispatchNo)
  routeScopedGoodQty.value = goodQty > 0 ? goodQty : 0
  routeScopedStockedQty.value = currentInboundQty > 0 ? currentInboundQty : 0
  if (dispatchNo) {
    stockInForm.dispatchNo = dispatchNo
  }
  if (remark) {
    stockInForm.remark = remark
  }

  if (productionOrderNo || inboundQty > 0 || dispatchNo) {
    ElMessage.info('当前页面已带入生产登记结果，请确认后手工完成产品入库')
  }
}

onMounted(async () => {
  generateStockInNo()
  await fetchInitialData()
  syncFromRoute()
})

const handleOrderChange = async (val: string | number) => {
  const selectedOrderNo = String(val || '').trim()
  if (!selectedOrderNo) {
    resetCurrentOrder()
    routeScopedMode.value = false
    routeScopedGoodQty.value = 0
    routeScopedStockedQty.value = 0
    stockInForm.quantity = 0
    return
  }

  stockInForm.orderNo = selectedOrderNo
  const order = ensureOrderOption(selectedOrderNo)
  if (!order) return

  resetCurrentOrder({
    purchaseOrderNo: order.purchaseOrderNo,
    customerCode: order.customerCode,
    customerName: order.customerName,
    productId: order.productId,
    productCode: order.productCode,
    productName: order.productName,
    specification: order.specification,
    unit: order.unit,
    totalQty: order.totalQty,
    stockedQty: order.stockedQty,
    goodQty: order.goodQty,
    productType: order.productType,
    isManual: Boolean(order.isManual)
  })
  const routeProductionNo = String(route.query.productionOrderNo || '').trim()
  if (routeScopedMode.value && routeProductionNo && selectedOrderNo === routeProductionNo) {
    if (routeScopedGoodQty.value > 0) {
      currentOrder.goodQty = routeScopedGoodQty.value
    }
    currentOrder.stockedQty = routeScopedStockedQty.value
  } else if (selectedOrderNo !== routeProductionNo) {
    routeScopedMode.value = false
  }
  if (!(String(route.query.productionOrderNo || '').trim() === selectedOrderNo && Number(route.query.inboundQty || 0) > 0)) {
    stockInForm.quantity = 0
  }
}

const handleSubmitOperator = () => {
  const operatorValue = String(stockInForm.operator || '').trim()
  const existing = operatorOptions.value.find(item => String(item.value) === operatorValue)
  return {
    operator_id: existing ? Number(existing.value) || 0 : 0,
    operator_name: existing ? existing.label : operatorValue
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid, fields) => {
    if (valid) {
      try {
        const requiredTextFields = [
          currentOrder.customerName,
          currentOrder.productName,
          currentOrder.productCode,
          currentOrder.specification,
          currentOrder.unit
        ]
        if (requiredTextFields.some(item => !String(item || '').trim())) {
          ElMessage.warning('请先补充客户、产品、编码、规格和单位信息')
          return
        }

        const operatorPayload = handleSubmitOperator()
        if (!operatorPayload.operator_id && !operatorPayload.operator_name) {
          ElMessage.warning('请选择或输入操作员')
          return
        }

        const payload = {
          stock_in_date: stockInForm.stockDate,
          production_no: stockInForm.orderNo,
          dispatch_no: stockInForm.dispatchNo || '',
          purchase_order_no: currentOrder.purchaseOrderNo,
          remark: stockInForm.dispatchNo ? `关联派工质检单: ${stockInForm.dispatchNo} | ` + stockInForm.remark : stockInForm.remark,
          customer_code: currentOrder.customerCode || currentOrder.customerName,
          customer_name: currentOrder.customerName,
          product_id: currentOrder.productId,
          product_code: currentOrder.productCode,
          material_name: currentOrder.productName,
          specification: currentOrder.specification,
          product_type: currentOrder.productType,
          unit: currentOrder.unit,
          stock_in_quantity: stockInForm.quantity,
          total_quantity: currentOrder.totalQty,
          operator_id: operatorPayload.operator_id,
          operator_name: operatorPayload.operator_name
        }

        const res = await productStockInCreate(payload)
        if (res.code === 200) {
          ElMessage.success(res.message || '入库成功，任务闭环状态已同步更新')
          await fetchInitialData()
          stockInForm.quantity = 0
          if (routeScopedMode.value) {
            routeScopedStockedQty.value = Math.max(0, routeScopedStockedQty.value + Number(payload.stock_in_quantity || 0))
          }
          router.replace({
            query: {
              ...route.query,
              goodQty: String(routeScopedGoodQty.value),
              currentInboundQty: String(routeScopedStockedQty.value)
            }
          })
          generateStockInNo()
          if (String(route.query.productionOrderNo || '').trim()) {
            router.push({
              name: 'TodayTask',
              query: {
                date: dayjs().format('YYYY-MM-DD'),
                taskId: String(route.query.taskId || ''),
                productionOrderNo: String(route.query.productionOrderNo || '').trim()
              }
            })
          }
        } else {
          ElMessage.error(res.message || '入库失败')
        }
      } catch (error: any) {
        console.error('product stock in submit error', error)
      }
    } else {
      console.log('error submit!', fields)
    }
  })
}

const handleCancel = () => {
  router.back()
}
</script>

<style scoped>
.stock-in-container {
  min-height: calc(100vh - 64px);
  padding: 24px;
  background:
    radial-gradient(circle at 12% 8%, rgba(80, 121, 158, 0.12), transparent 28%),
    linear-gradient(180deg, #f6f8fb 0%, var(--page-bg) 100%);
}

.stock-in-card {
  overflow: hidden;
}

.stock-in-card :deep(.el-card__body) {
  padding: 0 !important;
}

.stock-in-hero {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  padding: 28px 32px;
  border-bottom: 1px solid rgba(80, 121, 158, 0.1);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.96), rgba(240, 247, 253, 0.9));
}

.eyebrow {
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 700;
  color: var(--el-color-primary);
  letter-spacing: 2px;
}

.page-title.modern-title {
  font-size: 28px;
  font-weight: 700;
  color: #1f2d3d;
}

.hero-desc {
  margin-top: 8px;
  max-width: 640px;
  line-height: 1.7;
  color: #5b6b7b;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 12px;
}

.stock-in-layout {
  padding: 28px 32px 0;
}

.stock-in-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-section {
  padding: 24px 24px 8px;
  border: 1px solid rgba(80, 121, 158, 0.12);
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.96);
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.04);
}

.primary-section {
  background: linear-gradient(180deg, rgba(245, 249, 255, 0.95), rgba(255, 255, 255, 0.98));
}

.section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 18px;
}

.section-title {
  font-size: 18px;
  font-weight: 700;
  color: #1f2d3d;
}

.section-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: #7b8794;
}

.info-icon {
  margin-left: 6px;
  color: #94a3b8;
}

.category-tabs :deep(.el-radio-button__inner) {
  min-width: 100px;
}

.full-input {
  width: 100%;
}

.qty-hint {
  margin-top: 8px;
  font-size: 12px;
  color: #606266;
}

.records-preview {
  margin: 28px 32px 32px;
  padding: 24px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.96);
  box-shadow: 0 12px 30px rgba(15, 23, 42, 0.04);
}

.table-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 18px;
}

.header-left,
.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-left {
  flex-direction: column;
  align-items: flex-start;
}

.current-date-span {
  margin-left: 10px;
  font-size: 13px;
  font-weight: 500;
  color: #909399;
}

.search-date-picker {
  width: 280px;
}

.modern-table {
  border-radius: 14px;
  overflow: hidden;
}

.import-guide-panel {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.import-guide-intro,
.import-guide-text,
.import-guide-tip {
  line-height: 1.8;
  color: #606266;
}

.import-guide-section {
  padding: 16px 18px;
  border-radius: 14px;
  background: #f8fafc;
}

.import-guide-title {
  margin-bottom: 10px;
  font-size: 15px;
  font-weight: 700;
  color: #1f2d3d;
}

.import-guide-item {
  display: flex;
  gap: 10px;
  line-height: 1.8;
  color: #606266;
}

.import-guide-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border-radius: 50%;
  background: rgba(64, 158, 255, 0.12);
  color: var(--el-color-primary);
  font-size: 12px;
  font-weight: 700;
}

@media (max-width: 960px) {
  .stock-in-container {
    padding: 16px;
  }

  .stock-in-hero,
  .stock-in-layout,
  .records-preview {
    margin: 0;
    padding-left: 18px;
    padding-right: 18px;
  }

  .stock-in-hero {
    flex-direction: column;
  }

  .hero-actions {
    justify-content: flex-start;
  }

  .records-preview {
    margin-top: 20px;
    padding-bottom: 20px;
  }

  .table-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .header-right {
    width: 100%;
    flex-wrap: wrap;
  }

  .search-date-picker {
    width: 100%;
  }
}
</style>
