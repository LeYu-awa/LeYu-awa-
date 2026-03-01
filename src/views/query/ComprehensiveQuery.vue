<template>
  <div class="comprehensive-query-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>综合查询</span>
          <el-button @click="showColumnSetting = true">表格设置</el-button>
        </div>
      </template>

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
            <el-option label="生产中" value="producing" />
            <el-option label="已完成" value="completed" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="handleQuery">查询</el-button>
          <el-button @click="resetQuery">重置</el-button>
          <el-button type="primary" :icon="Printer" @click="printTable">打印</el-button>
        </el-form-item>
      </el-form>

      <!-- 结果表格 -->
      <el-table :data="tableData" border style="width: 100%" v-if="refreshTable">
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :sortable="col.sortable"
          >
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
import { ref, reactive, watch, computed } from 'vue'
import { Search, Printer } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const queryForm = reactive({
  orderNo: '',
  customerName: '',
  productName: '',
  status: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(50)
const showColumnSetting = ref(false)
const refreshTable = ref(true)

// 所有可用列定义
const allColumns = [
  { prop: 'orderNo', label: '生产单号', width: '160', sortable: true },
  { prop: 'customerName', label: '客户名称', width: '150', sortable: true },
  { prop: 'productName', label: '产品名称', width: '120', sortable: false },
  { prop: 'specification', label: '规格型号', width: '100', sortable: false },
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

// 模拟数据
const tableData = ref(Array.from({ length: 10 }).map((_, i) => ({
  orderNo: `PO20231001${String(i + 1).padStart(3, '0')}`,
  customerName: `客户 ${String.fromCharCode(65 + i)}`,
  productName: '晶圆 X',
  specification: '4英寸',
  productType: '双抛片',
  processName: '标准流程',
  quantity: 1000 + i * 100,
  dispatchedQty: 500 + i * 50,
  stockedQty: 200 + i * 20,
  orderDate: '2023-10-01',
  deliveryDate: '2023-10-20',
  status: i % 2 === 0 ? '生产中' : '已完成'
})))

const getStatusType = (status: string) => {
  return status === '已完成' ? 'success' : 'primary'
}

const handleQuery = () => {
  ElMessage.success('查询已执行')
}

const resetQuery = () => {
  queryForm.orderNo = ''
  queryForm.customerName = ''
  queryForm.productName = ''
  queryForm.status = ''
}

const printTable = () => {
  window.print()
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
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.column-checkbox {
  margin-bottom: 10px;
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
