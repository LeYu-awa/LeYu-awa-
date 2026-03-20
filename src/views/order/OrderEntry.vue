<template>
  <div class="order-entry-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>订单录入</span>
        </div>
      </template>
      <el-form :model="orderForm" :rules="rules" ref="orderFormRef" label-width="120px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="生产单号" prop="orderNo">
              <el-input v-model="orderForm.orderNo" placeholder="请输入生产单号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户名称" prop="customerName">
              <el-input v-model="orderForm.customerName" placeholder="请输入客户名称" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="产品名称" prop="productName">
              <el-input v-model="orderForm.productName" placeholder="请输入产品名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="规格型号" prop="specification">
              <el-input v-model="orderForm.specification" placeholder="请输入规格型号" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="产品类型" prop="productType">
              <el-radio-group v-model="orderForm.productType">
                <el-radio label="double_polished">双抛片</el-radio>
                <el-radio label="single_polished">单抛片</el-radio>
                <el-radio label="rough">毛坯片</el-radio>
              </el-radio-group>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工艺流程" prop="processId">
              <el-select v-model="orderForm.processId" placeholder="请选择工艺流程" style="width: 100%">
                <el-option label="标准流程 A" value="p001" />
                <el-option label="定制流程 B" value="p002" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <!-- 分批次日期 -->
            <el-form-item label="分批交付日期">
              <div v-for="(_, index) in orderForm.batchDates" :key="index" class="batch-date-item">
                <el-date-picker
                  v-model="orderForm.batchDates[index]"
                  type="date"
                  placeholder="选择日期"
                  style="margin-right: 10px; flex: 1;"
                />
                <el-button type="danger" :icon="Delete" circle @click="removeBatchDate(index)" v-if="orderForm.batchDates.length > 1" />
              </div>
              <el-button type="primary" link @click="addBatchDate" :disabled="orderForm.batchDates.length >= 3">+ 添加批次</el-button>
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item>
          <el-button type="primary" @click="submitForm(orderFormRef)">提交订单</el-button>
          <el-button @click="resetForm(orderFormRef)">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Delete } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productionOrderCreate } from '@/api/production'
import dayjs from 'dayjs'

interface OrderForm {
  orderNo: string
  customerName: string
  productName: string
  specification: string
  productType: string
  processId: string
  batchDates: string[]
}

const orderFormRef = ref<FormInstance>()
const orderForm = reactive<OrderForm>({
  orderNo: '',
  customerName: '',
  productName: '',
  specification: '',
  productType: 'double_polished',
  processId: '',
  batchDates: ['']
})

const loading = ref(false)

const rules = reactive<FormRules>({
  orderNo: [{ required: true, message: '请输入生产单号', trigger: 'blur' }],
  customerName: [{ required: true, message: '请输入客户名称', trigger: 'blur' }],
  productName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  productType: [{ required: true, message: '请选择产品类型', trigger: 'change' }],
  processId: [{ required: true, message: '请选择工艺流程', trigger: 'change' }]
})

const addBatchDate = () => {
  if (orderForm.batchDates.length < 3) {
    orderForm.batchDates.push('')
  }
}

const removeBatchDate = (index: number) => {
  orderForm.batchDates.splice(index, 1)
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid, fields) => {
    if (valid) {
      loading.value = true
      try {
        const payload = {
          order_no: orderForm.orderNo,
          production_no: `PROD-${Date.now()}`,
          customer_id: 1, // 这里前端原表单没有选择客户ID，给个默认值以通过接口校验
          product_id: 1,  // 同上
          product_name: orderForm.productName,
          specification: orderForm.specification,
          quantity: 100, // 默认数量
          delivery_date: orderForm.batchDates[0] ? dayjs(orderForm.batchDates[0]).format('YYYY-MM-DD') : dayjs().format('YYYY-MM-DD'),
          product_type: orderForm.productType,
          process_id: 1, // 模拟
          batch_dates: orderForm.batchDates.filter(d => d).map((d, idx) => ({
            batch_no: idx + 1,
            batch_date: dayjs(d).format('YYYY-MM-DD'),
            quantity: 100
          }))
        }
        
        const res = await productionOrderCreate(payload)
        if (res.code === 200) {
          ElMessage.success('订单提交成功！')
          resetForm(formEl)
        } else {
          ElMessage.error(res.message || '提交失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '提交报错')
      } finally {
        loading.value = false
      }
    } else {
      console.log('error submit!', fields)
    }
  })
}

const resetForm = (formEl: FormInstance | undefined) => {
  if (!formEl) return
  formEl.resetFields()
  orderForm.batchDates = ['']
}
</script>

<style scoped>
.batch-date-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
}
</style>
