<template>
  <div class="stock-in-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title">产品入库</div>
      </div>

      <el-form
        ref="stockInFormRef"
        :model="stockInForm"
        :rules="rules"
        label-width="120px"
        class="stock-in-form"
        label-position="right"
      >
        <div class="form-section">
          <div class="section-title">基础信息</div>
          <el-row :gutter="30">
            <el-col :xs="24" :sm="12">
              <el-form-item label="入库类别" prop="category">
                <el-radio-group v-model="stockInForm.category">
                  <el-radio label="self_made">自制</el-radio>
                  <el-radio label="purchased">外购</el-radio>
                </el-radio-group>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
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
          <div class="section-title">订单关联</div>
          <el-row :gutter="30">
            <el-col :xs="24" :sm="8">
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
            <el-col :xs="24" :sm="8">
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
            <el-col :xs="24" :sm="8">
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
          </el-row>

          <el-row :gutter="30">
            <el-col :xs="24" :sm="6">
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
            <el-col :xs="24" :sm="6">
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
            <el-col :xs="24" :sm="6">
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
            <el-col :xs="24" :sm="6">
              <el-form-item label="入库数量" prop="quantity">
                <el-input-number
                  v-model="stockInForm.quantity"
                  :min="0"
                  style="width: 100%"
                  :disabled="!stockInForm.orderNo || (!isManualOrder && remainingQty <= 0)"
                />
                <div v-if="!isManualOrder && stockInForm.quantity > 0" class="qty-hint">
                  累计已入库：{{ totalStockedQty }}
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="form-section">
          <div class="section-title">仓库详情</div>
          <el-row :gutter="30">
            <el-col :xs="24" :sm="12">
              <el-form-item label="入库日期" prop="stockDate">
                <el-date-picker
                  v-model="stockInForm.stockDate"
                  type="date"
                  placeholder="选择日期"
                  value-format="YYYY-MM-DD"
                  style="width: 100%"
                  :disabled-date="disabledFutureDate"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12">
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
          </el-row>

          <el-row :gutter="30">
            <el-col :span="24">
              <el-form-item label="备注" prop="remark">
                <el-input v-model="stockInForm.remark" type="textarea" :rows="2" placeholder="请输入备注" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="form-buttons-container">
          <el-button @click="handleCancel">取消</el-button>
          <el-button type="warning" plain @click="handleBatchImport">批量导入</el-button>
          <el-button type="primary" size="large" @click="submitForm(stockInFormRef)">确认入库</el-button>
        </div>
      </el-form>

      <div class="records-preview">
        <div class="section-title">近期入库记录</div>
        <el-table
          :data="recentRecords"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="stockInNo" label="入库单号" width="180" />
          <el-table-column prop="productCode" label="产品编码" width="140" />
          <el-table-column prop="productName" label="产品名称" min-width="150" />
          <el-table-column prop="quantity" label="入库数量" width="120" />
          <el-table-column prop="operator" label="操作员" width="120" />
          <el-table-column prop="stockDate" label="入库日期" width="150" />
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
import { QuestionFilled } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import { useRouter } from 'vue-router'
import { productionOrderList } from '@/api/production'
import { productStockInCreate, productStockInList } from '@/api/stock'
import { getEmployeeList } from '@/api/employee'
import { getProductList } from '@/api/product'
import QuickCreateSelect from '@/components/QuickCreateSelect.vue'

const router = useRouter()
const stockInFormRef = ref<FormInstance>()

interface StockInForm {
  stockInNo: string
  category: string
  orderNo: string
  stockDate: string
  quantity: number
  remark: string
  operator: string
}

interface OrderOption {
  orderNo: string
  customerCode: string
  customerName: string
  productId: number
  productCode: string
  productName: string
  specification: string
  unit: string
  totalQty: number
  stockedQty: number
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
  orderNo: '',
  stockDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  remark: '',
  operator: ''
})

const currentOrder = reactive({
  customerCode: '',
  customerName: '',
  productId: 0,
  productCode: '',
  productName: '',
  specification: '',
  unit: '',
  totalQty: 0,
  stockedQty: 0,
  productType: '',
  isManual: false
})

const isManualOrder = computed(() => Boolean(currentOrder.isManual))

const remainingQty = computed(() => {
  if (isManualOrder.value) return Number.MAX_SAFE_INTEGER
  return currentOrder.totalQty - currentOrder.stockedQty
})

const totalStockedQty = computed(() => {
  return (currentOrder.stockedQty || 0) + (stockInForm.quantity || 0)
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
const recentRecords = ref<any[]>([])
const orderList = ref<OrderOption[]>([])
const globalProductList = ref<any[]>([])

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
  return userList.value
    .map(item => ({ label: String(item.label || '').trim(), value: String(item.value || '').trim() }))
    .filter(item => {
      if (!item.label || !item.value || seen.has(item.value)) return false
      seen.add(item.value)
      return true
    })
})

const resetCurrentOrder = (overrides: Partial<OrderOption> = {}) => {
  Object.assign(currentOrder, {
    customerCode: '',
    customerName: '',
    productId: 0,
    productCode: '',
    productName: '',
    specification: '',
    unit: '',
    totalQty: 0,
    stockedQty: 0,
    productType: '',
    isManual: false,
    ...overrides
  })
}

const buildManualOrder = (orderNo: string): OrderOption => ({
  orderNo,
  customerCode: '',
  customerName: '',
  productId: 0,
  productCode: '',
  productName: '',
  specification: '',
  unit: '',
  totalQty: 0,
  stockedQty: 0,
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
      userList.value = (userRes.data || []).map((u: any) => ({
        label: u.name || u.employee_name || u.username,
        value: u.id
      }))
    }

    const productRes = await getProductList()
    if (productRes.code === 200) {
      globalProductList.value = (productRes.data || []).map((p: any) => ({
        productName: p.product_name || '',
        productCode: p.product_code || '',
        specification: p.specification || '',
        unit: p.unit || ''
      }))
    }

    const orderRes = await productionOrderList()
    if (orderRes.code === 200) {
      orderList.value = (orderRes.data || []).map((o: any) => ({
        orderNo: o.production_no,
        customerCode: o.customer?.customer_code || o.customer_code || o.customer_name || '',
        customerName: o.customer_name || o.customer?.customer_name || '',
        productId: o.product_id || o.product?.product_id || 0,
        productCode: o.product?.product_code || o.product_code || '',
        productName: o.product_name || o.product?.product_name || '',
        specification: o.specification || o.product?.specification || '',
        productType: o.product_type || o.product?.product_type || '',
        unit: o.product?.unit || o.unit || 'PCS',
        totalQty: o.quantity || 0,
        stockedQty: o.completed_quantity || 0,
        rawOrder: o,
        isManual: false
      }))
    }

    const recordsRes = await productStockInList()
    if (recordsRes.code === 200) {
      recentRecords.value = (recordsRes.data || []).map((r: any) => ({
        stockInNo: r.stock_in_no || `RK${dayjs(r.stock_in_date).format('YYYYMMDD')}${String(r.stock_in_id || r.id || 0).padStart(3, '0')}`,
        productCode: r.product_code || r.product?.product_code || '',
        productName: r.material_name || '',
        quantity: r.stock_in_quantity || 0,
        operator: r.operator_name || r.operator?.employee_name || (r.operator_id ? String(r.operator_id) : ''),
        stockDate: dayjs(r.stock_in_date).format('YYYY-MM-DD')
      }))
    }
  } catch (error) {
    console.error('Fetch data error', error)
  }
}

const disabledFutureDate = (time: Date) => {
  return time.getTime() > Date.now()
}

const handleBatchImport = () => {
  ElMessage.info('正在开发批量导入功能...')
}

const rules = reactive<FormRules>({
  category: [{ required: true, message: '请选择入库类别', trigger: 'change' }],
  orderNo: [{ required: true, message: '请选择或输入生产单号', trigger: 'change' }],
  quantity: [
    { required: true, message: '请输入入库数量', trigger: 'blur' },
    {
      validator: (_rule: any, value: number, callback: any) => {
        if (value <= 0) {
          callback(new Error('入库数量必须大于 0'))
        } else if (!isManualOrder.value && value > remainingQty.value) {
          callback(new Error(`当前入库数量超出剩余可入库量 ${remainingQty.value} 件，请调整`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  stockDate: [{ required: true, message: '请选择入库日期', trigger: 'change' }],
  operator: [{ required: true, message: '请选择或输入操作员', trigger: 'change' }]
})

const generateStockInNo = () => {
  const date = dayjs().format('YYYYMMDD')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  stockInForm.stockInNo = `RK${date}${random}`
}

onMounted(() => {
  generateStockInNo()
  fetchInitialData()
})

const handleOrderChange = (val: string | number) => {
  const selectedOrderNo = String(val || '').trim()
  if (!selectedOrderNo) {
    resetCurrentOrder()
    stockInForm.quantity = 0
    return
  }

  stockInForm.orderNo = selectedOrderNo
  const order = ensureOrderOption(selectedOrderNo)
  if (!order) return

  resetCurrentOrder({
    customerCode: order.customerCode,
    customerName: order.customerName,
    productId: order.productId,
    productCode: order.productCode,
    productName: order.productName,
    specification: order.specification,
    unit: order.unit,
    totalQty: order.totalQty,
    stockedQty: order.stockedQty,
    productType: order.productType,
    isManual: Boolean(order.isManual)
  })
  stockInForm.quantity = 0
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
          customer_code: currentOrder.customerCode || currentOrder.customerName,
          product_id: currentOrder.productId,
          product_code: currentOrder.productCode,
          material_name: currentOrder.productName,
          product_type: currentOrder.productType,
          specification: currentOrder.specification,
          unit: currentOrder.unit,
          stock_in_quantity: stockInForm.quantity,
          total_quantity: currentOrder.totalQty,
          remark: stockInForm.remark,
          operator_id: operatorPayload.operator_id,
          operator_name: operatorPayload.operator_name
        }

        const res = await productStockInCreate(payload)
        if (res.code === 200) {
          ElMessage.success('入库成功')
          await fetchInitialData()
          stockInForm.quantity = 0
          generateStockInNo()
        } else {
          ElMessage.error(res.message || '入库失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '入库报错')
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
  padding: 20px;
  background-color: #f5f7fa;
  min-height: calc(100vh - 64px);
}

.styled-card {
  box-shadow: 0 2px 12px 0 rgba(0, 21, 41, 0.08);
  border-radius: 8px;
}

.page-title-container {
  margin-bottom: 30px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.stock-in-form {
  max-width: 1200px;
  margin: 0 auto;
}

.form-section {
  margin-bottom: 30px;
  padding: 20px;
  background-color: #fff;
  border-radius: 4px;
  border: 1px solid #ebeef5;
}

.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #50799e;
  margin-bottom: 20px;
  padding-left: 10px;
  border-left: 4px solid #50799e;
}

:deep(.el-form-item__label) {
  font-weight: bold !important;
  font-size: 14px !important;
  color: #606266;
}

.qty-hint {
  font-size: 12px;
  color: #f56c6c;
  margin-top: 4px;
  line-height: 1.2;
}

.info-icon {
  margin-left: 4px;
  font-size: 14px;
  color: #409eff;
  cursor: help;
  vertical-align: middle;
}

.form-buttons-container {
  display: flex;
  justify-content: center;
  gap: 20px;
  margin-top: 40px;
  padding-top: 20px;
  border-top: 1px dashed #ebeef5;
}

.records-preview {
  margin-top: 40px;
}

:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}

:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
