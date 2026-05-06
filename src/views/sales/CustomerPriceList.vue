<template>
  <div class="customer-price-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">客户价格表单</div>
        <div class="header-actions">
          <el-button type="primary" size="large" @click="handleAdd">
            <el-icon><Plus /></el-icon> 新增价格
          </el-button>
          <el-button type="success" plain size="large" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="large" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <el-form :inline="true" :model="queryForm" class="query-form">
        <el-form-item label="客户名称">
          <el-input v-model="queryForm.customer_name" placeholder="请输入客户名称" clearable @keyup.enter="handleQuery" />
        </el-form-item>
        <el-form-item label="产品名称">
          <el-input
            v-model="queryForm.product_name"
            placeholder="请输入产品名称或编码"
            clearable
            @keyup.enter="handleQuery"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleQuery">查询</el-button>
          <el-button @click="resetQuery">重置</el-button>
        </el-form-item>
      </el-form>

      <el-table :data="pagedTableData" border style="width: 100%" v-loading="loading">
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :min-width="col.minWidth"
            :sortable="col.sortable"
            :align="col.align"
          >
            <template v-if="col.prop === 'unit_price'" #default="scope">
              <span class="price-text">¥ {{ formatPrice(scope.row.unit_price) }}</span>
            </template>
          </el-table-column>
        </template>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" link @click="handleEdit(scope.row)">编辑</el-button>
            <el-popconfirm title="确定删除此价格记录吗？" @confirm="handleDelete(scope.row.price_id)">
              <template #reference>
                <el-button type="danger" size="small" link>删除</el-button>
              </template>
            </el-popconfirm>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <el-dialog v-model="showColumnSetting" title="表格列设置" width="400px">
      <el-checkbox-group v-model="visibleColumns">
        <div v-for="col in allColumns" :key="col.prop" class="column-checkbox">
          <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </el-dialog>

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增客户价格' : '编辑客户价格'"
      width="640px"
      destroy-on-close
    >
      <el-form ref="priceFormRef" :model="priceForm" :rules="rules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户名称" prop="customer_id">
              <el-select
                v-model="priceForm.customer_id"
                placeholder="请选择客户"
                style="width: 100%"
                filterable
                clearable
                @change="handleCustomerChange"
              >
                <el-option
                  v-for="item in customerOptions"
                  :key="item.id"
                  :label="`${item.name}${item.code ? ` (${item.code})` : ''}`"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户编号">
              <el-input v-model="priceForm.customer_code" disabled placeholder="选择客户后自动带入" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="产品资料" prop="product_id">
              <el-select
                v-model="priceForm.product_id"
                placeholder="请选择产品资料"
                style="width: 100%"
                filterable
                clearable
                @change="handleProductChange"
              >
                <el-option
                  v-for="item in productOptions"
                  :key="getProductOptionId(item)"
                  :label="buildProductLabel(item)"
                  :value="getProductOptionId(item)"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品编码">
              <el-input v-model="priceForm.product_code" disabled placeholder="选择产品后自动带入" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品名称" prop="product_name">
              <el-input
                v-model="priceForm.product_name"
                :readonly="Boolean(priceForm.product_id)"
                placeholder="请选择产品或手动输入历史产品"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品规格">
              <el-input
                v-model="priceForm.specification"
                :readonly="Boolean(priceForm.product_id)"
                placeholder="选择产品后自动带入"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品单价" prop="unit_price">
              <el-input-number
                v-model="priceForm.unit_price"
                :precision="2"
                :step="0.1"
                :min="0"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注">
              <el-input v-model="priceForm.remark" type="textarea" placeholder="请输入备注信息" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Printer, Setting } from '@element-plus/icons-vue'
import { customerPriceCreate, customerPriceDelete, customerPriceList, customerPriceUpdate } from '@/api/customerPrice'
import { getCustomerList } from '@/api/customer'
import { getProductOptions } from '@/api/product'
import printJS from 'print-js'

type CustomerOption = {
  id: number
  name: string
  code: string
}

type ProductOption = {
  id?: number
  product_id?: number
  product_code?: string
  product_name?: string
  specification?: string
}

type PriceFormModel = {
  price_id?: number
  customer_id?: number
  customer_name: string
  customer_code: string
  product_id?: number
  product_code: string
  product_name: string
  specification: string
  unit_price: number
  remark: string
}

const loading = ref(false)
const submitLoading = ref(false)
const tableData = ref<any[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const customerOptions = ref<CustomerOption[]>([])
const productOptions = ref<ProductOption[]>([])

const queryForm = reactive({
  customer_name: '',
  product_name: ''
})

const showColumnSetting = ref(false)
const allColumns = [
  { prop: 'customer_name', label: '客户名称', minWidth: '150', sortable: true },
  { prop: 'customer_code', label: '客户编号', minWidth: '120', sortable: true },
  { prop: 'product_code', label: '产品编码', minWidth: '130', sortable: true },
  { prop: 'product_name', label: '产品名称', minWidth: '150', sortable: false },
  { prop: 'specification', label: '产品规格', minWidth: '150', sortable: false },
  { prop: 'unit_price', label: '产品单价', minWidth: '120', sortable: true, align: 'right' },
  { prop: 'remark', label: '备注', minWidth: '150', sortable: false }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return tableData.value.slice(start, start + pageSize.value)
})

const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const priceFormRef = ref<FormInstance>()
const priceForm = reactive<PriceFormModel>({
  price_id: undefined,
  customer_id: undefined,
  customer_name: '',
  customer_code: '',
  product_id: undefined,
  product_code: '',
  product_name: '',
  specification: '',
  unit_price: 0,
  remark: ''
})

const rules = reactive<FormRules<PriceFormModel>>({
  customer_id: [{ required: true, message: '请选择客户', trigger: 'change' }],
  product_id: [{
    validator: (_rule, value, callback) => {
      if (dialogType.value === 'add' && !value) {
        callback(new Error('新增报价时请选择产品资料'))
        return
      }
      callback()
    },
    trigger: 'change'
  }],
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  unit_price: [{ required: true, message: '请输入产品单价', trigger: 'blur' }]
})

function resetPriceForm() {
  Object.assign(priceForm, {
    price_id: undefined,
    customer_id: undefined,
    customer_name: '',
    customer_code: '',
    product_id: undefined,
    product_code: '',
    product_name: '',
    specification: '',
    unit_price: 0,
    remark: ''
  })
}

function getProductOptionId(item: ProductOption) {
  return Number(item.product_id || item.id || 0)
}

function buildProductLabel(item: ProductOption) {
  const code = String(item.product_code || '').trim()
  const name = String(item.product_name || '').trim()
  const spec = String(item.specification || '').trim()
  const namePart = name || '未命名产品'
  const specPart = spec ? ` / ${spec}` : ''
  return code ? `${code} - ${namePart}${specPart}` : `${namePart}${specPart}`
}

function fillProductFields(selected?: ProductOption) {
  if (!selected) {
    priceForm.product_code = ''
    if (dialogType.value === 'add') {
      priceForm.product_name = ''
      priceForm.specification = ''
    }
    return
  }

  priceForm.product_code = String(selected.product_code || '').trim()
  priceForm.product_name = String(selected.product_name || '').trim()
  priceForm.specification = String(selected.specification || '').trim()
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await customerPriceList(queryForm)
    if (res.code === 200) {
      tableData.value = Array.isArray(res.data) ? res.data : []
      total.value = tableData.value.length
    }
  } catch (error) {
    console.error('获取价格列表失败:', error)
  } finally {
    loading.value = false
  }
}

const fetchCustomers = async () => {
  try {
    const res = await getCustomerList()
    if (res.code === 200) {
      customerOptions.value = (res.data || []).map((c: any) => ({
        id: Number(c.customer_id || c.id || 0),
        name: String(c.customer_name || c.name || '').trim(),
        code: String(c.customer_code || c.code || '').trim()
      })).filter((item: CustomerOption) => item.id > 0)
    }
  } catch (error) {
    console.error('获取客户列表失败:', error)
  }
}

const fetchProducts = async () => {
  try {
    const res = await getProductOptions()
    if (res.code === 200) {
      productOptions.value = Array.isArray(res.data) ? res.data : []
    }
  } catch (error) {
    console.error('获取产品列表失败:', error)
  }
}

const handleQuery = () => {
  currentPage.value = 1
  fetchList()
}

const resetQuery = () => {
  queryForm.customer_name = ''
  queryForm.product_name = ''
  handleQuery()
}

const handleAdd = () => {
  dialogType.value = 'add'
  resetPriceForm()
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogType.value = 'edit'
  Object.assign(priceForm, {
    price_id: row.price_id,
    customer_id: Number(row.customer_id || 0) || undefined,
    customer_name: String(row.customer_name || '').trim(),
    customer_code: String(row.customer_code || '').trim(),
    product_id: Number(row.product_id || 0) || undefined,
    product_code: String(row.product_code || row.product?.product_code || '').trim(),
    product_name: String(row.product_name || row.product?.product_name || '').trim(),
    specification: String(row.specification || row.product?.specification || '').trim(),
    unit_price: Number(row.unit_price ?? 0),
    remark: String(row.remark || '').trim()
  })
  dialogVisible.value = true
}

const handleCustomerChange = (val?: number) => {
  const customer = customerOptions.value.find(c => c.id === val)
  if (!customer) {
    if (dialogType.value === 'add') {
      priceForm.customer_name = ''
      priceForm.customer_code = ''
    }
    return
  }
  priceForm.customer_name = customer.name
  priceForm.customer_code = customer.code
}

const handleProductChange = (val?: number) => {
  const selectedProduct = productOptions.value.find(item => getProductOptionId(item) === Number(val || 0))
  fillProductFields(selectedProduct)
}

const submitForm = async () => {
  if (!priceFormRef.value) return
  await priceFormRef.value.validate(async (valid) => {
    if (!valid) return

    submitLoading.value = true
    try {
      const payload = {
        customer_id: priceForm.customer_id,
        customer_name: priceForm.customer_name.trim(),
        customer_code: priceForm.customer_code.trim(),
        product_id: priceForm.product_id || 0,
        product_code: priceForm.product_code.trim(),
        product_name: priceForm.product_name.trim(),
        specification: priceForm.specification.trim(),
        unit_price: Number(priceForm.unit_price || 0),
        remark: priceForm.remark.trim()
      }

      const res = dialogType.value === 'add'
        ? await customerPriceCreate(payload)
        : await customerPriceUpdate(priceForm.price_id!, payload)

      if (res.code === 200) {
        ElMessage.success(dialogType.value === 'add' ? '新增成功' : '修改成功')
        dialogVisible.value = false
        fetchList()
      } else {
        ElMessage.error(res.message || '提交失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '提交失败')
    } finally {
      submitLoading.value = false
    }
  })
}

const handleDelete = async (id: number) => {
  try {
    const res = await customerPriceDelete(id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      fetchList()
    } else {
      ElMessage.error(res.message || '删除失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '删除失败')
  }
}

const formatPrice = (price: number) => {
  return Number(price || 0).toFixed(2).replace(/\d(?=(\d{3})+\.)/g, '$&,')
}

const handleSizeChange = (val: number) => {
  currentPage.value = 1
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const printTable = () => {
  if (tableData.value.length === 0) {
    ElMessage.warning('暂无数据可打印')
    return
  }

  const printColumns = allColumns.filter(col => visibleColumns.value.includes(col.prop))
  if (printColumns.length === 0) {
    ElMessage.warning('请至少选择一列打印')
    return
  }

  const printData = tableData.value.map((item: any) => {
    const row: any = {}
    printColumns.forEach(col => {
      row[col.prop] = col.prop === 'unit_price'
        ? `¥ ${formatPrice(item.unit_price)}`
        : (item[col.prop] || '')
    })
    return row
  })

  printJS({
    printable: printData,
    properties: printColumns.map(col => ({
      field: col.prop,
      displayName: col.label
    })),
    type: 'json',
    header: '<h2 style="text-align:center;">客户价格明细表</h2>',
    gridHeaderStyle: 'border: 1px solid #000; padding: 8px; text-align: center; font-weight: bold; background-color: #f2f2f2;',
    gridStyle: 'border: 1px solid #000; padding: 8px; text-align: center;'
  })
}

onMounted(() => {
  fetchList()
  fetchCustomers()
  fetchProducts()
})
</script>

<style scoped>
.customer-price-container {
  padding: 0;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  gap: 15px;
}

.query-form {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 4px;
  margin-bottom: 20px;
}

.price-text {
  font-weight: bold;
  color: #f56c6c;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-table th.el-table__cell) {
  background-color: #f5f7fa;
  color: #333;
  font-weight: bold;
}
</style>
