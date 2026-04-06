<template>
  <div class="stock-out-container">
    <el-card>
      <div class="page-title">产品（成品）出库</div>

      <!-- 查询区 -->
      <div class="search-area">
        <el-form :inline="true" :model="searchForm" class="demo-form-inline">
          <el-form-item label="规格(mm)">
            <el-select
              v-model="searchForm.specification"
              placeholder="请选择或输入规格"
              clearable
              filterable
              allow-create
              default-first-option
              style="width: 180px"
            >
              <el-option
                v-for="item in specificationOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="材料名称">
            <el-select
              v-model="searchForm.materialName"
              placeholder="请选择或输入材料名称"
              clearable
              filterable
              allow-create
              default-first-option
              style="width: 180px"
            >
              <el-option
                v-for="item in materialNameOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="产品类型">
            <el-select
              v-model="searchForm.productType"
              placeholder="请选择或输入产品类型"
              clearable
              filterable
              allow-create
              default-first-option
              style="width: 180px"
            >
              <el-option
                v-for="item in productTypeOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="生产单号">
            <el-input v-model="searchForm.workOrderNo" placeholder="请输入生产单号" clearable @keyup.enter="handleSearch" style="width: 180px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon class="mr-1"><Search /></el-icon>
              查询
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 操作按钮区 -->
      <div class="action-buttons">
        <el-button @click="handlePrint">
          <el-icon class="mr-1"><Printer /></el-icon>
          打印送货单
        </el-button>
        <el-button disabled>
          模板：1-2-3
        </el-button>
      </div>

      <!-- 表格区域 -->
      <div class="table-container">
        <el-table
          :data="stockOutList"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="workOrderNo" label="生产单号" width="140" fixed />
          <el-table-column prop="stockInNo" label="入库单号" width="140" />
          <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
          <el-table-column prop="customerMaterialCode" label="客户物料编码" width="140" />
          <el-table-column prop="internalMaterialCode" label="我司物料编码" width="140" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="100" />
          <el-table-column prop="specification" label="规格(mm)" width="120" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inventoryQuantity" label="库存数量" width="100" />

          <!-- 出库操作列 -->
          <el-table-column label="出库" width="80">
            <template #default="scope">
              <el-button type="primary" link @click="openOutboundDialog(scope.row)">
                出库
              </el-button>
            </template>
          </el-table-column>

          <!-- 出库信息列 -->
          <el-table-column prop="customer" label="客户" width="120" />
          <el-table-column prop="outboundQuantity" label="领用数量(PCS)" width="120" />
          <el-table-column prop="price" label="价格" width="100" />
          <el-table-column prop="receiver" label="领用人" width="100" />
          <el-table-column prop="outboundOperator" label="出库人" width="100" />
          <el-table-column prop="outboundDate" label="领用日期" width="120" />
          <el-table-column prop="outboundOrderNo" label="出库单号" width="140" />

          <!-- 退库操作列 -->
          <el-table-column label="退库" width="80">
            <template #default="scope">
              <el-button type="danger" link @click="openReturnDialog(scope.row)">
                退库
              </el-button>
            </template>
          </el-table-column>

          <!-- 退库信息列 -->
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
      title="产品出库"
      width="400px"
      append-to-body
    >
      <el-form :model="outboundForm" label-width="80px">
        <el-form-item label="客户">
          <el-input v-model="outboundForm.customer" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="数量">
          <el-input v-model="outboundForm.quantity" type="number" placeholder="请输入出库数量" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="outboundDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleOutboundSubmit">确定</el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 退库弹窗 -->
    <el-dialog
      v-model="returnDialogVisible"
      title="产品退库"
      width="400px"
      append-to-body
    >
      <el-form :model="returnForm" label-width="80px">
        <el-form-item label="退库数量">
          <el-input v-model="returnForm.quantity" type="number" placeholder="请输入退库数量" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="returnDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleReturnSubmit">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productStockOutCreate, productStockOutList, productStockReturnCreate } from '@/api/stock'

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
  quantity: ''
})

const returnForm = reactive({
  quantity: ''
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productStockOutList()
    if (res.code === 200) {
      stockOutList.value = (res.data || []).map((item: any) => ({
        id: item.id,
        workOrderNo: item.production_no || '',
        stockInNo: item.stock_in_no || '',
        purchaseOrderNo: item.purchase_order_no || '',
        customerMaterialCode: item.customer_code || '',
        internalMaterialCode: item.material_code || '',
        materialName: item.material_name,
        productType: item.product_type || '',
        specification: item.specification || '',
        unit: item.unit || 'PCS',
        inventoryQuantity: item.stock_quantity || 0,
        customer: item.customer || '',
        outboundQuantity: item.out_quantity ? String(item.out_quantity) : '',
        price: item.price ? String(item.price) : '',
        receiver: item.recipient?.employee_name || (item.recipient_id ? String(item.recipient_id) : ''),
        outboundOperator: item.out_person?.employee_name || (item.out_person_id ? String(item.out_person_id) : ''),
        outboundDate: item.out_date || '',
        outboundOrderNo: item.out_no || '', // 后端可能生成的单号
        returnQuantity: '',
        returnOperator: '',
        returnDate: ''
      }))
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

const handleSearch = async () => {
  // 可以根据 searchForm 过滤
  fetchList()
}

// 打开出库弹窗
const openOutboundDialog = (row: StockOutItem) => {
  currentRow.value = row
  outboundForm.customer = row.customer || ''
  outboundForm.quantity = ''
  outboundDialogVisible.value = true
}

// 提交出库
const handleOutboundSubmit = async () => {
  if (!currentRow.value) return
  if (!outboundForm.customer || !outboundForm.quantity) {
    ElMessage.warning('请填写完整出库信息')
    return
  }
  
  try {
    const payload = {
      stock_in_id: currentRow.value.stock_in_id || 1, // 模拟
      production_no: currentRow.value.workOrderNo,
      stock_in_no: currentRow.value.stockInNo,
      material_name: currentRow.value.materialName,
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
  returnForm.quantity = ''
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

const handlePrint = () => {
  window.print()
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}
</script>

<style scoped>
.stock-out-container {
  padding: 20px;
}
.search-area {
  margin-bottom: 20px;
}
.action-buttons {
  margin-bottom: 15px;
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.table-container {
  margin-top: 10px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
