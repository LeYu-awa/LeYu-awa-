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
        <!-- 1. 入库类别 -->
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

        <!-- 2. 生产单号及关联信息 -->
        <div class="section-title">引用该单号的相关资料</div>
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
                  :label="item.orderNo"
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
            <el-form-item label="规格" label-width="60px">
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
            <el-form-item label="入库数量(PCS)" prop="quantity" label-width="110px">
              <el-input-number 
                v-model="stockInForm.quantity" 
                :min="minQuantity" 
                :max="maxQuantity" 
                style="width: 100%" 
                :disabled="!stockInForm.orderNo || remainingQty <= 0"
              />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="已入库数量(PCS)" label-width="130px">
              <el-input v-model="currentOrder.stockedQty" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="入库单号" label-width="80px">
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

        <el-form-item>
          <el-button type="primary" @click="submitForm(stockInFormRef)">确认入库</el-button>
          <el-button @click="handleCancel">取消</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { ElMessage } from 'element-plus'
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
}

const stockInForm = reactive<StockInForm>({
  stockInNo: '',
  category: 'self_made',
  orderNo: '',
  stockDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  warehouse: '',
  remark: ''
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

const minQuantity = computed(() => {
  return remainingQty.value > 0 ? 1 : 0
})

const maxQuantity = computed(() => {
  return Math.max(0, remainingQty.value)
})

// 模拟订单数据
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
  quantity: [{ required: true, message: '请输入入库数量', trigger: 'blur' }],
  warehouse: [{ required: true, message: '请选择仓库', trigger: 'change' }]
})

const generateStockInNo = () => {
  const date = dayjs().format('YYYYMMDD')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  stockInForm.stockInNo = `IN${date}${random}`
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
    stockInForm.quantity = 0 // 重置数量
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
      if (stockInForm.quantity <= 0) {
        ElMessage.error('入库数量必须大于0')
        return
      }
      if (stockInForm.quantity > remainingQty.value) {
        ElMessage.error('入库数量不能超过剩余可入数量')
        return
      }
      console.log('submit!', stockInForm)
      ElMessage.success('入库成功！')
      
      // 更新模拟数据（前端演示）
      const order = orderList.find(o => o.orderNo === stockInForm.orderNo)
      if (order) {
        order.stockedQty += stockInForm.quantity
        handleOrderChange(stockInForm.orderNo) // 刷新界面
        generateStockInNo() // 生成新单号
        stockInForm.quantity = 0 // 重置数量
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
.section-title {
  font-size: 14px;
  font-weight: bold;
  color: #606266;
  margin: 20px 0 10px 0;
  text-align: center;
  border-bottom: 1px solid #EBEEF5;
  padding-bottom: 10px;
}
</style>
