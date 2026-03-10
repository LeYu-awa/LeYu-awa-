<template>
  <div class="stock-in-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>产品入库</span>
        </div>
      </template>

      <el-form
        ref="stockInFormRef"
        :model="stockInForm"
        :rules="rules"
        label-width="120px"
        class="stock-in-form"
      >
        <el-row :gutter="20">
          <el-col :span="24">
            <el-form-item label="入库类别" prop="category">
              <el-radio-group v-model="stockInForm.category">
                <el-radio label="self_made">自制</el-radio>
                <el-radio label="purchased">外购</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="生产单号" prop="orderNo" label-width="80px">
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
          <el-col :span="6">
            <el-form-item label="客户名称" label-width="80px">
              <el-input v-model="currentOrder.customerName" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="产品名称" label-width="80px">
              <el-input v-model="currentOrder.productName" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="规格型号" label-width="80px">
              <el-input v-model="currentOrder.specification" disabled />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="单位" label-width="80px">
              <el-input v-model="currentOrder.unit" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="入库数量" prop="quantity" label-width="90px">
              <el-input-number
                v-model="stockInForm.quantity"
                :min="0"
                style="width: 100%"
                :disabled="!stockInForm.orderNo || remainingQty <= 0"
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="已入库数量" label-width="100px">
              <el-input v-model="currentOrder.stockedQty" disabled />
              <div v-if="stockInForm.quantity > 0" class="qty-hint">
                累计已入库数量: {{ totalStockedQty }}
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="入库单号" label-width="80px">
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

        <el-divider />

        <el-row :gutter="20">
          <el-col :span="12">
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
          <el-col :span="12">
            <el-form-item label="仓库" prop="warehouse">
              <el-select v-model="stockInForm.warehouse" placeholder="请选择仓库" style="width: 100%">
                <el-option label="成品仓 A" value="wh001" />
                <el-option label="成品仓 B" value="wh002" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注" prop="remark">
          <el-input v-model="stockInForm.remark" type="textarea" placeholder="请输入备注" />
        </el-form-item>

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

        <el-form-item class="form-buttons">
          <el-button @click="handleCancel">取消</el-button>
          <el-button type="warning" @click="handleBatchImport">批量导入</el-button>
          <el-button type="primary" @click="submitForm(stockInFormRef)">确认入库</el-button>
        </el-form-item>
      </el-form>

      <div class="records-preview">
        <h3>入库记录预览</h3>
        <el-table :data="recentRecords" border stripe style="width: 100%">
          <el-table-column prop="stockInNo" label="入库单号" width="180" />
          <el-table-column prop="productName" label="产品名称" />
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
  customerName: '',
  productName: '',
  specification: '',
  unit: '',
  totalQty: 0,
  stockedQty: 0
})

const remainingQty = computed(() => {
  return currentOrder.totalQty - currentOrder.stockedQty
})

const totalStockedQty = computed(() => {
  return (currentOrder.stockedQty || 0) + (stockInForm.quantity || 0)
})

const userList = [
  { label: '管理员', value: 'admin' },
  { label: '张三', value: 'zhangsan' },
  { label: '李四', value: 'lisi' }
]

const recentRecords = ref([
  { stockInNo: 'RK20250306001', productName: '晶圆 A', quantity: 100, operator: '张三', stockDate: '2025-03-06' },
  { stockInNo: 'RK20250305002', productName: '晶圆 B', quantity: 50, operator: '李四', stockDate: '2025-03-05' },
  { stockInNo: 'RK20250305001', productName: '晶圆 A', quantity: 200, operator: '张三', stockDate: '2025-03-05' },
  { stockInNo: 'RK20250304003', productName: '晶圆 C', quantity: 150, operator: '王五', stockDate: '2025-03-04' },
  { stockInNo: 'RK20250304002', productName: '晶圆 A', quantity: 80, operator: '张三', stockDate: '2025-03-04' },
  { stockInNo: 'RK20250304001', productName: '晶圆 B', quantity: 120, operator: '李四', stockDate: '2025-03-04' },
  { stockInNo: 'RK20250303002', productName: '晶圆 C', quantity: 200, operator: '王五', stockDate: '2025-03-03' },
  { stockInNo: 'RK20250303001', productName: '晶圆 A', quantity: 90, operator: '张三', stockDate: '2025-03-03' }
])

const disabledFutureDate = (time: Date) => {
  return time.getTime() > Date.now()
}

const handleBatchImport = () => {
  ElMessage.info('正在开发批量导入功能...')
}

const orderList = [
  {
    orderNo: 'PO20231001001',
    customerName: '华为技术有限公司',
    productName: '晶圆 A',
    specification: '12英寸',
    unit: 'PCS',
    totalQty: 1000,
    stockedQty: 200
  },
  {
    orderNo: 'PO20231001002',
    customerName: '小米通讯技术有限公司',
    productName: '晶圆 B',
    specification: '8英寸',
    unit: 'PCS',
    totalQty: 500,
    stockedQty: 450
  },
  {
    orderNo: 'PO20231001003',
    customerName: 'OPPO广东移动通信有限公司',
    productName: '晶圆 C',
    specification: '12英寸',
    unit: 'PCS',
    totalQty: 2000,
    stockedQty: 0
  }
]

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
})

const handleOrderChange = (val: string) => {
  const order = orderList.find(o => o.orderNo === val)
  if (order) {
    currentOrder.customerName = order.customerName
    currentOrder.productName = order.productName
    currentOrder.specification = order.specification
    currentOrder.unit = order.unit
    currentOrder.totalQty = order.totalQty
    currentOrder.stockedQty = order.stockedQty
    stockInForm.quantity = 0
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
      console.log('submit!', stockInForm)
      ElMessage.success('入库成功！')
      
      // 添加到预览记录
      recentRecords.value.unshift({
        stockInNo: stockInForm.stockInNo,
        productName: currentOrder.productName,
        quantity: stockInForm.quantity,
        operator: userList.find(u => u.value === stockInForm.operator)?.label || stockInForm.operator,
        stockDate: stockInForm.stockDate
      })
      if (recentRecords.value.length > 10) {
        recentRecords.value.pop()
      }

      const order = orderList.find(o => o.orderNo === stockInForm.orderNo)
      if (order) {
        order.stockedQty += stockInForm.quantity
        handleOrderChange(stockInForm.orderNo)
      }
      stockInForm.quantity = 0
      generateStockInNo()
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
  padding: 0px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.stock-in-form {
  max-width: 1200px;
  margin: 0 auto;
}
.qty-hint {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-top: 4px;
}
.info-icon {
  margin-left: 4px;
  font-size: 14px;
  color: #409eff;
  cursor: help;
  vertical-align: middle;
}
.form-buttons {
  margin-top: 30px;
  display: flex;
  justify-content: flex-end;
}
.records-preview {
  margin-top: 60px;
  width: 80%;
  margin-left: auto;
  margin-right: auto;
}
.records-preview h3 {
  margin-bottom: 15px;
  font-size: 16px;
  color: #606266;
}
</style>
