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
          v-model="searchWorkOrderNo"
          placeholder="请输入生产单号"
          style="width: 300px; margin-right: 10px"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button :icon="Search" @click="handleSearch" />
          </template>
        </el-input>
      </div>

      <div v-if="reference" class="mb-4">
        <div class="section-title">引用该单号的相关资料</div>
        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="生产单号" label-width="80px">
              <el-input v-model="reference.work_order_no" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="客户名称" label-width="80px">
              <el-input v-model="reference.customer_name" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="产品名称" label-width="80px">
              <el-input v-model="reference.product_name" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="规格" label-width="60px">
              <el-input v-model="reference.specification" disabled />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="6">
            <el-form-item label="单位" label-width="80px">
              <el-input v-model="reference.unit" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="库存数量" label-width="90px">
              <el-input :model-value="String(reference.stock_quantity)" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="出库单号" label-width="90px">
              <el-input v-model="reference.stock_out_no" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="入库单号" label-width="90px">
              <el-input v-model="reference.stock_in_no" disabled />
            </el-form-item>
          </el-col>
        </el-row>
      </div>

      <el-divider v-if="reference" />

      <el-form
        v-if="reference"
        ref="stockOutFormRef"
        :model="stockOutForm"
        :rules="rules"
        label-width="120px"
        class="stock-out-form"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="出库日期" prop="stock_out_date">
              <el-date-picker
                v-model="stockOutForm.stock_out_date"
                type="date"
                placeholder="选择日期"
                value-format="YYYY-MM-DD"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="出库数量(PCS)" prop="quantity">
              <el-input-number
                v-model="stockOutForm.quantity"
                :min="1"
                :max="reference.stock_quantity"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户采购单号">
              <el-input v-model="stockOutForm.customer_purchase_order" placeholder="请输入客户采购单号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户物料编码">
              <el-input v-model="stockOutForm.customer_material_code" placeholder="请输入客户物料编码" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注">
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
import { ref, reactive } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { stockOutCreate, stockOutReference } from '@/api/stock'

const searchWorkOrderNo = ref('')
const stockOutFormRef = ref<FormInstance>()

const reference = ref<any>(null)

interface StockOutForm {
  stock_out_date: string
  quantity: number
  customer_purchase_order: string
  customer_material_code: string
  remark: string
}

const stockOutForm = reactive<StockOutForm>({
  stock_out_date: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  customer_purchase_order: '',
  customer_material_code: '',
  remark: ''
})

const rules = reactive<FormRules>({
  stock_out_date: [{ required: true, message: '请选择出库日期', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入出库数量', trigger: 'blur' }]
})

const handleSearch = async () => {
  if (!searchWorkOrderNo.value) {
    ElMessage.warning('请输入生产单号')
    return
  }

  try {
    const res: any = await stockOutReference(searchWorkOrderNo.value)
    reference.value = res.data
    stockOutForm.quantity = 0
    stockOutForm.customer_purchase_order = ''
    stockOutForm.customer_material_code = ''
    stockOutForm.remark = ''
    ElMessage.success('查询成功')
  } catch (e: any) {
    reference.value = null
    ElMessage.error(e?.message || '未找到该生产单信息')
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (!valid) return
    if (!reference.value) return
    if (stockOutForm.quantity > reference.value.stock_quantity) {
      ElMessage.error('出库数量不能超过库存数量')
      return
    }

    try {
      await stockOutCreate({
        work_order_no: reference.value.work_order_no,
        stock_out_date: stockOutForm.stock_out_date,
        quantity: stockOutForm.quantity,
        customer_purchase_order: stockOutForm.customer_purchase_order,
        customer_material_code: stockOutForm.customer_material_code,
        remark: stockOutForm.remark
      })
      ElMessage.success('出库成功！')
      await handleSearch()
    } catch (e: any) {
      ElMessage.error(e?.message || '出库失败')
    }
  })
}

const resetForm = () => {
  if (stockOutFormRef.value) {
    stockOutFormRef.value.resetFields()
  }
  stockOutForm.stock_out_date = dayjs().format('YYYY-MM-DD')
}
</script>

<style scoped>
.stock-out-container {
  padding: 20px;
}
.stock-out-form {
  max-width: 800px;
  margin: 20px auto;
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
