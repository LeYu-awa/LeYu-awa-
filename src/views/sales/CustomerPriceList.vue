<template>
  <div class="customer-price-container">
    <div class="price-hero">
      <div>
        <div class="eyebrow">Customer Price Center</div>
        <h2>客户价格中心</h2>
        <p>按客户独立维护产品单价，支持批量导入、快速编辑与批量清理。</p>
      </div>
      <div class="hero-stats">
        <div class="stat-card">
          <span>{{ customerOptions.length }}</span>
          <label>客户数</label>
        </div>
        <div class="stat-card">
          <span>{{ tableData.length }}</span>
          <label>价格记录</label>
        </div>
        <div class="stat-card accent">
          <span>{{ dirtyRows.size }}</span>
          <label>待保存</label>
        </div>
      </div>
    </div>

    <el-row :gutter="18" class="content-grid">
      <el-col :xs="24" :md="6" :lg="5">
        <el-card class="customer-card modern-card" shadow="never">
          <template #header>
            <div class="side-header">
              <div>
                <div class="panel-title">客户文件夹</div>
                <div class="panel-subtitle">点击客户后查看该客户表格</div>
              </div>
            </div>
          </template>
          <el-input v-model="customerKeyword" placeholder="搜索客户" clearable class="customer-search" />
          <el-tree
            class="customer-tree"
            :data="customerTree"
            node-key="id"
            default-expand-all
            highlight-current
            :filter-node-method="filterCustomerNode"
            ref="customerTreeRef"
            @node-click="handleCustomerNodeClick"
          />
        </el-card>
      </el-col>

      <el-col :xs="24" :md="18" :lg="19">
        <el-card class="main-card modern-card" shadow="never">
          <div class="page-title-container">
            <div>
              <div class="page-title">客户价格表</div>
              <div class="selected-customer">
                {{ selectedCustomerName ? `当前客户：${selectedCustomerName}` : '请先从左侧选择客户文件夹' }}
                <span v-if="selectedSheetName"> / 当前表格：{{ selectedSheetName }}</span>
              </div>
            </div>
            <div class="header-actions">
              <el-button class="primary-action" type="primary" size="large" @click="openSheetDialog" :disabled="!selectedCustomerId">
                <el-icon><Plus /></el-icon> 新建表格
              </el-button>
              <el-button class="primary-action" type="primary" size="large" @click="handleAdd" :disabled="!selectedSheetId">
                <el-icon><Plus /></el-icon> 新增
              </el-button>
              <el-button class="soft-action" plain size="large" @click="downloadTemplate" :disabled="!selectedCustomerId">
                模板
              </el-button>
              <el-upload :auto-upload="false" :show-file-list="false" accept=".xlsx,.xls" :on-change="handleImportFile">
                <el-button class="success-action" type="success" size="large" :disabled="!selectedCustomerId" :loading="importLoading">导入</el-button>
              </el-upload>
              <el-button class="soft-action" plain size="large" @click="importGuideVisible = true">使用说明</el-button>
              <el-button class="soft-action" plain size="large" @click="exportCurrentPrices" :disabled="tableData.length === 0">
                导出
              </el-button>
              <el-button class="soft-action" type="primary" plain size="large" @click="saveEditedRows" :disabled="dirtyRows.size === 0" :loading="batchSaving">
                保存 {{ dirtyRows.size }}
              </el-button>
              <el-button class="danger-action" type="danger" plain size="large" :disabled="selectedRows.length === 0" :loading="batchDeleting" @click="handleBatchDelete">
                删除 {{ selectedRows.length }}
              </el-button>
              <el-button class="soft-action" type="primary" plain size="large" @click="printTable">
                <el-icon><Printer /></el-icon> 打印
              </el-button>
            </div>
          </div>

          <el-form :model="queryForm" class="query-form">
            <el-row :gutter="16">
              <el-col :xs="24" :sm="12" :md="8">
                <el-form-item label="客户表格">
                  <el-select v-model="selectedSheetId" placeholder="请选择当前客户的表格" style="width: 100%" :disabled="!selectedCustomerId" @change="handleSheetChange">
                    <el-option v-for="sheet in priceSheets" :key="sheet.sheet_id" :label="sheetLabel(sheet)" :value="sheet.sheet_id" />
                  </el-select>
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="12" :md="8">
                <el-form-item label="产品名称">
                  <el-input v-model="queryForm.product_name" placeholder="请输入产品名称或编码" clearable @keyup.enter="handleQuery" />
                </el-form-item>
              </el-col>
              <el-col :xs="24" :sm="24" :md="8">
                <el-form-item>
                  <el-button type="primary" @click="handleQuery">查询</el-button>
                  <el-button @click="resetQuery">重置</el-button>
                </el-form-item>
              </el-col>
            </el-row>
          </el-form>

          <el-table class="price-table" :data="pagedTableData" style="width: 100%" v-loading="loading" @selection-change="handleSelectionChange">
            <el-table-column type="selection" width="48" fixed="left" />
            <el-table-column prop="customer_name" label="客户名称" min-width="150" sortable />
            <el-table-column prop="customer_code" label="客户编号" min-width="120" sortable />
            <el-table-column prop="product_code" label="产品编码" min-width="130" sortable />
            <el-table-column prop="product_name" label="产品名称" min-width="150" />
            <el-table-column prop="specification" label="产品规格" min-width="150" />
            <el-table-column prop="unit_price" label="产品单价" min-width="150" align="right" sortable>
              <template #default="scope">
                <el-input-number
                  v-model="scope.row.unit_price"
                  :precision="2"
                  :step="0.1"
                  :min="0"
                  size="small"
                  style="width: 130px"
                  @change="markDirty(scope.row)"
                />
              </template>
            </el-table-column>
            <el-table-column prop="remark" label="备注" min-width="180">
              <template #default="scope">
                <el-input v-model="scope.row.remark" size="small" clearable @input="markDirty(scope.row)" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="140" fixed="right">
              <template #default="scope">
                <el-button type="primary" size="small" link @click="handleEdit(scope.row)">编辑</el-button>
                <el-button type="danger" size="small" link @click="handleDelete(scope.row)">删除</el-button>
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
      </el-col>
    </el-row>

    <el-dialog v-model="importGuideVisible" title="客户价格Excel导入说明" width="780px" top="8vh" class="import-guide-dialog">
      <div class="import-guide-panel">
        <div class="import-guide-intro">用于给当前选中的客户和价格表册批量导入产品单价。导入前必须先在左侧选择客户，并在上方选择客户表格，导入的数据只会进入当前客户当前表格。</div>
        <div class="import-guide-section">
          <div class="import-guide-title">支持格式</div>
          <div class="import-guide-item"><span>1</span>支持系统模板 .xlsx：产品编码、单价、备注。</div>
          <div class="import-guide-item"><span>2</span>兼容客户报价单 .xlsx/.xls：系统会识别产品名称、规格、价格或单价。</div>
          <div class="import-guide-item"><span>3</span>也兼容横向报价表：规格写在表头，多列规格对应多列价格。</div>
        </div>
        <div class="import-guide-section">
          <div class="import-guide-title">模板导入要求</div>
          <div class="import-guide-text">推荐使用“模板”按钮下载。第一列产品编码，第二列单价，第三列备注；第一行是表头，第二行开始填写数据。产品编码用于匹配系统产品资料。</div>
        </div>
        <div class="import-guide-section">
          <div class="import-guide-title">客户报价单导入要求</div>
          <div class="import-guide-text">报价单中需要能识别出产品名称或材料名称、规格或规格型号、价格或单价。系统会根据名称和规格尝试匹配产品，并把价格写入当前客户价格表。</div>
        </div>
        <div class="import-guide-tip">导入结果会提示新增、更新和失败数量；若失败，请优先检查产品编码、产品名称、规格和价格是否能对应系统产品资料。</div>
      </div>
    </el-dialog>

    <el-dialog v-model="dialogVisible" :title="dialogType === 'add' ? '新增客户价格' : '编辑客户价格'" width="640px" destroy-on-close>
      <el-form ref="priceFormRef" :model="priceForm" :rules="rules" label-width="100px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户名称" prop="customer_id">
              <el-select v-model="priceForm.customer_id" placeholder="请选择客户" style="width: 100%" filterable clearable @change="handleCustomerChange">
                <el-option v-for="item in customerOptions" :key="item.id" :label="`${item.name}${item.code ? ` (${item.code})` : ''}`" :value="item.id" />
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
              <el-select v-model="priceForm.product_id" placeholder="请选择产品资料" style="width: 100%" filterable clearable @change="handleProductChange">
                <el-option v-for="item in productOptions" :key="getProductOptionId(item)" :label="buildProductLabel(item)" :value="getProductOptionId(item)" />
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
              <el-input v-model="priceForm.product_name" :readonly="Boolean(priceForm.product_id)" placeholder="请选择产品或手动输入历史产品" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品规格">
              <el-input v-model="priceForm.specification" :readonly="Boolean(priceForm.product_id)" placeholder="选择产品后自动带入" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品单价" prop="unit_price">
              <el-input-number v-model="priceForm.unit_price" :precision="2" :step="0.1" :min="0" style="width: 100%" />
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

    <el-dialog v-model="sheetDialogVisible" title="新建客户价格表格" width="520px" destroy-on-close>
      <el-form label-width="96px">
        <el-form-item label="所属客户">
          <el-input :model-value="selectedCustomerName" disabled />
        </el-form-item>
        <el-form-item label="表格名称" required>
          <el-input v-model="sheetForm.sheet_name" placeholder="例如：年度价格表、临时报价表" />
        </el-form-item>
        <el-form-item label="表格编号">
          <el-input v-model="sheetForm.sheet_code" placeholder="不填则后端自动使用名称生成" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="sheetForm.remark" type="textarea" placeholder="请输入备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="sheetDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitSheetForm" :loading="sheetSaving">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Printer } from '@element-plus/icons-vue'
import {
  customerPriceBatchDelete,
  customerPriceBatchUpdate,
  customerPriceCreate,
  customerPriceDelete,
  customerPriceImport,
  customerPriceList,
  customerPriceSheetCreate,
  customerPriceSheetList,
  customerPriceUpdate
} from '@/api/customerPrice'
import { getCustomerList } from '@/api/customer'
import { getProductOptions } from '@/api/product'

type CustomerOption = { id: number; name: string; code: string }
type ProductOption = { id?: number; product_id?: number; product_code?: string; product_name?: string; specification?: string }
type PriceSheet = { sheet_id: number; customer_id: number; sheet_name: string; sheet_code: string; price_count?: number; is_default?: boolean; remark?: string }
type TreeNode = { id: string | number; label: string; customer?: CustomerOption; children?: TreeNode[] }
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
const batchSaving = ref(false)
const batchDeleting = ref(false)
const importLoading = ref(false)
const importGuideVisible = ref(false)
const tableData = ref<any[]>([])
const selectedRows = ref<any[]>([])
const dirtyRows = reactive(new Set<number>())
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const customerOptions = ref<CustomerOption[]>([])
const productOptions = ref<ProductOption[]>([])
const selectedCustomerId = ref<number>()
const selectedCustomerName = ref('')
const priceSheets = ref<PriceSheet[]>([])
const selectedSheetId = ref<number>()
const selectedSheetName = computed(() => priceSheets.value.find(sheet => sheet.sheet_id === selectedSheetId.value)?.sheet_name || '')
const sheetDialogVisible = ref(false)
const sheetSaving = ref(false)
const sheetForm = reactive({ sheet_name: '', sheet_code: '', remark: '' })
const customerKeyword = ref('')
const customerTreeRef = ref<any>()

const queryForm = reactive({ product_name: '' })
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
  product_id: [{ required: true, message: '请选择产品资料', trigger: 'change' }],
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  unit_price: [{ required: true, message: '请输入产品单价', trigger: 'blur' }]
})

const customerTree = computed<TreeNode[]>(() => {
  const children = customerOptions.value.map(customer => ({ id: customer.id, label: `${customer.name}${customer.code ? ` (${customer.code})` : ''}`, customer }))
  return [{ id: 'all', label: '全部客户', children }]
})

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return tableData.value.slice(start, start + pageSize.value)
})

watch(customerKeyword, value => customerTreeRef.value?.filter(value))

function filterCustomerNode(value: string, data: any) {
  if (!value) return true
  return String(data.label || '').includes(value)
}

async function handleCustomerNodeClick(node: TreeNode) {
  if (node.id === 'all') {
    selectedCustomerId.value = undefined
    selectedCustomerName.value = ''
    priceSheets.value = []
    selectedSheetId.value = undefined
    tableData.value = []
    total.value = 0
    return
  }
  if (!node.customer) return
  selectedCustomerId.value = node.customer.id
  selectedCustomerName.value = node.customer.name
  queryForm.product_name = ''
  await fetchSheets(node.customer)
}

function sheetLabel(sheet: PriceSheet) {
  const count = Number(sheet.price_count || 0)
  return `${sheet.sheet_name}${sheet.is_default ? '（默认）' : ''} · ${count} 条`
}

async function fetchSheets(customer?: CustomerOption) {
  if (!selectedCustomerId.value) return
  const currentCustomer = customer || customerOptions.value.find(item => item.id === selectedCustomerId.value)
  const previousSheetId = selectedSheetId.value
  const res = await customerPriceSheetList({ customer_id: selectedCustomerId.value, customer_name: currentCustomer?.name || selectedCustomerName.value, customer_code: currentCustomer?.code || '' })
  if (res.code === 200) {
    priceSheets.value = Array.isArray(res.data) ? res.data : []
    selectedSheetId.value = priceSheets.value.find(sheet => sheet.sheet_id === previousSheetId)?.sheet_id || priceSheets.value[0]?.sheet_id
    await fetchList()
  } else {
    ElMessage.error(res.message || '加载客户表格失败')
  }
}

function handleSheetChange() {
  fetchList()
}

function openSheetDialog() {
  if (!selectedCustomerId.value) {
    ElMessage.warning('请先选择客户文件夹')
    return
  }
  Object.assign(sheetForm, { sheet_name: `${selectedCustomerName.value}价格表`, sheet_code: '', remark: '' })
  sheetDialogVisible.value = true
}

async function submitSheetForm() {
  if (!selectedCustomerId.value) return
  if (!sheetForm.sheet_name.trim()) {
    ElMessage.warning('请输入表格名称')
    return
  }
  sheetSaving.value = true
  try {
    const res = await customerPriceSheetCreate({ customer_id: selectedCustomerId.value, sheet_name: sheetForm.sheet_name.trim(), sheet_code: sheetForm.sheet_code.trim(), remark: sheetForm.remark.trim() })
    if (res.code === 200) {
      ElMessage.success('表格创建成功')
      sheetDialogVisible.value = false
      const newSheetId = Number(res.data?.sheet_id || 0)
      selectedSheetId.value = newSheetId || selectedSheetId.value
      await fetchSheets()
      if (newSheetId) selectedSheetId.value = newSheetId
      await fetchList()
    } else {
      ElMessage.error(res.message || '创建表格失败')
    }
  } finally {
    sheetSaving.value = false
  }
}

function resetPriceForm() {
  Object.assign(priceForm, { price_id: undefined, customer_id: selectedCustomerId.value, customer_name: '', customer_code: '', product_id: undefined, product_code: '', product_name: '', specification: '', unit_price: 0, remark: '' })
  if (selectedCustomerId.value) handleCustomerChange(selectedCustomerId.value)
}

function getProductOptionId(item: ProductOption) {
  return Number(item.product_id || item.id || 0)
}

function buildProductLabel(item: ProductOption) {
  const code = String(item.product_code || '').trim()
  const name = String(item.product_name || '').trim() || '未命名产品'
  const spec = String(item.specification || '').trim()
  return code ? `${code} - ${name}${spec ? ` / ${spec}` : ''}` : `${name}${spec ? ` / ${spec}` : ''}`
}

function fillProductFields(selected?: ProductOption) {
  priceForm.product_code = String(selected?.product_code || '').trim()
  priceForm.product_name = String(selected?.product_name || '').trim()
  priceForm.specification = String(selected?.specification || '').trim()
}

async function fetchList() {
  if (!selectedCustomerId.value || !selectedSheetId.value) {
    tableData.value = []
    total.value = 0
    return
  }
  loading.value = true
  try {
    const params = { customer_id: selectedCustomerId.value, sheet_id: selectedSheetId.value, product_name: queryForm.product_name }
    const res = await customerPriceList(params)
    if (res.code === 200) {
      tableData.value = (Array.isArray(res.data) ? res.data : []).map((item: any) => ({ ...item, unit_price: Number(item.unit_price || 0), remark: String(item.remark || '') }))
      total.value = tableData.value.length
      dirtyRows.clear()
      selectedRows.value = []
    }
  } finally {
    loading.value = false
  }
}

async function fetchCustomers() {
  const res = await getCustomerList()
  if (res.code === 200) {
    customerOptions.value = (res.data || []).map((c: any) => ({ id: Number(c.customer_id || c.id || 0), name: String(c.customer_name || c.name || '').trim(), code: String(c.customer_code || c.code || '').trim() })).filter((item: CustomerOption) => item.id > 0)
  }
}

async function fetchProducts() {
  const res = await getProductOptions()
  if (res.code === 200) productOptions.value = Array.isArray(res.data) ? res.data : []
}

function handleQuery() {
  currentPage.value = 1
  fetchList()
}

function resetQuery() {
  queryForm.product_name = ''
  handleQuery()
}

async function ensureProductsLoaded() {
  if (productOptions.value.length > 0) return
  await fetchProducts()
}

async function handleAdd() {
  if (!selectedSheetId.value) {
    ElMessage.warning('请先选择客户和表格')
    return
  }
  await ensureProductsLoaded()
  dialogType.value = 'add'
  resetPriceForm()
  dialogVisible.value = true
}

async function handleEdit(row: any) {
  await ensureProductsLoaded()
  dialogType.value = 'edit'
  Object.assign(priceForm, { price_id: row.price_id, customer_id: Number(row.customer_id || 0) || undefined, customer_name: String(row.customer_name || '').trim(), customer_code: String(row.customer_code || '').trim(), product_id: Number(row.product_id || 0) || undefined, product_code: String(row.product_code || row.product?.product_code || '').trim(), product_name: String(row.product_name || row.product?.product_name || '').trim(), specification: String(row.specification || row.product?.specification || '').trim(), unit_price: Number(row.unit_price ?? 0), remark: String(row.remark || '').trim() })
  dialogVisible.value = true
}

function handleCustomerChange(val?: number) {
  const customer = customerOptions.value.find(c => c.id === val)
  priceForm.customer_name = customer?.name || ''
  priceForm.customer_code = customer?.code || ''
}

function handleProductChange(val?: number) {
  fillProductFields(productOptions.value.find(item => getProductOptionId(item) === Number(val || 0)))
}

async function submitForm() {
  if (!priceFormRef.value) return
  await priceFormRef.value.validate(async valid => {
    if (!valid) return
    submitLoading.value = true
    try {
      const payload = { sheet_id: selectedSheetId.value, customer_id: priceForm.customer_id, customer_name: priceForm.customer_name.trim(), customer_code: priceForm.customer_code.trim(), product_id: priceForm.product_id || 0, product_code: priceForm.product_code.trim(), product_name: priceForm.product_name.trim(), specification: priceForm.specification.trim(), unit_price: Number(priceForm.unit_price || 0), remark: priceForm.remark.trim() }
      const res = dialogType.value === 'add' ? await customerPriceCreate(payload) : await customerPriceUpdate(priceForm.price_id!, payload)
      if (res.code === 200) {
        ElMessage.success(dialogType.value === 'add' ? '新增成功' : '修改成功')
        dialogVisible.value = false
        const currentSheetId = selectedSheetId.value
        await fetchSheets()
        selectedSheetId.value = currentSheetId
        fetchList()
      } else {
        ElMessage.error(res.message || '提交失败')
      }
    } finally {
      submitLoading.value = false
    }
  })
}

function markDirty(row: any) {
  if (row.price_id) dirtyRows.add(Number(row.price_id))
}

function handleSelectionChange(rows: any[]) {
  selectedRows.value = rows
}

async function saveEditedRows() {
  const rows = tableData.value.filter(row => dirtyRows.has(Number(row.price_id))).map(row => ({ price_id: row.price_id, unit_price: Number(row.unit_price || 0), remark: String(row.remark || '').trim() }))
  if (rows.length === 0) return
  batchSaving.value = true
  try {
    const res = await customerPriceBatchUpdate({ rows })
    if (res.code === 200) {
      ElMessage.success(`已保存 ${rows.length} 条修改`)
      await fetchList()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } finally {
    batchSaving.value = false
  }
}

async function handleDelete(row: any) {
  const id = Number(row?.price_id || 0)
  if (!id) {
    ElMessage.warning('当前记录缺少价格ID，无法删除')
    return
  }
  await ElMessageBox.confirm(`确定删除“${row.product_name || '此价格记录'}”吗？`, '删除确认', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' })
  const res = await customerPriceDelete(id)
  if (res.code === 200) {
    ElMessage.success('删除成功')
    const currentSheetId = selectedSheetId.value
    await fetchSheets()
    selectedSheetId.value = currentSheetId
    await fetchList()
  } else {
    ElMessage.error(res.message || '删除失败')
  }
}

async function handleBatchDelete() {
  const ids = selectedRows.value.map(row => Number(row.price_id)).filter(Boolean)
  if (ids.length === 0) {
    ElMessage.warning('请先勾选要删除的价格记录')
    return
  }
  await ElMessageBox.confirm(`确定删除选中的 ${ids.length} 条价格记录吗？`, '批量删除确认', { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' })
  batchDeleting.value = true
  try {
    const res = await customerPriceBatchDelete({ ids })
    if (res.code === 200) {
      ElMessage.success(`已删除 ${ids.length} 条记录`)
      const currentSheetId = selectedSheetId.value
      await fetchSheets()
      selectedSheetId.value = currentSheetId
      await fetchList()
    } else {
      ElMessage.error(res.message || '批量删除失败')
    }
  } finally {
    batchDeleting.value = false
  }
}

async function loadExcelTools() {
  const [{ default: ExcelJS }, { saveAs }] = await Promise.all([import('exceljs'), import('file-saver')])
  return { ExcelJS, saveAs }
}

async function downloadTemplate() {
  const { ExcelJS, saveAs } = await loadExcelTools()
  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('客户价格导入模板')
  sheet.columns = [{ header: '产品编码', key: 'product_code', width: 24 }, { header: '单价', key: 'unit_price', width: 14 }, { header: '备注', key: 'remark', width: 24 }]
  sheet.addRow({ product_code: 'PRD0001', unit_price: 0, remark: '示例行，请替换或删除' })
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), `${selectedCustomerName.value || '客户'}价格导入模板.xlsx`)
}

async function handleImportFile(file: any) {
  if (!selectedCustomerId.value || !selectedSheetId.value) {
    ElMessage.warning('请先选择客户和表格')
    return
  }
  importLoading.value = true
  try {
    const rows = await parseCustomerPriceImportRows(file)
    if (rows.length === 0) {
      ElMessage.warning('Excel 中没有可导入的数据')
      return
    }
    const res = await customerPriceImport({ customer_id: selectedCustomerId.value, sheet_id: selectedSheetId.value, import_mode: 'quotation_horizontal', rows })
    if (res.code === 200) {
      const data = res.data || {}
      ElMessage.success(`导入完成：新增 ${data.created || 0} 条，更新 ${data.updated || 0} 条，失败 ${data.failed || 0} 条`)
      if (Array.isArray(data.failures) && data.failures.length > 0) {
        ElMessage.warning(data.failures.slice(0, 3).map((item: any) => `第${item.row}行：${item.message}`).join('；'))
      }
      const currentSheetId = selectedSheetId.value
      await fetchSheets()
      selectedSheetId.value = currentSheetId
      await fetchList()
    } else {
      ElMessage.error(res.message || '导入失败')
    }
  } finally {
    importLoading.value = false
  }
}

async function parseCustomerPriceImportRows(file: any) {
  const rawFile = file?.raw || file
  const buffer = await rawFile.arrayBuffer()
  const name = String(file?.name || rawFile?.name || '').toLowerCase()
  const mimeType = String(rawFile?.type || '').toLowerCase()
  const isLegacyExcel = name.endsWith('.xls') || mimeType.includes('ms-excel')
  if (isLegacyExcel && !name.endsWith('.xlsx')) return parseQuotationWorkbookRows(buffer)
  try {
    const templateRows = await parseTemplateWorkbookRows(buffer)
    if (templateRows.length > 0) return templateRows
  } catch (error) {
    console.warn('template excel parse failed, fallback to quotation parser', error)
  }
  return parseQuotationWorkbookRows(buffer)
}

async function parseTemplateWorkbookRows(buffer: ArrayBuffer) {
  const { ExcelJS } = await loadExcelTools()
  const workbook = new ExcelJS.Workbook()
  await workbook.xlsx.load(buffer)
  const sheet = workbook.worksheets[0]
  if (!sheet) return []
  const rows: any[] = []
  sheet.eachRow((row, rowNumber) => {
    if (rowNumber === 1) return
    const productCode = getCellText(row.getCell(1).value)
    const unitPrice = Number(getCellText(row.getCell(2).value) || 0)
    const remark = getCellText(row.getCell(3).value)
    if (productCode) rows.push({ product_code: productCode, unit_price: unitPrice, remark })
  })
  return rows
}

async function parseQuotationWorkbookRows(buffer: ArrayBuffer) {
  const XLSX = await import('xlsx')
  const workbook = XLSX.read(buffer, { type: 'array', cellDates: false })
  const rows: any[] = []
  if (!Array.isArray(workbook.SheetNames) || workbook.SheetNames.length === 0) return rows
  workbook.SheetNames.forEach(sheetName => {
    const sheet = workbook.Sheets[sheetName]
    if (!sheet) return
    const data = XLSX.utils.sheet_to_json(sheet, { header: 1, raw: false, defval: '' }) as any[][]
    rows.push(...parseQuotationSheetRows(data, sheetName))
  })
  return rows
}

function parseQuotationSheetRows(data: any[][], sheetName: string) {
  const headerIndex = data.findIndex(row => row.some(cell => isHeaderText(cell, ['材料名称', '产品名称', '品名'])) && row.some(cell => isHeaderText(cell, ['规格', '规格型号'])) && row.some(cell => isHeaderText(cell, ['价格', '单价'])))
  if (headerIndex >= 0) return parseVerticalQuotationRows(data, headerIndex, sheetName)
  return parseHorizontalQuotationRows(data, sheetName)
}

function parseVerticalQuotationRows(data: any[][], headerIndex: number, sheetName: string) {
  const header = data[headerIndex] || []
  const productNameIndex = findHeaderIndex(header, ['材料名称', '产品名称', '品名'])
  const brandIndex = findHeaderIndex(header, ['牌号', '型号'])
  const specificationIndex = findHeaderIndex(header, ['规格', '规格型号'])
  const priceIndex = findHeaderIndex(header, ['价格', '单价'])
  const remarkIndex = findHeaderIndex(header, ['单', '备注'])
  const rows: any[] = []
  for (let i = headerIndex + 1; i < data.length; i++) {
    const row = data[i] || []
    const productName = getCellText(row[productNameIndex])
    const brand = brandIndex >= 0 ? getCellText(row[brandIndex]) : ''
    const specification = getCellText(row[specificationIndex])
    const unitPrice = parsePriceValue(row[priceIndex])
    const remark = [brand, remarkIndex >= 0 ? getCellText(row[remarkIndex]) : '', sheetName].filter(Boolean).join(' / ')
    if (productName && specification && unitPrice !== undefined) rows.push({ product_name: productName, specification, unit_price: unitPrice, remark })
  }
  return rows
}

function parseHorizontalQuotationRows(data: any[][], sheetName: string) {
  const rows: any[] = []
  const headerIndex = data.findIndex(row => row.filter(cell => looksLikeSpecification(getCellText(cell))).length >= 2)
  if (headerIndex < 0) return rows
  const header = data[headerIndex] || []
  const specColumns = header.map((cell, index) => ({ index, specification: getCellText(cell) })).filter(item => looksLikeSpecification(item.specification))
  const firstSpecColumn = specColumns[0]
  if (!firstSpecColumn) return rows
  for (let i = headerIndex + 1; i < data.length; i++) {
    const row = data[i] || []
    const productName = getCellText(row.find((cell, index) => index < firstSpecColumn.index && getCellText(cell) && !looksLikeSpecification(getCellText(cell)))) || sheetName
    specColumns.forEach(column => {
      const unitPrice = parsePriceValue(row[column.index])
      if (unitPrice !== undefined) rows.push({ product_name: productName, specification: column.specification, unit_price: unitPrice, remark: sheetName })
    })
  }
  return rows
}

function findHeaderIndex(row: any[], names: string[]) {
  return row.findIndex(cell => isHeaderText(cell, names))
}

function isHeaderText(value: any, names: string[]) {
  const text = getCellText(value)
  return names.some(name => text.includes(name))
}

function getCellText(value: any) {
  if (value == null) return ''
  if (typeof value === 'object' && 'text' in value) return String(value.text || '').trim()
  if (typeof value === 'object' && 'result' in value) return String(value.result || '').trim()
  if (typeof value === 'object' && 'richText' in value) return value.richText.map((item: any) => item.text || '').join('').trim()
  return String(value).replace(/\s+/g, ' ').trim()
}

function parsePriceValue(value: any) {
  const text = getCellText(value).replace(/,/g, '')
  if (!text || text === '-' || text === '/') return undefined
  const match = text.match(/-?\d+(?:\.\d+)?/)
  if (!match) return undefined
  const price = Number(match[0])
  return Number.isFinite(price) && price >= 0 ? price : undefined
}

function looksLikeSpecification(value: string) {
  const text = value.trim()
  return /^\d+(?:\.\d+)?\s*[x*×]\s*\d+(?:\.\d+)?(?:\s*[x*×]\s*\d+(?:\.\d+)?)?$/i.test(text)
}

async function exportCurrentPrices() {
  const { ExcelJS, saveAs } = await loadExcelTools()
  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('客户价格表')
  sheet.columns = [
    { header: '客户名称', key: 'customer_name', width: 20 },
    { header: '客户编号', key: 'customer_code', width: 16 },
    { header: '产品编码', key: 'product_code', width: 18 },
    { header: '产品名称', key: 'product_name', width: 22 },
    { header: '产品规格', key: 'specification', width: 22 },
    { header: '单价', key: 'unit_price', width: 14 },
    { header: '备注', key: 'remark', width: 24 }
  ]
  tableData.value.forEach(row => sheet.addRow(row))
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), `${selectedCustomerName.value || '全部客户'}价格表.xlsx`)
}

function formatPrice(price: number) {
  return Number(price || 0).toFixed(2).replace(/\d(?=(\d{3})+\.)/g, '$&,')
}

async function printTable() {
  if (tableData.value.length === 0) {
    ElMessage.warning('暂无数据可打印')
    return
  }
  const { default: printJS } = await import('print-js')
  const printData = tableData.value.map(item => ({ 客户名称: item.customer_name || '', 客户编号: item.customer_code || '', 产品编码: item.product_code || '', 产品名称: item.product_name || '', 产品规格: item.specification || '', 产品单价: `¥ ${formatPrice(item.unit_price)}`, 备注: item.remark || '' }))
  printJS({ printable: printData, type: 'json', header: '<h2 style="text-align:center;">客户价格明细表</h2>', gridHeaderStyle: 'border: 1px solid #000; padding: 8px; text-align: center; font-weight: bold; background-color: #f2f2f2;', gridStyle: 'border: 1px solid #000; padding: 8px; text-align: center;' })
}

function handleSizeChange(val: number) {
  currentPage.value = 1
  pageSize.value = val
}

function handleCurrentChange(val: number) {
  currentPage.value = val
}

onMounted(async () => {
  await fetchCustomers()
  await nextTick()
  fetchList()
})
</script>

<style scoped>
.customer-price-container {
  min-height: calc(100vh - 120px);
  padding: 20px;
  border-radius: 22px;
  background: #f5f7fb;
}

.price-hero {
  display: flex;
  justify-content: space-between;
  gap: 24px;
  align-items: stretch;
  margin-bottom: 18px;
  padding: 24px 28px;
  border: 1px solid #e5e7eb;
  border-radius: 20px;
  background: #ffffff;
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.05);
}

.eyebrow {
  margin-bottom: 8px;
  color: #2563eb;
  font-size: 12px;
  font-weight: 800;
  letter-spacing: 0.14em;
  text-transform: uppercase;
}

.price-hero h2 {
  margin: 0;
  color: #0f172a;
  font-size: 28px;
  font-weight: 800;
  letter-spacing: -0.03em;
}

.price-hero p {
  margin: 10px 0 0;
  color: #64748b;
  font-size: 15px;
  line-height: 1.7;
}

.hero-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(92px, 1fr));
  gap: 12px;
  min-width: 330px;
}

.stat-card {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 16px 18px;
  border: 1px solid rgba(226, 232, 240, 0.85);
  border-radius: 18px;
  background: linear-gradient(180deg, #ffffff 0%, #f8fafc 100%);
}

.stat-card span {
  color: #0f172a;
  font-size: 26px;
  font-weight: 800;
  line-height: 1;
}

.stat-card label {
  margin-top: 8px;
  color: #64748b;
  font-size: 13px;
  font-weight: 700;
}

.stat-card.accent {
  border-color: #dbeafe;
  background: #eff6ff;
}

.stat-card.accent span {
  color: #1d4ed8;
}

.stat-card.accent label {
  color: #475569;
}

.content-grid {
  align-items: stretch;
}

.modern-card {
  overflow: hidden;
  border: 1px solid rgba(226, 232, 240, 0.9);
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 18px 40px rgba(15, 23, 42, 0.06);
}

.customer-card {
  min-height: 680px;
}

.main-card {
  min-height: 680px;
}

.side-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.panel-title,
.page-title {
  color: #0f172a;
  font-size: 18px;
  font-weight: 800;
  letter-spacing: -0.02em;
}

.panel-subtitle,
.selected-customer {
  margin-top: 5px;
  color: #64748b;
  font-size: 13px;
  font-weight: 600;
}

.customer-search {
  margin-bottom: 16px;
}

.page-title-container {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 18px;
  margin-bottom: 18px;
}

.header-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  justify-content: flex-end;
}
.import-guide-panel {
  color: #0f172a;
}
.import-guide-intro,
.import-guide-section,
.import-guide-tip {
  padding: 16px 18px;
  border-radius: 14px;
  border: 1px solid #dbeafe;
}
.import-guide-intro {
  background: #f2f6fa;
  color: #475569;
  line-height: 1.8;
  font-weight: 700;
}
.import-guide-section {
  margin-top: 14px;
  background: #ffffff;
}
.import-guide-title {
  margin-bottom: 10px;
  font-size: 17px;
  font-weight: 800;
}
.import-guide-item {
  display: flex;
  gap: 10px;
  padding: 8px 0;
  color: #475569;
  line-height: 1.7;
  border-bottom: 1px dashed #dbeafe;
}
.import-guide-item:last-child {
  border-bottom: 0;
}
.import-guide-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  margin-top: 2px;
  flex-shrink: 0;
  border-radius: 999px;
  background: #2563eb;
  color: #ffffff;
  font-weight: 800;
}
.import-guide-text {
  color: #475569;
  line-height: 1.8;
}
.import-guide-tip {
  margin-top: 14px;
  background: #fffbeb;
  border-color: #fde68a;
  color: #92400e;
  line-height: 1.8;
  font-weight: 700;
}
:deep(.import-guide-dialog .el-dialog) {
  border-radius: 18px;
  overflow: hidden;
}

.query-form {
  margin-bottom: 18px;
  padding: 18px 20px 0;
  border: 1px solid rgba(226, 232, 240, 0.8);
  border-radius: 18px;
  background: linear-gradient(180deg, #f8fafc 0%, #ffffff 100%);
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
  padding-top: 4px;
}

.primary-action,
.success-action,
.soft-action,
.danger-action {
  border-radius: 12px;
  font-weight: 800;
}

.primary-action {
  border: none;
  background: linear-gradient(135deg, #2563eb 0%, #1d4ed8 100%);
  box-shadow: 0 10px 22px rgba(37, 99, 235, 0.24);
}

.success-action {
  border: none;
  background: linear-gradient(135deg, #10b981 0%, #0d9488 100%);
  box-shadow: 0 10px 22px rgba(16, 185, 129, 0.2);
}

:deep(.el-card__header) {
  padding: 18px 20px 12px;
  border-bottom: none;
}

:deep(.el-card__body) {
  padding: 18px 20px 20px;
}

:deep(.el-input__wrapper),
:deep(.el-select__wrapper),
:deep(.el-input-number .el-input__wrapper) {
  border-radius: 12px;
  box-shadow: 0 0 0 1px rgba(226, 232, 240, 0.95) inset;
}

:deep(.el-input__wrapper:hover),
:deep(.el-select__wrapper:hover) {
  box-shadow: 0 0 0 1px rgba(37, 99, 235, 0.45) inset;
}

:deep(.customer-tree) {
  background: transparent;
}

:deep(.customer-tree .el-tree-node__content) {
  height: 38px;
  margin: 3px 0;
  border-radius: 12px;
  color: #334155;
  transition: all 0.18s ease;
}

:deep(.customer-tree .el-tree-node__content:hover) {
  background: #f3f4f6;
  color: #111827;
}

:deep(.customer-tree .is-current > .el-tree-node__content) {
  background: #f3f4f6;
  color: #111827;
  box-shadow: none;
  font-weight: 800;
}

:deep(.price-table) {
  border-radius: 18px;
  overflow: hidden;
  border: 1px solid rgba(226, 232, 240, 0.8);
}

:deep(.price-table::before) {
  display: none;
}

:deep(.price-table th.el-table__cell) {
  background: #f8fafc;
  color: #475569;
  font-size: 14px;
  font-weight: 800;
  border-bottom: 1px solid #e2e8f0;
}

:deep(.price-table td.el-table__cell) {
  border-bottom: 1px solid #edf2f7;
}

:deep(.price-table .el-table__row) {
  transition: background 0.16s ease;
}

:deep(.price-table .el-table__row:hover > td.el-table__cell) {
  background: #f8fbff;
}

:deep(.el-form-item__label) {
  color: #334155;
  font-size: 15px;
  font-weight: 800;
}

:deep(.el-table .cell),
:deep(.el-tree-node__label) {
  font-size: 15px;
  font-weight: 700;
}

:deep(.el-dialog) {
  border-radius: 22px;
  overflow: hidden;
}

:deep(.el-dialog__header) {
  padding: 22px 24px 8px;
}

:deep(.el-dialog__title) {
  color: #0f172a;
  font-size: 19px;
  font-weight: 800;
}

@media (max-width: 1100px) {
  .price-hero,
  .page-title-container {
    flex-direction: column;
  }

  .hero-stats {
    width: 100%;
    min-width: 0;
  }

  .header-actions {
    justify-content: flex-start;
  }
}

@media (max-width: 640px) {
  .customer-price-container {
    padding: 12px;
  }

  .price-hero {
    padding: 20px;
  }

  .hero-stats {
    grid-template-columns: 1fr;
  }
}
</style>
