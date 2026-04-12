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
                  <el-tooltip content="格式：RK + 年月日 + 3 位序号（如 RK20250306001）" placement="top">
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
                <el-select
                  v-model="stockInForm.orderNo"
                  placeholder="请选择"
                  style="width: 100%"
                  filterable
                  @change="handleOrderChange"
                >
                  <el-option
                    v-for="item in orderList"
                    :key="item.orderNo"
                    :label="`${item.orderNo} - ${item.productName}`"
                    :value="item.orderNo"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="8">
              <el-form-item label="客户名称">
                <el-input v-model="currentOrder.customerName" disabled />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="8">
              <el-form-item label="产品名称">
                <el-input v-model="currentOrder.productName" disabled />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="30">
            <el-col :xs="24" :sm="6">
              <el-form-item label="产品编码">
                <el-input v-model="currentOrder.productCode" disabled />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="6">
              <el-form-item label="规格型号">
                <el-input v-model="currentOrder.specification" disabled />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="6">
              <el-form-item label="单位">
                <el-input v-model="currentOrder.unit" disabled />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="6">
              <el-form-item label="入库数量" prop="quantity">
                <el-input-number
                  v-model="stockInForm.quantity"
                  :min="0"
                  style="width: 100%"
                  :disabled="!stockInForm.orderNo || remainingQty <= 0"
                />
                <div v-if="stockInForm.quantity > 0" class="qty-hint">
                  累计已入库: {{ totalStockedQty }}
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="form-section">
          <div class="section-title">仓库详情</div>
          <el-row :gutter="30">
            <el-col :xs="24" :sm="8">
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
            <el-col :xs="24" :sm="8">
              <el-form-item label="仓库" prop="warehouse">
                <el-select v-model="stockInForm.warehouse" placeholder="请选择仓库" style="width: 100%">
                  <el-option label="成品仓 A" value="wh001" />
                  <el-option label="成品仓 B" value="wh002" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="8">
              <el-form-item label="操作员" prop="operator">
                <el-select v-model="stockInForm.operator" placeholder="请选择操作员" style="width: 100%">
                  <el-option
                    v-for="item in userList"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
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

const router = useRouter()
const stockInFormRef = ref<FormInstance>()

interface StockInForm {
  stockInNo: string
  category: string
  orderNo: string
  stockDate: string
  quantity: number
  warehouse: string
  remark: string
  operator: string
}

const stockInForm = reactive<StockInForm>({
  stockInNo: '',
  category: 'self_made',
  orderNo: '',
  stockDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  warehouse: '',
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
  productType: ''
})

const remainingQty = computed(() => {
  return currentOrder.totalQty - currentOrder.stockedQty
})

const totalStockedQty = computed(() => {
  return (currentOrder.stockedQty || 0) + (stockInForm.quantity || 0)
})

const userList = ref<any[]>([])
const recentRecords = ref<any[]>([])
const orderList = ref<any[]>([])

const fetchInitialData = async () => {
  try {
    // 1. 获取操作员列表
    const userRes = await getEmployeeList()
    if (userRes.code === 200) {
      userList.value = (userRes.data || []).map((u: any) => ({
        label: u.name || u.employee_name || u.username,
        value: u.id
      }))
    }
    // 2. 获取生产单列表
    const orderRes = await productionOrderList()
    if (orderRes.code === 200) {
      orderList.value = (orderRes.data || []).map((o: any) => ({
        orderNo: o.production_no,
        customerCode: o.customer?.customer_code || o.customer_code || o.customer_name || '',
        customerName: o.customer_name || o.customer?.customer_name || '',
        productId: o.product_id || o.product?.product_id || 0,
        productCode: o.product?.product_code || '',
        productName: o.product_name,
        specification: o.specification,
        productType: o.product_type,
        unit: o.product?.unit || 'PCS',
        totalQty: o.quantity,
        stockedQty: o.completed_quantity || 0,
        rawOrder: o // 保存原始数据备用
      }))
    }
    // 3. 获取近期入库记录
    const recordsRes = await productStockInList()
    if (recordsRes.code === 200) {
      recentRecords.value = (recordsRes.data || []).map((r: any) => ({
        stockInNo: r.stock_in_no || `RK${dayjs(r.stock_in_date).format('YYYYMMDD')}${String(r.stock_in_id || r.id || 0).padStart(3, '0')}`,
        productCode: r.product_code || r.product?.product_code || '',
        productName: r.material_name,
        quantity: r.stock_in_quantity,
        operator: r.operator?.employee_name || (r.operator_id ? String(r.operator_id) : ''),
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
  orderNo: [{ required: true, message: '请选择生产单号', trigger: 'change' }],
  stockDate: [{ required: true, message: '请选择入库日期', trigger: 'change' }],
  quantity: [
    { required: true, message: '请输入入库数量', trigger: 'blur' },
    {
      validator: (_rule: any, value: number, callback: any) => {
        if (value <= 0) {
          callback(new Error('入库数量必须大于 0'))
        } else if (value > remainingQty.value) {
          callback(new Error(`当前入库数量超出剩余可入库量 ${remainingQty.value} 件，请调整`))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  warehouse: [{ required: true, message: '请选择仓库', trigger: 'change' }],
  operator: [{ required: true, message: '请选择操作员', trigger: 'change' }]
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

const handleOrderChange = (val: string) => {
  const order = orderList.value.find(o => o.orderNo === val)
  if (order) {
    currentOrder.customerCode = order.customerCode
    currentOrder.customerName = order.customerName
    currentOrder.productId = order.productId
    currentOrder.productCode = order.productCode
    currentOrder.productName = order.productName
    currentOrder.specification = order.specification
    currentOrder.unit = order.unit
    currentOrder.totalQty = order.totalQty
    currentOrder.stockedQty = order.stockedQty
    currentOrder.productType = order.productType
    stockInForm.quantity = 0
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid, fields) => {
    if (valid) {
      try {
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
          warehouse_location: stockInForm.warehouse,
          remark: stockInForm.remark,
          operator_id: Number(stockInForm.operator)
        }

        const res = await productStockInCreate(payload)
        if (res.code === 200) {
          ElMessage.success('入库成功！')
          
          // 刷新数据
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

/* 统一 label 样式 */
:deep(.el-form-item__label) {
  font-weight: bold !important;
  font-size: 14px !important; /* 修改为 14px 保持平衡，但加粗 */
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

/* 移除滚动条 */
:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}
:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
