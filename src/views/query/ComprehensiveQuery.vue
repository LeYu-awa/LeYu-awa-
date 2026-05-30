<template>
  <div class="comprehensive-query-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">综合查询</div>
        <div>
          <el-button type="success" plain @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <!-- 多维度查询表单 -->
      <el-form :inline="true" :model="queryForm" class="demo-form-inline">
        <el-form-item label="生产单号">
          <el-input v-model="queryForm.orderNo" placeholder="生产单号" />
        </el-form-item>
        <el-form-item label="客户名称">
          <el-input v-model="queryForm.customerName" placeholder="客户名称" />
        </el-form-item>
        <el-form-item label="产品名称">
          <el-input v-model="queryForm.productName" placeholder="产品名称" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="queryForm.status" placeholder="全部状态" style="width: 150px">
            <el-option label="全部" value="" />
            <el-option label="待排产" value="pending" />
            <el-option label="生产中" value="in_production" />
            <el-option label="已完成" value="completed" />
            <el-option label="已发货" value="shipped" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="handleQuery">查询</el-button>
          <el-button @click="resetQuery">重置</el-button>
          <el-button type="primary" :icon="Printer" @click="printTable">打印</el-button>
        </el-form-item>
      </el-form>

      <!-- 结果表格 -->
      <el-table :data="tableData" border style="width: 100%" height="100%" v-if="refreshTable">
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :min-width="col.minWidth"
            :sortable="col.sortable"
          >
             <template v-if="col.prop === 'productType'" #default="scope">
               {{ getProductTypeName(scope.row.productType) }}
             </template>
             <template v-if="col.prop === 'status'" #default="scope">
               <el-tag :type="getStatusType(scope.row.status)">{{ scope.row.status }}</el-tag>
             </template>
          </el-table-column>
        </template>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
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
import { ref, reactive, watch, computed, onMounted } from 'vue'
import { Search, Printer, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productionOrderList } from '@/api/production'
import dayjs from 'dayjs'
import printJS from 'print-js'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

const queryForm = reactive({
  orderNo: '',
  customerName: '',
  productName: '',
  status: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const showColumnSetting = ref(false)
const refreshTable = ref(true)
const loading = ref(false)
const productTypeDict = useDict('product_type')

// 所有可用列定义
const allColumns = [
  { prop: 'orderNo', label: '生产单号', width: '160', sortable: true },
  { prop: 'customerName', label: '客户名称', minWidth: '150', sortable: true },
  { prop: 'productName', label: '产品名称', minWidth: '150', sortable: false },
  { prop: 'specification', label: '规格型号', minWidth: '120', sortable: false },
  { prop: 'productType', label: '产品类型', width: '100', sortable: false },
  { prop: 'processName', label: '工艺流程', width: '140', sortable: false },
  { prop: 'quantity', label: '订单数量', width: '100', sortable: true },
  { prop: 'dispatchedQty', label: '派工数量', width: '100', sortable: true },
  { prop: 'stockedQty', label: '入库数量', width: '100', sortable: true },
  { prop: 'orderDate', label: '下单日期', width: '120', sortable: true },
  { prop: 'deliveryDate', label: '交付日期', width: '120', sortable: true },
  { prop: 'status', label: '状态', width: '100', sortable: false }
]

// 默认显示的列
const visibleColumns = ref(allColumns.map(c => c.prop))

// 计算当前显示的列配置
const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

// 数据
const tableData = ref<any[]>([])

const statusMap: Record<string, string> = {
  pending: '待排产',
  in_production: '生产中',
  in_progress: '生产中',
  completed: '已完成',
  shipped: '已发货'
}

const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productionOrderList({
      productionNo: queryForm.orderNo,
      customerName: queryForm.customerName,
      productName: queryForm.productName,
      status: queryForm.status
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        orderNo: item.production_no || item.order_no || '',
        customerName: item.customer_name || item.customer?.customer_name || '未知客户',
        productName: item.product_name || '',
        specification: item.specification || '',
        productType: item.product_type || '',
        processName: item.process_catalog?.process_code || item.process?.process_code || item.process?.process_name || '暂无工艺',
        quantity: item.quantity || 0,
        dispatchedQty: item.dispatched_quantity || 0,
        stockedQty: item.completed_quantity || 0,
        orderDate: (item.entry_time || item.CreatedAt) ? dayjs(item.entry_time || item.CreatedAt).format('YYYY-MM-DD') : '',
        deliveryDate: item.delivery_date ? dayjs(item.delivery_date).format('YYYY-MM-DD') : '',
        status: statusMap[item.order_status] || item.order_status || '未知'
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
  fetchList()
})

const getStatusType = (status: string) => {
  if (status === '已完成' || status === '已发货') {
    return 'success'
  }
  if (status === '待排产') {
    return 'warning'
  }
  return 'primary'
}

const handleQuery = () => {
  fetchList()
}

const resetQuery = () => {
  queryForm.orderNo = ''
  queryForm.customerName = ''
  queryForm.productName = ''
  queryForm.status = ''
  fetchList()
}

const printTable = () => {
  // 获取当前表格中可见的列
  const properties = columns.value.filter(col => col.visible).map(col => ({
    field: col.prop,
    displayName: col.label
  }))

  if (properties.length === 0) {
    ElMessage.warning('请至少选择一列进行打印')
    return
  }

  // 构造要打印的数据
  const printData = tableData.value.map(row => {
    const newRow: any = {}
    properties.forEach(prop => {
      newRow[prop.field] = prop.field === 'productType'
        ? getProductTypeName(row[prop.field])
        : row[prop.field]
    })
    return newRow
  })

  // 使用 print-js 打印 JSON 数据
  printJS({
    printable: printData,
    properties: properties,
    type: 'json',
    header: '<h2 style="text-align:center;">生产订单综合查询表</h2>',
    style: `
      table { width: 100%; border-collapse: collapse; margin-top: 10px; font-size: 12px; }
      th, td { border: 1px solid #ddd; padding: 8px; text-align: center; }
      th { background-color: #f5f7fa; color: #333; font-weight: bold; }
    `,
    gridHeaderStyle: 'font-weight: bold; border: 1px solid #ddd; text-align: center;',
    gridStyle: 'border: 1px solid #ddd; text-align: center;'
  })
}

// 监听列变化，强制刷新表格以解决某些渲染问题
watch(visibleColumns, () => {
  refreshTable.value = false
  setTimeout(() => {
    refreshTable.value = true
  }, 0)
})
</script>

<style scoped>
.comprehensive-query-container {
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
}
.comprehensive-query-container :deep(.el-card) {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.comprehensive-query-container :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 24px;
  overflow: hidden;
}
.demo-form-inline {
  flex-shrink: 0;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  flex-shrink: 0;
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
@media print {
  .layout-container .el-aside,
  .layout-container .el-header,
  .el-form,
  .pagination-container,
  .el-dialog,
  .card-header .el-button {
    display: none !important;
  }
  .layout-container .el-main {
    padding: 0;
    margin: 0;
  }
  .comprehensive-query-container {
    padding: 0;
  }
}
</style>
