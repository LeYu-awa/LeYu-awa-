<template>
  <div class="sales-order-query-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">销售订单查询</div>
        <div class="header-actions">
          <el-button type="success" plain size="small" @click="handleExportSales">
            <el-icon><Download /></el-icon> 导出Excel
          </el-button>
          <el-button type="success" plain size="small" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="small" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <!-- 查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="salesQueryForm" class="demo-form-inline">
          <el-form-item label="日期 起">
            <el-date-picker
              v-model="salesQueryForm.startDate"
              type="date"
              placeholder="开始日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="止">
            <el-date-picker
              v-model="salesQueryForm.endDate"
              type="date"
              placeholder="结束日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="采购单号">
            <el-input v-model="salesQueryForm.purchaseOrderNo" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="产品规格">
            <el-input v-model="salesQueryForm.productSpec" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="待交数量 ≥">
            <el-input v-model="salesQueryForm.pendingQty" type="number" placeholder="为空查全部" clearable style="width: 110px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSalesSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 结果表格区 -->
      <el-table
        :data="salesData"
        border
        stripe
        style="width: 100%"
        height="100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :min-width="col.minWidth"
            :sortable="col.sortable"
          >
            <template v-if="col.prop === 'pendingQty'" #default="scope">
              <span :class="{ 'text-danger': scope.row.pendingQty > 0 }">{{ scope.row.pendingQty }}</span>
            </template>
          </el-table-column>
        </template>
      </el-table>
      
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="salesPage.currentPage"
          v-model:page-size="salesPage.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="salesPage.total"
          @size-change="handleSalesSizeChange"
          @current-change="handleSalesCurrentChange"
        />
      </div>
    </el-card>

    <!-- 列设置弹窗 -->
    <el-dialog v-model="showColumnSetting" title="表格列设置" width="400px">
      <el-checkbox-group v-model="visibleColumns">
        <div v-for="col in allColumns" :key="col.prop" class="column-checkbox">
          <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search, Download, Printer, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productionDashboardQuery } from '@/api/production'
import dayjs from 'dayjs'
import printJS from 'print-js'

// --- 销售订单查询相关 ---
const salesQueryForm = reactive({
  startDate: '',
  endDate: '',
  purchaseOrderNo: '',
  productSpec: '',
  pendingQty: ''
})

const normalizePendingQty = () => {
  const value = String(salesQueryForm.pendingQty ?? '').trim()
  return value === '' ? '' : value
}

const salesPage = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

const salesData = ref<any[]>([])

const showColumnSetting = ref(false)
const allColumns = [
  { prop: 'customerName', label: '客户名称', minWidth: '150', visible: true },
  { prop: 'productionOrderNo', label: '生产订单号', width: '140', sortable: true, visible: true },
  { prop: 'purchaseOrderNo', label: '采购单号', width: '140', visible: true },
  { prop: 'customerMaterialNo', label: '客户物料号', width: '140', visible: true },
  { prop: 'productName', label: '产品名称', minWidth: '150', visible: true },
  { prop: 'productSpec', label: '产品规格', minWidth: '200', visible: true },
  { prop: 'orderQuantity', label: '订单数量', width: '100', sortable: true, visible: true },
  { prop: 'price', label: '单价', width: '80', visible: true },
  { prop: 'deliveredQty', label: '已交数量', width: '100', visible: true },
  { prop: 'pendingQty', label: '待交数量', width: '100', sortable: true, visible: true }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const handleSalesSearch = async () => {
  try {
    const res = await productionDashboardQuery({
      salesStartDate: salesQueryForm.startDate ? dayjs(salesQueryForm.startDate).format('YYYY-MM-DD') : '',
      salesEndDate: salesQueryForm.endDate ? dayjs(salesQueryForm.endDate).format('YYYY-MM-DD') : '',
      purchaseOrderNo: salesQueryForm.purchaseOrderNo,
      productSpec: salesQueryForm.productSpec,
      pendingQty: normalizePendingQty()
    })
    if (res.code === 200) {
      const salesRecords = res.data?.salesData || res.data?.sales_orders || []
      salesData.value = salesRecords.map((item: any) => ({
        customerName: item.customerName || item.customer_name || '',
        productionOrderNo: item.productionOrderNo || item.production_order_no || '',
        purchaseOrderNo: item.purchaseOrderNo || item.purchase_order_no || '',
        customerMaterialNo: item.customerMaterialNo || item.customer_material_no || '',
        productName: item.productName || item.product_name || '',
        productSpec: item.productSpec || item.product_spec || '',
        orderQuantity: item.orderQuantity || item.order_quantity || 0,
        price: item.price ? `¥${item.price}` : '',
        deliveredQty: item.deliveredQty || item.delivered_qty || 0,
        pendingQty: item.pendingQty || item.pending_qty || 0
      }))
      salesPage.total = salesData.value.length
    } else {
      ElMessage.error(res.message || '查询销售订单失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询销售订单报错')
  }
}

const handleExportSales = () => {
  ElMessage.success('正在导出销售订单数据...')
}

const handleSalesSizeChange = (val: number) => {
  salesPage.pageSize = val
  handleSalesSearch()
}

const handleSalesCurrentChange = (val: number) => {
  salesPage.currentPage = val
  handleSalesSearch()
}

const printTable = () => {
  if (salesData.value.length === 0) {
    ElMessage.warning('没有可打印的数据')
    return
  }

  const activeCols = allColumns.filter(col => visibleColumns.value.includes(col.prop))
  if (activeCols.length === 0) {
    ElMessage.warning('请至少选择一列打印')
    return
  }

  const printData = salesData.value.map(row => {
    const newRow: any = {}
    activeCols.forEach(col => {
      newRow[col.prop] = row[col.prop]
    })
    return newRow
  })

  printJS({
    printable: printData,
    properties: activeCols.map(col => ({ field: col.prop, displayName: col.label })),
    type: 'json',
    header: '<h2 style="text-align:center;">销售订单查询表</h2>',
    gridHeaderStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center; background-color: #f8f8f8;',
    gridStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center;'
  })
}

// 初始化默认日期
onMounted(() => {
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
  salesQueryForm.startDate = firstDay.toISOString()
  salesQueryForm.endDate = lastDay.toISOString()
  salesQueryForm.pendingQty = ''
  
  // 初始加载数据
  handleSalesSearch()
})
</script>

<style scoped>
.sales-order-query-container {
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
}
.sales-order-query-container :deep(.el-card) {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.sales-order-query-container :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 24px;
  overflow: hidden;
}
.query-area {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-bottom: 20px;
  flex-shrink: 0;
  border: 1px solid rgba(80, 121, 158, 0.06);
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  flex-shrink: 0;
}
.text-danger {
  color: #F56C6C;
  font-weight: bold;
}
.column-checkbox {
  margin-bottom: 10px;
  padding: 4px 0;
  border-radius: 6px;
  transition: background-color 0.2s ease;
}
.column-checkbox:hover {
  background-color: #f5f7fa;
}
.header-actions {
  display: flex;
  gap: 10px;
}
:deep(.el-form-item) {
  margin-bottom: 15px;
  margin-right: 15px;
}
.demo-form-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}
</style>
