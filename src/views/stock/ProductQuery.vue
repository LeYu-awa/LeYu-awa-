<template>
  <div class="product-query-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title">产品查询</div>
        <div class="header-actions">
          <el-button type="success" @click="handleExport">
            <el-icon><Download /></el-icon> 导出 EXCEL
          </el-button>
          <el-button type="primary" @click="handlePrint">
            <el-icon><Printer /></el-icon> 打印
          </el-button>
        </div>
      </div>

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
                <el-select v-model="queryForm.queryType" placeholder="查询类型" style="width: 100%" @change="handleQueryTypeChange">
                  <el-option label="按产品（库存总览）" value="product" />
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

      <!-- 汇总信息 -->
      <div v-if="summaryData && queryForm.queryType !== 'product'" class="summary-bar">
        <div class="summary-item">
          <span class="summary-label">{{ queryForm.queryType === 'inbound' ? '入库' : '出库' }}总数量：</span>
          <span class="summary-value">{{ summaryData.totalQuantity }}</span>
        </div>
        <div class="summary-item">
          <span class="summary-label">记录总数：</span>
          <span class="summary-value">{{ summaryData.totalRecords }}</span>
        </div>
      </div>

      <!-- 产品总览表格 -->
      <div v-if="queryForm.queryType === 'product'" class="table-section" id="printArea">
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
          <el-table-column prop="receiveDate" label="入库日期" width="120" />
          <el-table-column label="操作" width="110" fixed="right">
            <template #default="scope">
              <el-button type="primary" link size="small" @click="goStockOut(scope.row)">领用/退库</el-button>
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

      <!-- 入库明细表格 -->
      <div v-if="queryForm.queryType === 'inbound'" class="table-section" id="printArea">
        <el-table
          v-loading="loading"
          :data="pagedTableData"
          border
          stripe
          style="width: 100%"
          show-summary
          :summary-method="getInboundSummaries"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionNo" label="生产单号" width="140" fixed />
          <el-table-column prop="stockInNo" label="入库单号" width="160" />
          <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
          <el-table-column prop="productCode" label="物料编码" width="160" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="120">
            <template #default="{ row }">{{ getProductTypeName(row.productType) }}</template>
          </el-table-column>
          <el-table-column prop="specification" label="规格(mm)" width="150" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="stockInQuantity" label="入库数量" width="100" />
          <el-table-column prop="customerCode" label="客户编码" width="120" />
          <el-table-column prop="warehouseLocation" label="仓位" width="80" />
          <el-table-column prop="operatorName" label="操作员" width="100" />
          <el-table-column label="入库日期" width="120">
            <template #default="{ row }">
              {{ row.stockInDate ? dayjs(row.stockInDate).format('YYYY-MM-DD') : '' }}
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

      <!-- 出库明细表格 -->
      <div v-if="queryForm.queryType === 'outbound'" class="table-section" id="printArea">
        <el-table
          v-loading="loading"
          :data="pagedTableData"
          border
          stripe
          style="width: 100%"
          show-summary
          :summary-method="getOutboundSummaries"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionNo" label="生产单号" width="140" fixed />
          <el-table-column prop="stockOutNo" label="出库单号" width="160" />
          <el-table-column prop="stockInNo" label="入库单号" width="160" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="120">
            <template #default="{ row }">{{ getProductTypeName(row.productType) }}</template>
          </el-table-column>
          <el-table-column prop="specification" label="规格(mm)" width="150" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="outQuantity" label="出库数量" width="100" />
          <el-table-column prop="customerCode" label="客户编码" width="120" />
          <el-table-column label="出库日期" width="120">
            <template #default="{ row }">
              {{ row.outDate ? dayjs(row.outDate).format('YYYY-MM-DD') : '' }}
            </template>
          </el-table-column>
          <el-table-column prop="remark" label="备注" width="150" />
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
import { Download, Printer } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'
import printJS from 'print-js'
import { productAvailableStock, productStockInList, productStockOutList } from '@/api/stock'
import { getCustomerList } from '@/api/customer'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

const router = useRouter()

const queryForm = reactive({
  startDate: '',
  endDate: '',
  queryType: 'product',
  customer: ''
})

const filterForm = reactive({
  productType: '',
  spec: '',
  materialName: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const customerOptions = ref<{ label: string; value: string }[]>([])
const productTypeDict = useDict('product_type')

const tableData = ref<any[]>([])
const summaryData = ref<{ totalQuantity: number; totalRecords: number } | null>(null)

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return tableData.value.slice(start, start + pageSize.value)
})

const buildOptions = (values: string[], labeler?: (value: string) => string) => {
  return Array.from(new Set(values.map(value => String(value || '').trim()).filter(Boolean))).map(value => ({
    label: labeler ? labeler(value) : value,
    value
  }))
}

const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const productTypeOptions = computed(() => buildOptions(tableData.value.map(item => item.productType || item.product_type), getProductTypeName))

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

const buildParams = (): Record<string, string> => {
  const params: Record<string, string> = {}
  if (queryForm.startDate) params.start_date = queryForm.startDate
  if (queryForm.endDate) params.end_date = queryForm.endDate
  if (queryForm.customer) params.customer_code = queryForm.customer
  if (filterForm.productType) params.product_type = filterForm.productType
  if (filterForm.spec) params.specification = filterForm.spec
  if (filterForm.materialName) params.material_name = filterForm.materialName
  return params
}

const fetchProductList = async () => {
  loading.value = true
  try {
    const params = buildParams()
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
        receiveDate: item.stock_in_date ? dayjs(item.stock_in_date).format('YYYY-MM-DD') : ''
      }))
      total.value = tableData.value.length
      summaryData.value = null
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

const fetchInboundList = async () => {
  loading.value = true
  try {
    const params = buildParams()
    const res = await productStockInList(params)
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = tableData.value.length
      const totalQty = tableData.value.reduce((sum: number, item: any) => sum + (item.stock_in_quantity || item.StockInQuantity || 0), 0)
      summaryData.value = {
        totalQuantity: totalQty,
        totalRecords: total.value
      }
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

const fetchOutboundList = async () => {
  loading.value = true
  try {
    const params = buildParams()
    const res = await productStockOutList(params)
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = tableData.value.length
      const totalQty = tableData.value.reduce((sum: number, item: any) => sum + (item.out_quantity || item.OutQuantity || 0), 0)
      summaryData.value = {
        totalQuantity: totalQty,
        totalRecords: total.value
      }
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

const fetchList = () => {
  currentPage.value = 1
  if (queryForm.queryType === 'inbound') {
    fetchInboundList()
  } else if (queryForm.queryType === 'outbound') {
    fetchOutboundList()
  } else {
    fetchProductList()
  }
}

onMounted(() => {
  fetchCustomers()
  fetchList()
})

const handleQueryTypeChange = () => {
  currentPage.value = 1
  fetchList()
}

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
    customer: ''
  })
  Object.assign(filterForm, {
    productType: '',
    spec: '',
    materialName: ''
  })
  handleSearch()
}

const getInboundSummaries = (param: any) => {
  const { columns } = param
  const sums: string[] = []
  columns.forEach((column: any, index: number) => {
    if (index === 0) {
      sums[index] = '汇总'
      return
    }
    if (column.property === 'stockInQuantity') {
      const total = tableData.value.reduce((sum: number, item: any) => {
        const val = Number(item.stock_in_quantity || item.StockInQuantity || 0)
        return sum + (Number.isNaN(val) ? 0 : val)
      }, 0)
      sums[index] = String(total)
    } else {
      sums[index] = ''
    }
  })
  return sums
}

const getOutboundSummaries = (param: any) => {
  const { columns } = param
  const sums: string[] = []
  columns.forEach((column: any, index: number) => {
    if (index === 0) {
      sums[index] = '汇总'
      return
    }
    if (column.property === 'outQuantity') {
      const total = tableData.value.reduce((sum: number, item: any) => {
        const val = Number(item.out_quantity || item.OutQuantity || 0)
        return sum + (Number.isNaN(val) ? 0 : val)
      }, 0)
      sums[index] = String(total)
    } else {
      sums[index] = ''
    }
  })
  return sums
}

const handleExport = async () => {
  if (!tableData.value.length) {
    ElMessage.warning('当前没有可导出的数据')
    return
  }

  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('产品查询导出')
  const qType = queryForm.queryType

  if (qType === 'product') {
    sheet.columns = [
      { header: '生产单号', key: 'productionOrderNo', width: 16 },
      { header: '入库单号', key: 'inboundOrderNo', width: 18 },
      { header: '物料编码', key: 'materialCode', width: 18 },
      { header: '材料名称', key: 'materialName', width: 16 },
      { header: '产品类型', key: 'productType', width: 14 },
      { header: '规格(mm)', key: 'spec', width: 16 },
      { header: '单位', key: 'unit', width: 10 },
      { header: '入库数量', key: 'inboundQty', width: 12 },
      { header: '出库数量', key: 'outboundQty', width: 14 },
      { header: '结存数量', key: 'balanceQty', width: 12 },
      { header: '客户', key: 'customer', width: 14 },
      { header: '入库日期', key: 'receiveDate', width: 14 }
    ]
    tableData.value.forEach(row => {
      sheet.addRow({
        ...row,
        productType: getProductTypeName(row.productType)
      })
    })
  } else if (qType === 'inbound') {
    sheet.columns = [
      { header: '生产单号', key: 'productionNo', width: 16 },
      { header: '入库单号', key: 'stockInNo', width: 18 },
      { header: '采购单号', key: 'purchaseOrderNo', width: 16 },
      { header: '物料编码', key: 'productCode', width: 18 },
      { header: '材料名称', key: 'materialName', width: 16 },
      { header: '产品类型', key: 'productType', width: 14 },
      { header: '规格(mm)', key: 'specification', width: 16 },
      { header: '单位', key: 'unit', width: 10 },
      { header: '入库数量', key: 'stockInQuantity', width: 12 },
      { header: '客户编码', key: 'customerCode', width: 14 },
      { header: '仓位', key: 'warehouseLocation', width: 10 },
      { header: '操作员', key: 'operatorName', width: 12 },
      { header: '入库日期', key: 'stockInDate', width: 14 }
    ]
    tableData.value.forEach(row => {
      sheet.addRow({
        ...row,
        productType: getProductTypeName(row.productType || row.ProductType),
        stockInQuantity: row.stock_in_quantity ?? row.StockInQuantity ?? 0,
        stockInDate: row.stock_in_date ? dayjs(row.stock_in_date).format('YYYY-MM-DD') : (row.StockInDate ? dayjs(row.StockInDate).format('YYYY-MM-DD') : '')
      })
    })
  } else if (qType === 'outbound') {
    sheet.columns = [
      { header: '生产单号', key: 'productionNo', width: 16 },
      { header: '出库单号', key: 'stockOutNo', width: 18 },
      { header: '入库单号', key: 'stockInNo', width: 18 },
      { header: '材料名称', key: 'materialName', width: 16 },
      { header: '产品类型', key: 'productType', width: 14 },
      { header: '规格(mm)', key: 'specification', width: 16 },
      { header: '单位', key: 'unit', width: 10 },
      { header: '出库数量', key: 'outQuantity', width: 12 },
      { header: '客户编码', key: 'customerCode', width: 14 },
      { header: '出库日期', key: 'outDate', width: 14 },
      { header: '备注', key: 'remark', width: 18 }
    ]
    tableData.value.forEach(row => {
      sheet.addRow({
        ...row,
        productType: getProductTypeName(row.product_type || row.ProductType),
        outQuantity: row.out_quantity ?? row.OutQuantity ?? 0,
        outDate: row.out_date ? dayjs(row.out_date).format('YYYY-MM-DD') : (row.OutDate ? dayjs(row.OutDate).format('YYYY-MM-DD') : '')
      })
    })
  }

  sheet.getRow(1).font = { bold: true }
  sheet.eachRow(row => {
    row.eachCell(cell => {
      cell.alignment = { vertical: 'middle', horizontal: 'center', wrapText: true }
    })
  })

  const typeLabel = qType === 'inbound' ? '入库明细' : qType === 'outbound' ? '出库明细' : '产品库存'
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), `${typeLabel}_${dayjs().format('YYYYMMDDHHmmss')}.xlsx`)
}

const printColumns = computed(() => {
  const qType = queryForm.queryType
  if (qType === 'product') {
    return [
      { field: 'productionOrderNo', displayName: '生产单号' },
      { field: 'inboundOrderNo', displayName: '入库单号' },
      { field: 'materialCode', displayName: '物料编码' },
      { field: 'materialName', displayName: '材料名称' },
      { field: 'productType', displayName: '产品类型' },
      { field: 'spec', displayName: '规格(mm)' },
      { field: 'unit', displayName: '单位' },
      { field: 'inboundQty', displayName: '入库数量' },
      { field: 'outboundQty', displayName: '出库数量' },
      { field: 'balanceQty', displayName: '结存数量' },
      { field: 'customer', displayName: '客户' },
      { field: 'receiveDate', displayName: '入库日期' }
    ]
  } else if (qType === 'inbound') {
    return [
      { field: 'productionNo', displayName: '生产单号' },
      { field: 'stockInNo', displayName: '入库单号' },
      { field: 'purchaseOrderNo', displayName: '采购单号' },
      { field: 'productCode', displayName: '物料编码' },
      { field: 'materialName', displayName: '材料名称' },
      { field: 'productType', displayName: '产品类型' },
      { field: 'specification', displayName: '规格(mm)' },
      { field: 'unit', displayName: '单位' },
      { field: 'stockInQuantity', displayName: '入库数量' },
      { field: 'customerCode', displayName: '客户编码' },
      { field: 'warehouseLocation', displayName: '仓位' },
      { field: 'operatorName', displayName: '操作员' },
      { field: 'stockInDate', displayName: '入库日期' }
    ]
  } else {
    return [
      { field: 'productionNo', displayName: '生产单号' },
      { field: 'stockOutNo', displayName: '出库单号' },
      { field: 'stockInNo', displayName: '入库单号' },
      { field: 'materialName', displayName: '材料名称' },
      { field: 'productType', displayName: '产品类型' },
      { field: 'specification', displayName: '规格(mm)' },
      { field: 'unit', displayName: '单位' },
      { field: 'outQuantity', displayName: '出库数量' },
      { field: 'customerCode', displayName: '客户编码' },
      { field: 'outDate', displayName: '出库日期' },
      { field: 'remark', displayName: '备注' }
    ]
  }
})

const handlePrint = () => {
  if (!tableData.value.length) {
    ElMessage.warning('当前没有可打印的数据')
    return
  }

  const printData = tableData.value.map(row => {
    const newRow: any = {}
    printColumns.value.forEach(col => {
      let val = row[col.field]
      if (col.field === 'productType' || col.field === 'product_type') {
        val = getProductTypeName(row.productType || row.product_type || row.ProductType)
      }
      if (col.field === 'receiveDate') {
        val = val || ''
      }
      if (col.field === 'stockInDate' || col.field === 'StockInDate') {
        val = row.stock_in_date ? dayjs(row.stock_in_date).format('YYYY-MM-DD') : (row.StockInDate ? dayjs(row.StockInDate).format('YYYY-MM-DD') : '')
      }
      if (col.field === 'outDate' || col.field === 'OutDate') {
        val = row.out_date ? dayjs(row.out_date).format('YYYY-MM-DD') : (row.OutDate ? dayjs(row.OutDate).format('YYYY-MM-DD') : '')
      }
      newRow[col.field] = val !== undefined && val !== null ? val : ''
    })
    return newRow
  })

  const typeLabel = queryForm.queryType === 'inbound' ? '入库明细' : queryForm.queryType === 'outbound' ? '出库明细' : '产品库存总览'

  printJS({
    printable: printData,
    properties: printColumns.value,
    type: 'json',
    header: `<h2 style="text-align:center;">${typeLabel}</h2>`,
    style: `
      table { width: 100%; border-collapse: collapse; margin-top: 10px; font-size: 12px; }
      th, td { border: 1px solid #ddd; padding: 8px; text-align: center; }
      th { background-color: #f5f7fa; color: #333; font-weight: bold; }
    `,
    gridHeaderStyle: 'font-weight: bold; border: 1px solid #ddd; text-align: center;',
    gridStyle: 'border: 1px solid #ddd; text-align: center;'
  })
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  handleSearch()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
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

.summary-bar {
  display: flex;
  gap: 40px;
  padding: 12px 20px;
  background: #ecf5ff;
  border-radius: 8px;
  margin-top: 16px;
  border: 1px solid #b3d8ff;
}

.summary-item {
  display: flex;
  align-items: center;
  gap: 8px;
}

.summary-label {
  font-size: 14px;
  color: #606266;
  font-weight: 600;
}

.summary-value {
  font-size: 18px;
  color: #409eff;
  font-weight: bold;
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

:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}
:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
}
</style>
