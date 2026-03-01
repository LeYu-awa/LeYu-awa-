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
          <el-col :span="12">
            <el-form-item label="入库单号">
              <el-input v-model="stockInForm.stockInNo" disabled placeholder="自动生成" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="入库类别" prop="category">
              <el-radio-group v-model="stockInForm.category">
                <el-radio label="self_made">自制入库</el-radio>
                <el-radio label="purchased">外购入库</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="生产单号" prop="orderNo">
              <el-select 
                v-model="stockInForm.orderNo" 
                placeholder="请选择生产单号" 
                style="width: 100%"
                filterable
                @change="handleOrderChange"
              >
                <el-option
                  v-for="item in orderList"
                  :key="item.orderNo"
                  :label="item.orderNo + ' - ' + item.productName"
                  :value="item.orderNo"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="入库日期" prop="stockDate">
               <el-date-picker
                v-model="stockInForm.stockDate"
                type="date"
                placeholder="选择日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="订单总数">
              <el-input v-model="currentOrder.totalQty" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="已入库数">
              <el-input v-model="currentOrder.stockedQty" disabled />
            </el-form-item>
          </el-col>
           <el-col :span="8">
            <el-form-item label="剩余可入">
              <el-input :value="remainingQty" disabled />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="入库数量" prop="quantity">
              <el-input-number 
                v-model="stockInForm.quantity" 
                :min="1" 
                :max="remainingQty" 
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
  totalQty: 0,
  stockedQty: 0
})

const remainingQty = computed(() => {
  return currentOrder.totalQty - currentOrder.stockedQty
})

// 模拟订单数据
const orderList = [
  { orderNo: 'PO20231001001', productName: '晶圆 A', totalQty: 1000, stockedQty: 200 },
  { orderNo: 'PO20231001002', productName: '晶圆 B', totalQty: 500, stockedQty: 450 },
  { orderNo: 'PO20231001003', productName: '晶圆 C', totalQty: 2000, stockedQty: 0 }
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
    currentOrder.totalQty = order.totalQty
    currentOrder.stockedQty = order.stockedQty
    stockInForm.quantity = 0 // 重置数量
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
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
        handleOrderChange(stockInForm.orderNo)
      }
      
      // 重置部分表单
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
.stock-in-form {
  max-width: 800px;
  margin: 20px auto;
}
</style>
