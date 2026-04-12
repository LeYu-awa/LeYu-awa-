<template>
  <div class="stock-out-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title">产品出库</div>
        <div class="header-actions">
          <el-button type="success" @click="handleExport">
            <el-icon><Download /></el-icon> 导出 Excel
          </el-button>
        </div>
      </div>

      <!-- 查询区 -->
      <div class="query-section">
        <el-form :model="searchForm" label-width="80px" label-position="right">
          <el-row :gutter="20">
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="规格(mm)">
                <el-select
                  v-model="searchForm.specification"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in specificationOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="材料名称">
                <el-select
                  v-model="searchForm.materialName"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in materialNameOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="产品类型">
                <el-select
                  v-model="searchForm.productType"
                  placeholder="选择或输入"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in productTypeOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="生产单号">
                <el-input v-model="searchForm.workOrderNo" placeholder="输入生产单号" clearable @keyup.enter="handleSearch" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row class="mt-20 flex-end">
            <el-button type="primary" icon="Search" @click="handleSearch" class="mobile-full-width">查询</el-button>
            <el-button icon="Refresh" @click="resetSearch" class="mobile-full-width">重置</el-button>
          </el-row>
        </el-form>
      </div>

      <!-- 表格区域 -->
      <div class="table-section">
        <el-table
          v-loading="loading"
          :data="stockOutList"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="workOrderNo" label="生产单号" width="140" fixed />
          <el-table-column prop="stockInNo" label="入库单号" width="140" />
          <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
          <el-table-column prop="customerMaterialCode" label="客户物料编码" width="140" />
          <el-table-column prop="internalMaterialCode" label="我司物料编码" width="140" />
          <el-table-column prop="productCode" label="产品编码" width="140" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="100" />
          <el-table-column prop="specification" label="规格(mm)" width="120" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inventoryQuantity" label="库存数量" width="100">
            <template #default="{ row }">
              <b :style="{ color: row.inventoryQuantity < 50 ? '#f56c6c' : 'inherit' }">{{ row.inventoryQuantity }}</b>
            </template>
          </el-table-column>

          <!-- 出库操作列 -->
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="openOutboundDialog(scope.row)">
                出库
              </el-button>
              <el-button type="danger" size="small" plain :disabled="!scope.row.id" @click="openReturnDialog(scope.row)">
                退库
              </el-button>
            </template>
          </el-table-column>

          <!-- 信息列 -->
          <el-table-column prop="customer" label="客户" width="120" />
          <el-table-column prop="outboundQuantity" label="领用数量(PCS)" width="120" />
          <el-table-column prop="price" label="价格" width="100" />
          <el-table-column prop="receiver" label="领用人" width="100" />
          <el-table-column prop="outboundOperator" label="出库人" width="100" />
          <el-table-column prop="outboundDate" label="领用日期" width="120" />
          <el-table-column prop="outboundOrderNo" label="出库单号" width="140" />
          <el-table-column prop="returnQuantity" label="退库数量" width="100" />
          <el-table-column prop="returnOperator" label="退库人" width="100" />
          <el-table-column prop="returnDate" label="退库日期" width="120" />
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
      </div>
    </el-card>

    <!-- 出库弹窗 -->
    <el-dialog
      v-model="outboundDialogVisible"
      title="产品出库录入"
      width="450px"
      append-to-body
      class="styled-dialog"
    >
      <el-form :model="outboundForm" label-width="100px" label-position="right">
        <el-form-item label="生产单号">
          <el-input :model-value="currentRow?.workOrderNo" disabled />
        </el-form-item>
        <el-form-item label="当前库存">
          <el-input :model-value="currentRow?.inventoryQuantity" disabled />
        </el-form-item>
        <el-form-item label="对应客户" required>
          <el-input v-model="outboundForm.customer" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="出库数量" required>
          <el-input-number v-model="outboundForm.quantity" :min="1" :max="currentRow?.inventoryQuantity" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="outboundDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleOutboundSubmit">确认出库</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 退库弹窗 -->
    <el-dialog
      v-model="returnDialogVisible"
      title="产品退库录入"
      width="450px"
      append-to-body
      class="styled-dialog"
    >
      <el-form :model="returnForm" label-width="100px" label-position="right">
        <el-form-item label="退库数量" required>
          <el-input-number v-model="returnForm.quantity" :min="1" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="returnDialogVisible = false">取消</el-button>
          <el-button type="danger" @click="handleReturnSubmit">确认退库</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search, Printer, Refresh } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productStockInList, productStockOutCreate, productStockOutList, productStockReturnCreate } from '@/api/stock'

const searchForm = reactive({
  workOrderNo: '',
  specification: '',
  materialName: '',
  productType: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)

interface StockOutItem {
  id?: number
  stock_in_id?: number
  productId?: number
  productCode: string
  workOrderNo: string
  stockInNo: string
  purchaseOrderNo: string
  customerMaterialCode: string
  internalMaterialCode: string
  materialName: string
  productType: string
  specification: string
  unit: string
  inventoryQuantity: number
  
  // 出库信息
  customer: string
  outboundQuantity: string
  price: string
  receiver: string
  outboundOperator: string
  outboundDate: string
  outboundOrderNo: string
  
  // 退库信息
  returnQuantity: string
  returnOperator: string
  returnDate: string
}

const stockOutList = ref<StockOutItem[]>([])

const buildOptions = (values: string[]) => {
  return Array.from(new Set(values.filter(Boolean))).map(value => ({
    label: value,
    value
  }))
}

const specificationOptions = computed(() => buildOptions(stockOutList.value.map(item => item.specification)))
const materialNameOptions = computed(() => buildOptions(stockOutList.value.map(item => item.materialName)))
const productTypeOptions = computed(() => buildOptions(stockOutList.value.map(item => item.productType)))

// 弹窗相关
const outboundDialogVisible = ref(false)
const returnDialogVisible = ref(false)
const currentRow = ref<StockOutItem | null>(null)

const outboundForm = reactive({
  customer: '',
  quantity: 0
})

const returnForm = reactive({
  quantity: 0
})

const mapStockOutRow = (item: any): StockOutItem => ({
  id: item.stock_out_id || item.id,
  stock_in_id: item.stock_in_id || item.stock_in?.stock_in_id,
  productId: item.product_id || item.stock_in?.product_id || item.product?.product_id || 0,
  productCode: item.product_code || item.stock_in?.product_code || item.stock_in?.product?.product_code || '',
  workOrderNo: item.production_no || item.stock_in?.production_no || '',
  stockInNo: item.stock_in_no || item.stock_in?.stock_in_no || '',
  purchaseOrderNo: item.purchase_order_no || item.stock_in?.purchase_order_no || '',
  customerMaterialCode: item.customer_code || item.stock_in?.customer_code || '',
  internalMaterialCode: item.material_code || '',
  materialName: item.material_name || item.stock_in?.material_name || '',
  productType: item.product_type || item.stock_in?.product_type || '',
  specification: item.specification || item.stock_in?.specification || '',
  unit: item.unit || item.stock_in?.unit || 'PCS',
  inventoryQuantity: item.stock_quantity || item.stock_in?.stock_in_quantity || 0,
  customer: item.customer || '',
  outboundQuantity: item.out_quantity ? String(item.out_quantity) : '',
  price: item.price != null ? String(item.price) : String(item.stock_in?.price || ''),
  receiver: item.recipient?.employee_name || (item.recipient_id ? String(item.recipient_id) : ''),
  outboundOperator: item.out_person?.employee_name || (item.out_person_id ? String(item.out_person_id) : ''),
  outboundDate: item.out_date || '',
  outboundOrderNo: item.stock_out_no || item.out_no || '',
  returnQuantity: '',
  returnOperator: '',
  returnDate: ''
})

const mapStockInRow = (item: any): StockOutItem => ({
  id: undefined,
  stock_in_id: item.stock_in_id || item.id,
  productId: item.product_id || item.product?.product_id || 0,
  productCode: item.product_code || item.product?.product_code || '',
  workOrderNo: item.production_no || '',
  stockInNo: item.stock_in_no || '',
  purchaseOrderNo: item.purchase_order_no || '',
  customerMaterialCode: item.customer_code || '',
  internalMaterialCode: '',
  materialName: item.material_name || '',
  productType: item.product_type || '',
  specification: item.specification || '',
  unit: item.unit || 'PCS',
  inventoryQuantity: item.stock_in_quantity || item.stock_quantity || 0,
  customer: '',
  outboundQuantity: '',
  price: item.price != null ? String(item.price) : '',
  receiver: '',
  outboundOperator: '',
  outboundDate: '',
  outboundOrderNo: '',
  returnQuantity: '',
  returnOperator: '',
  returnDate: ''
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productStockOutList()
    const stockOutRows = res.code === 200
      ? (res.data || []).map(mapStockOutRow).filter((item: StockOutItem) => {
          if (searchForm.workOrderNo && !String(item.workOrderNo || '').includes(searchForm.workOrderNo)) return false
          if (searchForm.specification && String(item.specification || '') !== searchForm.specification) return false
          if (searchForm.materialName && String(item.materialName || '') !== searchForm.materialName) return false
          if (searchForm.productType && String(item.productType || '') !== searchForm.productType) return false
          return true
        })
      : []

    if (stockOutRows.length > 0) {
      stockOutList.value = stockOutRows
      total.value = stockOutRows.length
      return
    }

    const stockRes = await productStockInList({
      production_no: searchForm.workOrderNo,
      specification: searchForm.specification,
      material_name: searchForm.materialName,
      product_type: searchForm.productType
    })
    if (stockRes.code === 200) {
      stockOutList.value = (stockRes.data || []).map(mapStockInRow)
      total.value = stockOutList.value.length
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})

const handleSearch = () => {
  fetchList()
}

const resetSearch = () => {
  Object.assign(searchForm, {
    workOrderNo: '',
    specification: '',
    materialName: '',
    productType: ''
  })
  handleSearch()
}

// 打开出库弹窗
const openOutboundDialog = (row: StockOutItem) => {
  currentRow.value = row
  outboundForm.customer = row.customer || ''
  outboundForm.quantity = 0
  outboundDialogVisible.value = true
}

// 提交出库
const handleOutboundSubmit = async () => {
  if (!currentRow.value) return
  if (!outboundForm.customer || !outboundForm.quantity) {
    ElMessage.warning('请填写完整出库信息')
    return
  }
  if (!currentRow.value.stock_in_id) {
    ElMessage.warning('当前库存记录缺少入库来源，暂时无法出库')
    return
  }
  
  try {
    const payload = {
      stock_in_id: currentRow.value.stock_in_id || 0,
      production_no: currentRow.value.workOrderNo,
      stock_in_no: currentRow.value.stockInNo,
      customer_code: currentRow.value.customerMaterialCode,
      product_id: currentRow.value.productId || 0,
      product_code: currentRow.value.productCode,
      material_name: currentRow.value.materialName,
      product_type: currentRow.value.productType,
      specification: currentRow.value.specification,
      unit: currentRow.value.unit,
      stock_quantity: Number(currentRow.value.inventoryQuantity || 0),
      price: Number(currentRow.value.price || 0),
      out_quantity: Number(outboundForm.quantity),
      customer: outboundForm.customer
    }
    const res = await productStockOutCreate(payload)
    if (res.code === 200) {
      ElMessage.success('出库成功')
      outboundDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '出库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '出库报错')
  }
}

// 打开退库弹窗
const openReturnDialog = (row: StockOutItem) => {
  currentRow.value = row
  returnForm.quantity = 0
  returnDialogVisible.value = true
}

// 提交退库
const handleReturnSubmit = async () => {
  if (!currentRow.value) return
  if (!returnForm.quantity) {
    ElMessage.warning('请填写退库数量')
    return
  }
  
  try {
    const payload = {
      stock_out_id: currentRow.value.id,
      return_quantity: Number(returnForm.quantity)
    }
    const res = await productStockReturnCreate(payload)
    if (res.code === 200) {
      ElMessage.success('退库成功')
      returnDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '退库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '退库报错')
  }
}

const handleExport = () => {
  ElMessage.success('正在导出 Excel...')
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  handleSearch()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  handleSearch()
}
</script>

<style scoped>
.stock-out-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: calc(100vh - 64px);
}

.styled-card {
  box-shadow: 0 2px 12px 0 rgba(0, 21, 41, 0.08);
  border-radius: 8px;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 25px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.page-title {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 15px;
  align-items: center;
}

.query-section {
  margin-bottom: 25px;
  padding: 20px;
  background-color: #fff;
  border-radius: 4px;
  border: 1px solid #ebeef5;
}

.table-section {
  margin-top: 20px;
}

/* 统一 label 样式 */
:deep(.el-form-item__label) {
  font-weight: bold !important;
  color: #606266;
}

.mt-20 {
  margin-top: 20px;
}

.flex-end {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  align-items: flex-end;
}

@media screen and (max-width: 768px) {
  .mobile-full-width {
    width: 100% !important;
    margin-left: 0 !important;
    margin-top: 10px;
  }
  .flex-end {
    flex-direction: column;
    align-items: stretch;
  }
}

.pagination-container {
  margin-top: 25px;
  display: flex;
  justify-content: flex-end;
}

.styled-dialog :deep(.el-dialog__header) {
  margin-right: 0;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.styled-dialog :deep(.el-dialog__body) {
  padding: 30px 20px;
}

.styled-dialog :deep(.el-dialog__footer) {
  border-top: 1px solid #f0f0f0;
  padding-top: 15px;
}

/* 移除表格滚动条 */
:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}
:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
