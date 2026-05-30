<template>
  <div class="product-stock-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">产品库存量</div>
        <div class="action-buttons">
          <el-upload accept=".xlsx,.xls" :show-file-list="false" :before-upload="handleExcelImport">
            <el-button type="success" :loading="importing">Excel批量导入</el-button>
          </el-upload>
          <el-button plain type="info" @click="guideVisible = true">使用说明</el-button>
          <el-button type="primary" @click="handleAddInbound">产品入库</el-button>
        </div>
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
        <el-table-column prop="productName" label="产品名称" width="160" />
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

    <el-dialog v-model="guideVisible" title="产品库存 Excel 批量导入说明" width="720px" top="12vh">
      <div class="guide-content">
        <p>Excel 第一行必须是表头，从第二行开始每一行代表一条产品入库记录。</p>
        <el-table :data="productGuideRows" border size="small" style="width: 100%">
          <el-table-column prop="name" label="表头名称" width="140" />
          <el-table-column prop="required" label="是否必填" width="100" />
          <el-table-column prop="example" label="示例" width="150" />
          <el-table-column prop="desc" label="说明" />
        </el-table>
        <div class="guide-tips">
          <p>推荐表头顺序：客户名称、生产单号、产品编码、产品名称、产品类型、规格(mm)、单位、入库数量、最低库存量、单价、备注。</p>
          <p>入库数量必须是大于 0 的整数；最低库存量和单价可以为空，空值按 0 处理。</p>
          <p>如果产品编码能匹配产品资料，会自动关联产品资料；匹配不到时会按产品名称、产品类型、规格和单位导入。</p>
        </div>
      </div>
      <template #footer>
        <el-button type="primary" @click="guideVisible = false">我知道了</el-button>
      </template>
    </el-dialog>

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
import type { FormInstance, FormRules, UploadProps } from 'element-plus'
import * as XLSX from 'xlsx'
import { productAvailableStock, productStockInBatchCreate, productStockInCreate } from '@/api/stock'
import { getProductOptions } from '@/api/product'

const loading = ref(false)
const tableData = ref<any[]>([])
const isMobile = ref(false)
const productOptions = ref<any[]>([])
const importing = ref(false)
const guideVisible = ref(false)

const productGuideRows = [
  { name: '客户名称', required: '必填', example: '光聚达', desc: '客户简称或客户编码' },
  { name: '生产单号', required: '必填', example: 'SC20260513001', desc: '对应生产单号' },
  { name: '产品编码', required: '建议填写', example: 'P-001', desc: '用于自动匹配产品资料' },
  { name: '产品名称', required: '必填', example: '玻璃盖板', desc: '产品名称' },
  { name: '产品类型', required: '可选', example: '2D', desc: '产品分类或类型' },
  { name: '规格(mm)', required: '必填', example: '280*254*1.1', desc: '产品规格' },
  { name: '单位', required: '必填', example: 'PCS', desc: '为空时默认 PCS' },
  { name: '入库数量', required: '必填', example: '100', desc: '必须是大于 0 的整数' },
  { name: '最低库存量', required: '可选', example: '20', desc: '为空时按 0 处理' },
  { name: '单价', required: '可选', example: '3.5', desc: '为空时按 0 处理' },
  { name: '备注', required: '可选', example: '首批入库', desc: '补充说明' }
]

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
        const rawProductCode = String(item.product_code || '').trim()
        const rawPurchaseOrderNo = String(item.purchase_order_no || '').trim()
        const fallbackProductCode = String(item.product?.product_code || '').trim()
        const displayProductCode = !rawProductCode || rawProductCode === rawPurchaseOrderNo
          ? (fallbackProductCode || rawProductCode)
          : rawProductCode
        let warningStatus = 'normal'
        if (currentStock <= 0) {
          warningStatus = 'out_of_stock'
        } else if (currentStock < minStock) {
          warningStatus = 'low_stock'
        }
        
        return {
          customerName: item.customer_code || item.customer || '',
          productionNo: item.production_no || '',
          productCode: displayProductCode,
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

const getCellValue = (row: Record<string, any>, keys: string[]) => {
  for (const key of keys) {
    const value = row[key]
    if (value !== undefined && value !== null && String(value).trim() !== '') {
      return String(value).trim()
    }
  }
  return ''
}

const getNumberValue = (row: Record<string, any>, keys: string[]) => {
  const value = getCellValue(row, keys)
  if (!value) return 0
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : Number.NaN
}

const findProductByExcelRow = (productCode: string, productName: string, specification: string) => {
  const code = productCode.trim().toLowerCase()
  const name = productName.trim().toLowerCase()
  const spec = specification.trim().toLowerCase()
  return productOptions.value.find((item: any) => {
    const itemCode = String(item.product_code || '').trim().toLowerCase()
    const itemName = String(item.product_name || '').trim().toLowerCase()
    const itemSpec = String(item.specification || '').trim().toLowerCase()
    if (code && itemCode === code) return true
    return name && itemName === name && (!spec || itemSpec === spec)
  })
}

const parseProductExcelRows = (rows: Record<string, any>[]) => {
  const payloadItems: any[] = []
  const errors: string[] = []

  rows.forEach((row, index) => {
    const rowNo = index + 2
    const customerName = getCellValue(row, ['客户名称', '客户', '客户编码'])
    const productionNo = getCellValue(row, ['生产单号', '生产订单号'])
    const productCode = getCellValue(row, ['产品编码', '产品编号'])
    const productName = getCellValue(row, ['产品名称', '名称'])
    const productType = getCellValue(row, ['产品类型', '类型'])
    const specification = getCellValue(row, ['规格(mm)', '规格', '规格型号'])
    const unit = getCellValue(row, ['单位']) || 'PCS'
    const inboundQty = getNumberValue(row, ['入库数量', '数量'])
    const minStock = getNumberValue(row, ['最低库存量', '最低库存'])
    const price = getNumberValue(row, ['单价', '价格'])
    const remark = getCellValue(row, ['备注'])

    if (!customerName) errors.push(`第${rowNo}行：客户名称不能为空`)
    if (!productionNo) errors.push(`第${rowNo}行：生产单号不能为空`)
    if (!productName) errors.push(`第${rowNo}行：产品名称不能为空`)
    if (!specification) errors.push(`第${rowNo}行：规格不能为空`)
    if (!unit) errors.push(`第${rowNo}行：单位不能为空`)
    if (!Number.isFinite(inboundQty) || inboundQty <= 0 || !Number.isInteger(inboundQty)) errors.push(`第${rowNo}行：入库数量必须是大于 0 的整数`)
    if (!Number.isFinite(minStock) || minStock < 0) errors.push(`第${rowNo}行：最低库存量必须是大于等于 0 的数字`)
    if (!Number.isFinite(price) || price < 0) errors.push(`第${rowNo}行：单价必须是大于等于 0 的数字`)

    const selectedProduct = findProductByExcelRow(productCode, productName, specification)
    payloadItems.push({
      customer_code: customerName,
      production_no: productionNo,
      product_id: selectedProduct?.product_id || selectedProduct?.id || 0,
      product_code: selectedProduct?.product_code || productCode,
      material_name: selectedProduct?.product_name || productName,
      product_type: selectedProduct?.product_type || productType,
      specification: selectedProduct?.specification || specification,
      unit: selectedProduct?.unit || unit,
      stock_in_quantity: inboundQty,
      min_stock: minStock,
      price,
      remark
    })
  })

  return { payloadItems, errors }
}

const handleExcelImport: UploadProps['beforeUpload'] = async (file) => {
  if (importing.value) return false
  importing.value = true
  try {
    const buffer = await file.arrayBuffer()
    const workbook = XLSX.read(buffer, { type: 'array' })
    const firstSheetName = workbook.SheetNames[0]
    const firstSheet = firstSheetName ? workbook.Sheets[firstSheetName] : undefined
    if (!firstSheetName || !firstSheet) {
      ElMessage.error('Excel 文件没有工作表')
      return false
    }

    const rows = XLSX.utils.sheet_to_json<Record<string, any>>(firstSheet as XLSX.WorkSheet, { defval: '' })
    if (!rows.length) {
      ElMessage.error('Excel 表格没有可导入的数据')
      return false
    }

    const { payloadItems, errors } = parseProductExcelRows(rows)
    if (errors.length) {
      ElMessage.error(errors.slice(0, 5).join('；'))
      return false
    }

    const res = await productStockInBatchCreate({ items: payloadItems })
    if (res.code === 200) {
      ElMessage.success(`成功导入 ${payloadItems.length} 条产品入库记录`)
      await fetchList()
    } else {
      ElMessage.error(res.message || '批量导入失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '解析或导入 Excel 失败')
  } finally {
    importing.value = false
  }
  return false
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

.action-buttons {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.guide-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.guide-content p {
  margin: 0;
  color: #606266;
  line-height: 1.6;
}

.guide-tips {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px 14px;
  background: #f5f7fa;
  border-radius: 8px;
}
</style>
