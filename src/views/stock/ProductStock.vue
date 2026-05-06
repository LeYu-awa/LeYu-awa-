<template>
  <div class="product-stock-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">产品库存量</div>
        <el-button type="primary" @click="handleAddInbound">产品入库</el-button>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="customerName" label="客户名称" width="140" />
        <el-table-column prop="productionNo" label="生产单号" width="160" />
        <el-table-column prop="productCode" label="产品编码" width="140" />
        <el-table-column prop="productName" label="产品名称" width="140" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="specification" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="currentStock" label="当前库存" width="110" />
        <el-table-column prop="minStock" label="最低库存量" width="110" />
        <el-table-column prop="price" label="单价" width="100" />
        <el-table-column prop="alarm" label="预警状态" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">缺货</el-tag>
            <el-tag v-else-if="row.warningStatus === 'low_stock'" type="warning">低库存</el-tag>
            <el-tag v-else type="success">正常</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" />
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      title="产品库存录入"
      width="800px"
      top="8vh"
      :fullscreen="isMobile"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="客户名称" prop="customerName">
              <el-input v-model="form.customerName" placeholder="请输入客户名称" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="生产单号" prop="productionNo">
              <el-input v-model="form.productionNo" placeholder="请输入生产单号" />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :sm="12">
            <el-form-item label="产品资料" prop="productId">
              <el-select
                v-model="form.productId"
                placeholder="请选择产品资料"
                filterable
                clearable
                style="width: 100%"
                @change="handleProductChange"
              >
                <el-option
                  v-for="item in productOptions"
                  :key="item.product_id || item.id"
                  :label="buildProductLabel(item)"
                  :value="item.product_id || item.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="产品编码">
              <el-input v-model="form.productCode" disabled />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :sm="12">
            <el-form-item label="产品名称" prop="productName">
              <el-input v-model="form.productName" :readonly="Boolean(form.productId)" placeholder="请输入产品名称" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="产品类型" prop="productType">
              <el-input v-model="form.productType" :readonly="Boolean(form.productId)" placeholder="请输入产品类型" />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :sm="12">
            <el-form-item label="规格(mm)" prop="specification">
              <el-input v-model="form.specification" :readonly="Boolean(form.productId)" placeholder="请输入规格" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="单位" prop="unit">
              <el-input v-model="form.unit" :readonly="Boolean(form.productId)" placeholder="请输入单位" />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :sm="12">
            <el-form-item label="入库数量" prop="inboundQty">
              <el-input-number v-model="form.inboundQty" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="最低库存量" prop="minStock">
              <el-input-number v-model="form.minStock" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>

          <el-col :xs="24" :sm="12">
            <el-form-item label="单价" prop="price">
              <el-input-number v-model="form.price" :min="0" :precision="4" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="金额">
              <el-input :model-value="displayAmount" disabled />
            </el-form-item>
          </el-col>

          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="form.remark" type="textarea" :rows="3" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm(formRef)">确认录入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { productAvailableStock, productStockInCreate } from '@/api/stock'
import { getProductOptions } from '@/api/product'

const loading = ref(false)
const tableData = ref<any[]>([])
const isMobile = ref(false)
const productOptions = ref<any[]>([])

const checkMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productAvailableStock()
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => {
        const currentStock = item.stock_quantity || 0
        const minStock = item.min_stock || 0
        let warningStatus = 'normal'
        if (currentStock <= 0) {
          warningStatus = 'out_of_stock'
        } else if (currentStock < minStock) {
          warningStatus = 'low_stock'
        }
        
        return {
          customerName: item.customer_code || item.customer || '',
          productionNo: item.production_no || '',
          productCode: item.product_code || '',
          productName: item.material_name || '',
          productType: item.product_type || '',
          specification: item.specification || '',
          unit: item.unit || 'PCS',
          currentStock: currentStock,
          minStock: minStock,
          price: item.price || 0,
          warningStatus: warningStatus,
          remark: item.remark || ''
        }
      })
    } else {
      ElMessage.error(res.message || '获取库存列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存列表报错')
  } finally {
    loading.value = false
  }
}

const createDefaultForm = () => ({
  customerName: '',
  productionNo: '',
  productId: 0,
  productCode: '',
  productName: '',
  productType: '',
  specification: '',
  unit: 'PCS',
  inboundQty: 0,
  minStock: 0,
  price: 0,
  remark: ''
})

const submitting = ref(false)
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const form = reactive(createDefaultForm())

const rules = reactive<FormRules>({
  customerName: [{ required: true, message: '请输入客户名称', trigger: 'blur' }],
  productionNo: [{ required: true, message: '请输入生产单号', trigger: 'blur' }],
  productId: [{ required: true, message: '请选择产品资料', trigger: 'change' }],
  productName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  specification: [{ required: true, message: '请输入规格', trigger: 'blur' }],
  inboundQty: [{ required: true, message: '请输入入库数量', trigger: 'change' }]
})

const displayAmount = computed(() => {
  const amount = (Number(form.inboundQty) || 0) * (Number(form.price) || 0)
  return amount.toFixed(2)
})

const handleAddInbound = () => {
  Object.assign(form, createDefaultForm())
  dialogVisible.value = true
}

const buildProductLabel = (item: any) => {
  const code = String(item.product_code || '').trim()
  const name = String(item.product_name || '').trim()
  const spec = String(item.specification || '').trim()
  const tail = spec ? ` / ${spec}` : ''
  return code ? `${code} - ${name}${tail}` : `${name}${tail}`
}

const handleProductChange = (productId?: number) => {
  const selectedProduct = productOptions.value.find((item: any) => (item.product_id || item.id) === productId)
  if (!selectedProduct) {
    form.productCode = ''
    form.productName = ''
    form.productType = ''
    form.specification = ''
    form.unit = 'PCS'
    return
  }

  form.productId = selectedProduct.product_id || selectedProduct.id || 0
  form.productCode = selectedProduct.product_code || ''
  form.productName = selectedProduct.product_name || ''
  form.productType = selectedProduct.product_type || ''
  form.specification = selectedProduct.specification || ''
  form.unit = selectedProduct.unit || 'PCS'
}

const fetchProductData = async () => {
  try {
    const res = await getProductOptions()
    if (res.code === 200) {
      productOptions.value = res.data || []
    }
  } catch (error) {
    console.error('获取产品列表失败', error)
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (!valid) return

    submitting.value = true
    try {
      const payload = {
        customer_code: form.customerName,
        production_no: form.productionNo,
        product_id: form.productId,
        product_code: form.productCode,
        material_name: form.productName,
        product_type: form.productType,
        specification: form.specification,
        unit: form.unit,
        stock_in_quantity: form.inboundQty,
        min_stock: form.minStock,
        price: form.price,
        remark: form.remark
      }

      const res = await productStockInCreate(payload)

      if (res.code === 200) {
        ElMessage.success('录入成功')
        dialogVisible.value = false
        await fetchList()
      } else {
        ElMessage.error(res.message || '保存失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '保存报错')
    } finally {
      submitting.value = false
    }
  })
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  fetchProductData()
  fetchList()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
.product-stock-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}
</style>
