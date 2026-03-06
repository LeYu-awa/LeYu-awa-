<template>
  <div class="order-query-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>订单查询</span>
        </div>
      </template>

      <!-- 查询表单 -->
      <el-form :inline="true" :model="queryForm" class="demo-form-inline">
        <el-form-item label="生产单号">
          <el-input v-model="queryForm.orderNo" placeholder="请输入生产单号" />
        </el-form-item>
        <el-form-item label="客户名称">
          <el-input v-model="queryForm.customerName" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="下单日期">
          <el-date-picker
            v-model="queryForm.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" :icon="Search" @click="handleQuery">查询</el-button>
          <el-button @click="resetQuery">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 操作栏 -->
      <div class="table-operations mb-4">
        <el-button type="success" :icon="Download" @click="exportExcel">导出 Excel</el-button>
        <el-button type="primary" :icon="Printer" @click="printTable">打印表格</el-button>
      </div>

      <!-- 结果表格 -->
      <el-table :data="tableData" border style="width: 100%" id="print-section">
        <el-table-column prop="orderNo" label="生产单号" width="180" sortable />
        <el-table-column prop="customerName" label="客户名称" width="180" sortable />
        <el-table-column prop="productName" label="产品名称" width="150" />
        <el-table-column prop="specification" label="规格型号" width="120" />
        <el-table-column prop="productType" label="产品类型" width="120">
          <template #default="scope">
            <el-tag>{{ getProductTypeName(scope.row.productType) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="processName" label="工艺流程" width="150" />
        <el-table-column prop="quantity" label="数量" width="100" />
        <el-table-column prop="orderDate" label="下单日期" width="120" sortable />
        <el-table-column prop="status" label="状态" width="100">
           <template #default="scope">
            <el-tag :type="getStatusType(scope.row.status)">{{ scope.row.status }}</el-tag>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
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

    <!-- 打印用的隐藏 iframe (简化实现，实际项目可使用 print-js) -->
    <iframe id="printIframe" style="display:none;"></iframe>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Search, Download, Printer } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const queryForm = reactive({
  orderNo: '',
  customerName: '',
  dateRange: [] as string[]
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(20)

// 模拟表格数据
const tableData = ref([
  {
    orderNo: 'PO20231001001',
    customerName: '某某科技公司',
    productName: '晶圆 A',
    specification: '4英寸',
    productType: 'double_polished',
    processName: '标准流程 A',
    quantity: 1000,
    orderDate: '2023-10-01',
    status: '生产中'
  },
  {
    orderNo: 'PO20231001002',
    customerName: '某某电子厂',
    productName: '晶圆 B',
    specification: '6英寸',
    productType: 'single_polished',
    processName: '定制流程 B',
    quantity: 500,
    orderDate: '2023-10-02',
    status: '已完成'
  },
  {
    orderNo: 'PO20231001003',
    customerName: '测试客户',
    productName: '晶圆 C',
    specification: '8英寸',
    productType: 'rough',
    processName: '简单流程',
    quantity: 2000,
    orderDate: '2023-10-05',
    status: '待排产'
  }
])

const getProductTypeName = (type: string) => {
  const map: Record<string, string> = {
    'double_polished': '双抛片',
    'single_polished': '单抛片',
    'rough': '毛坯片'
  }
  return map[type] || type
}

const getStatusType = (status: string) => {
  if (status === '已完成') return 'success'
  if (status === '生产中') return 'primary'
  if (status === '待排产') return 'info'
  return undefined
}

const handleQuery = () => {
  console.log('query', queryForm)
  ElMessage.success('查询已执行')
  // 实际项目中这里会调用 API
}

const resetQuery = () => {
  queryForm.orderNo = ''
  queryForm.customerName = ''
  queryForm.dateRange = []
}

const handleSizeChange = (val: number) => {
  console.log(`${val} items per page`)
}

const handleCurrentChange = (val: number) => {
  console.log(`current page: ${val}`)
}

const exportExcel = () => {
  // 简易 CSV 导出
  const headers = ['生产单号', '客户名称', '产品名称', '规格型号', '产品类型', '工艺流程', '数量', '下单日期', '状态']
  const keys = ['orderNo', 'customerName', 'productName', 'specification', 'productType', 'processName', 'quantity', 'orderDate', 'status']
  
  let csvContent = "data:text/csv;charset=utf-8,\uFEFF" + headers.join(",") + "\n"
  
  tableData.value.forEach(row => {
    const rowData = keys.map(key => {
      let val = row[key as keyof typeof row]
      if (key === 'productType') val = getProductTypeName(val as string)
      return val
    })
    csvContent += rowData.join(",") + "\n"
  })
  
  const encodedUri = encodeURI(csvContent)
  const link = document.createElement("a")
  link.setAttribute("href", encodedUri)
  link.setAttribute("download", "订单数据.csv")
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  
  ElMessage.success('导出成功')
}

const printTable = () => {
  // 简单打印当前页面
  window.print()
}
</script>

<style scoped>
.table-operations {
  display: flex;
  justify-content: flex-end;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
@media print {
  /* 打印时隐藏不需要的元素 */
  .layout-container .el-aside,
  .layout-container .el-header,
  .table-operations,
  .pagination-container,
  .el-form {
    display: none !important;
  }
  .layout-container .el-main {
    padding: 0;
    margin: 0;
  }
  .order-query-container {
    padding: 0;
  }
}
</style>
