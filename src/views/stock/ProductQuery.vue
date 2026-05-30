<template>
  <div class="product-query-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title">产品查询</div>
        <div class="header-actions">
          <el-button type="success" @click="handleExport">
            <el-icon><Download /></el-icon> 导出 EXCEL
          </el-button>
        </div>
      </div>

      <!-- 顶部查询条件区 -->
      <div class="query-section">
        <el-form :model="queryForm" label-width="80px" label-position="right">
          <el-row :gutter="20">
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="起始日期">
                <el-date-picker
                  v-model="queryForm.startDate"
                  type="date"
                  placeholder="开始日期"
                  style="width: 100%"
                  value-format="YYYY-MM-DD"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="截止日期">
                <el-date-picker
                  v-model="queryForm.endDate"
                  type="date"
                  placeholder="结束日期"
                  style="width: 100%"
                  value-format="YYYY-MM-DD"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="查询类型">
                <el-select v-model="queryForm.queryType" placeholder="查询类型" style="width: 100%" clearable>
                  <el-option label="按产品" value="product" />
                  <el-option label="按入库单" value="inbound" />
                  <el-option label="按出库单" value="outbound" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="对应客户">
                <el-select v-model="queryForm.customer" placeholder="可按客户筛选" style="width: 100%" clearable filterable>
                  <el-option
                    v-for="item in customerOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20" class="mt-20">
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="产品类型">
                <QuickCreateSelect 
                  v-model="filterForm.productType" 
                  placeholder="可按产品类型筛选" 
                  :options="productTypeOptions"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="规格(mm)">
                <el-input v-model="filterForm.spec" placeholder="请输入规格" clearable />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="材料名称">
                <el-input v-model="filterForm.materialName" placeholder="请输入名称" clearable />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6" class="flex-end mobile-mt-20">
              <el-button type="primary" icon="Search" @click="handleSearch" class="mobile-full-width">查询</el-button>
              <el-button icon="Refresh" @click="resetQuery" class="mobile-full-width">重置</el-button>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <!-- 表格展示区 -->
      <div class="table-section">
        <el-table
          v-loading="loading"
          :data="tableData"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionOrderNo" label="生产单号" width="140" fixed />
          <el-table-column prop="inboundOrderNo" label="入库单号" width="160" />
          <el-table-column prop="materialCode" label="物料编码" width="160" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="120">
            <template #default="{ row }">{{ getProductTypeName(row.productType) }}</template>
          </el-table-column>
          <el-table-column prop="spec" label="规格(mm)" width="150" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inboundQty" label="入库数量" width="100" />
          <el-table-column prop="outboundQty" label="出库数量(PCS)" width="120" />
          <el-table-column prop="balanceQty" label="结存数量" width="100">
            <template #default="{ row }">
              <span :class="{ 'low-stock': row.balanceQty < 100 }">{{ row.balanceQty }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="customer" label="客户" width="120" />
          <el-table-column prop="price" label="价格" width="100" v-if="filterForm.allowEditPrice">
            <template #default="scope">
              <el-input v-model="scope.row.price" size="small" />
            </template>
          </el-table-column>
          <el-table-column prop="receiveDate" label="领用日期" width="120" />
          <el-table-column label="操作" width="110" fixed="right">
            <template #default="scope">
              <el-button type="primary" link size="small" @click="goStockOut(scope.row)">领用/退库</el-button>
            </template>
          </el-table-column>
          <el-table-column prop="returnStatus" label="状态" width="100">
            <template #default="scope">
              <el-tag v-if="scope.row.returnStatus" type="danger">已退库</el-tag>
              <el-tag v-else type="success">正常</el-tag>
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
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { productAvailableStock } from '@/api/stock'
import { getCustomerList } from '@/api/customer'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

const router = useRouter()

// 查询表单
const queryForm = reactive({
  startDate: '',
  endDate: '',
  queryType: 'product',
  customer: '',
  printTemplate1: '1',
  printTemplate2: '1'
})

// 快捷筛选表单
const filterForm = reactive({
  productType: '',
  spec: '',
  materialName: '',
  customerCode: '',
  allowEditPrice: false
})

// 分页
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const customerOptions = ref<{ label: string; value: string }[]>([])
const productTypeDict = useDict('product_type')

// 表格数据
const tableData = ref<any[]>([])

const buildOptions = (values: string[], labeler?: (value: string) => string) => {
  return Array.from(new Set(values.map(value => String(value || '').trim()).filter(Boolean))).map(value => ({
    label: labeler ? labeler(value) : value,
    value
  }))
}

const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const productTypeOptions = computed(() => buildOptions(tableData.value.map(item => item.productType), getProductTypeName))

const fetchCustomers = async () => {
  try {
    const res = await getCustomerList()
    if (res.code === 200) {
      customerOptions.value = (res.data || []).map((item: any) => ({
        label: String(item.customer_name || item.name || '').trim(),
        value: String(item.customer_code || item.customer_name || item.name || '').trim()
      })).filter((item: { label: string; value: string }) => item.value)
    }
  } catch (error) {
    console.error('获取客户列表失败', error)
  }
}

const fetchList = async () => {
  loading.value = true
  try {
    const params: Record<string, string> = {}
    if (queryForm.startDate) params.start_date = queryForm.startDate
    if (queryForm.endDate) params.end_date = queryForm.endDate
    if (queryForm.customer) params.customer_code = queryForm.customer
    if (filterForm.productType) params.product_type = filterForm.productType
    if (filterForm.spec) params.specification = filterForm.spec
    if (filterForm.materialName) params.material_name = filterForm.materialName

    const res = await productAvailableStock(params)
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        productionOrderNo: item.production_no || '',
        inboundOrderNo: item.stock_in_no || '',
        materialCode: item.material_code || '',
        materialName: item.material_name || '',
        productType: item.product_type || '',
        spec: item.specification || '',
        unit: item.unit || 'PCS',
        inboundQty: item.stock_in_quantity || 0,
        outboundQty: item.out_quantity || 0,
        balanceQty: item.stock_quantity || 0,
        customer: item.customer_code || '',
        price: '0.00',
        receiveDate: item.stock_in_date ? dayjs(item.stock_in_date).format('YYYY-MM-DD') : '',
        returnStatus: false
      }))
      total.value = tableData.value.length
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchCustomers()
  fetchList()
})

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const goStockOut = (row: any) => {
  router.push({
    name: 'ProductStockOut',
    query: {
      workOrderNo: row.productionOrderNo,
      materialName: row.materialName,
      specification: row.spec,
      productType: row.productType
    }
  })
}

const resetQuery = () => {
  Object.assign(queryForm, {
    startDate: '',
    endDate: '',
    queryType: 'product',
    customer: '',
    printTemplate1: '1',
    printTemplate2: '1'
  })
  Object.assign(filterForm, {
    productType: '',
    spec: '',
    materialName: '',
    customerCode: '',
    allowEditPrice: false
  })
  handleSearch()
}

const handleExport = () => {
  ElMessage.success('正在导出Excel...')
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
.product-query-container {
  padding: 20px;
  background-color: var(--page-bg);
  min-height: calc(100vh - 64px);
}

.header-actions {
  display: flex;
  gap: 10px;
}

.query-section {
  margin-bottom: 24px;
  padding: 20px 24px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.table-section {
  margin-top: 20px;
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
  .mobile-mt-20 {
    margin-top: 10px;
  }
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

.low-stock {
  color: #f56c6c;
  font-weight: bold;
}

.pagination-container {
  margin-top: 25px;
  display: flex;
  justify-content: flex-end;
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
