<template>
  <div class="stock-out-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>产品出库</span>
        </div>
      </template>

      <!-- 查询区 -->
      <div class="search-area mb-4">
        <el-input
          v-model="searchOrderNo"
          placeholder="请输入生产单号查询库存"
          style="width: 300px; margin-right: 10px"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button :icon="Search" @click="handleSearch" />
          </template>
        </el-input>
      </div>

      <!-- 库存信息展示 -->
      <el-descriptions title="库存信息" border v-if="currentStock" class="mb-4">
        <el-descriptions-item label="生产单号">{{ currentStock.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="产品名称">{{ currentStock.productName }}</el-descriptions-item>
        <el-descriptions-item label="规格型号">{{ currentStock.specification }}</el-descriptions-item>
        <el-descriptions-item label="库存数量">
          <span class="stock-qty">{{ currentStock.stockQty }}</span>
        </el-descriptions-item>
        <el-descriptions-item label="已出库数">{{ currentStock.outQty }}</el-descriptions-item>
      </el-descriptions>

      <el-divider v-if="currentStock" />

      <!-- 出库表单 -->
      <el-form
        v-if="currentStock"
        ref="stockOutFormRef"
        :model="stockOutForm"
        :rules="rules"
        label-width="120px"
        class="stock-out-form"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="出库单号">
              <el-input v-model="stockOutForm.stockOutNo" disabled placeholder="自动生成" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="出库日期" prop="outDate">
              <el-date-picker
                v-model="stockOutForm.outDate"
                type="date"
                placeholder="选择日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户名称" prop="customerName">
              <el-input v-model="stockOutForm.customerName" placeholder="请输入客户名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="采购单号" prop="poNo">
              <el-input v-model="stockOutForm.poNo" placeholder="请输入客户采购单号" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="物料编码" prop="materialCode">
              <el-input v-model="stockOutForm.materialCode" placeholder="请输入物料编码" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="出库数量" prop="quantity">
              <el-input-number 
                v-model="stockOutForm.quantity" 
                :min="1" 
                :max="currentStock.stockQty" 
                style="width: 100%" 
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注" prop="remark">
          <el-input v-model="stockOutForm.remark" type="textarea" placeholder="请输入备注" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="submitForm(stockOutFormRef)">确认出库</el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>

      <el-empty v-else description="请先查询生产单号" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

const searchOrderNo = ref('')
const stockOutFormRef = ref<FormInstance>()

// 模拟库存数据
const mockStockData: Record<string, any> = {
  'PO20231001001': {
    orderNo: 'PO20231001001',
    productName: '晶圆 A',
    specification: '4英寸',
    stockQty: 800,
    outQty: 0
  },
  'PO20231001002': {
    orderNo: 'PO20231001002',
    productName: '晶圆 B',
    specification: '6英寸',
    stockQty: 50,
    outQty: 400
  }
}

const currentStock = ref<any>(null)

interface StockOutForm {
  stockOutNo: string
  outDate: string
  customerName: string
  poNo: string
  materialCode: string
  quantity: number
  remark: string
}

const stockOutForm = reactive<StockOutForm>({
  stockOutNo: '',
  outDate: dayjs().format('YYYY-MM-DD'),
  customerName: '',
  poNo: '',
  materialCode: '',
  quantity: 0,
  remark: ''
})

const rules = reactive<FormRules>({
  outDate: [{ required: true, message: '请选择出库日期', trigger: 'change' }],
  customerName: [{ required: true, message: '请输入客户名称', trigger: 'blur' }],
  quantity: [{ required: true, message: '请输入出库数量', trigger: 'blur' }]
})

const generateStockOutNo = () => {
  const date = dayjs().format('YYYYMMDD')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  stockOutForm.stockOutNo = `OUT${date}${random}`
}

onMounted(() => {
  generateStockOutNo()
})

const handleSearch = () => {
  if (!searchOrderNo.value) {
    ElMessage.warning('请输入生产单号')
    return
  }
  const data = mockStockData[searchOrderNo.value]
  if (data) {
    currentStock.value = data
    stockOutForm.quantity = 0
    ElMessage.success('查询成功')
  } else {
    currentStock.value = null
    ElMessage.error('未找到该生产单库存信息')
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
      if (stockOutForm.quantity > currentStock.value.stockQty) {
        ElMessage.error('出库数量不能超过库存数量')
        return
      }
      console.log('submit!', stockOutForm)
      ElMessage.success('出库成功！')
      
      // 更新模拟数据
      if (currentStock.value) {
        currentStock.value.stockQty -= stockOutForm.quantity
        currentStock.value.outQty += stockOutForm.quantity
      }
      
      // 重置表单
      resetForm()
    } else {
      console.log('error submit!', fields)
    }
  })
}

const resetForm = () => {
  if (stockOutFormRef.value) {
    stockOutFormRef.value.resetFields()
  }
  generateStockOutNo()
  // 保留当前查询的库存信息，方便连续出库
}
</script>

<style scoped>
.stock-qty {
  color: #67C23A;
  font-weight: bold;
  font-size: 16px;
}
.stock-out-form {
  max-width: 800px;
  margin: 20px auto;
}
</style>
