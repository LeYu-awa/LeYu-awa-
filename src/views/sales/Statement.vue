<template>
  <div class="statement-container">
    <el-card>
      <!-- 顶部查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="queryForm" class="demo-form-inline">
          <el-form-item label="客户名称">
            <el-select v-model="queryForm.customerName" placeholder="请选择" style="width: 200px" @change="handleCustomerChange">
              <el-option label="鹤壁鑫振华" value="鹤壁鑫振华" />
              <el-option label="上海高施" value="上海高施" />
              <el-option label="常州协佳" value="常州协佳" />
            </el-select>
          </el-form-item>
          <el-form-item label="对账区间">
            <el-date-picker
              v-model="queryForm.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              style="width: 300px"
              value-format="YYYY-MM-DD"
              @change="handleDateChange"
            />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSummary">汇总</el-button>
            <el-button type="success" @click="handleSearch">按对账区间</el-button>
            <el-button plain @click="handlePrint">
              <el-icon><Printer /></el-icon> 打印对账单
            </el-button>
            <el-button plain type="warning" @click="handleExport">
              <el-icon><Download /></el-icon> 导出Excel
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 中间对账单头部信息区 -->
      <div class="statement-header">
        <div class="statement-info">
          <div class="info-item">
            <span class="label">客户名称：</span>
            <span class="value">{{ statementInfo.customerName || '未选择' }}</span>
          </div>
          <div class="info-item">
            <span class="label">对账时间：</span>
            <span class="value">{{ statementInfo.startDate }} 至 {{ statementInfo.endDate }}</span>
          </div>
        </div>
      </div>

      <!-- 底部明细表格区 -->
      <div class="table-area">
        <el-table
          :data="tableData"
          border
          stripe
          show-summary
          :summary-method="getSummaries"
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
        >
          <el-table-column type="index" label="序号" width="60" align="center" />
          <el-table-column prop="deliveryNo" label="送货单号" width="150" align="center" />
          <el-table-column prop="deliveryDate" label="送货日期" width="120" align="center" />
          <el-table-column prop="purchaseOrderNo" label="采购单号" width="150" align="center" />
          <el-table-column prop="productName" label="产品名称" width="150" align="center" />
          <el-table-column prop="spec" label="规格" width="150" align="center" />
          <el-table-column prop="unit" label="单位" width="60" align="center" />
          <el-table-column prop="quantity" label="数量" width="100" align="center" />
          <el-table-column prop="price" label="单价" width="100" align="right">
            <template #default="scope">
              {{ formatCurrency(scope.row.price) }}
            </template>
          </el-table-column>
          <el-table-column prop="amount" label="金额" width="120" align="right">
            <template #default="scope">
              {{ formatCurrency(scope.row.amount) }}
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Printer, Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { TableColumnCtx } from 'element-plus'

// 查询表单
const queryForm = reactive({
  customerName: '鹤壁鑫振华',
  dateRange: [] as string[]
})

// 对账单头部信息
const statementInfo = reactive({
  customerName: '鹤壁鑫振华',
  startDate: '',
  endDate: ''
})

// 表格数据类型
interface StatementItem {
  deliveryNo: string
  deliveryDate: string
  purchaseOrderNo: string
  productName: string
  spec: string
  unit: string
  quantity: number
  price: number
  amount: number
}

const tableData = ref<StatementItem[]>([])

// 模拟数据
const mockData: StatementItem[] = [
  { deliveryNo: 'XS-202511016', deliveryDate: '2025-11-12', purchaseOrderNo: 'POORD004377', productName: 'BF33双抛片', spec: '85*85*0.40', unit: '片', quantity: 100, price: 13.0, amount: 1300.00 },
  { deliveryNo: 'XS-202511027', deliveryDate: '2025-11-18', purchaseOrderNo: 'POORD004365', productName: 'BF33单抛光片', spec: '85*85*0.18', unit: '片', quantity: 100, price: 21.0, amount: 2100.00 },
  { deliveryNo: 'XS-202511028', deliveryDate: '2025-11-19', purchaseOrderNo: 'POORD004365', productName: 'BF33单抛光片', spec: '85*85*0.18', unit: '片', quantity: 100, price: 21.0, amount: 2100.00 },
  { deliveryNo: 'XS-202511028', deliveryDate: '2025-11-19', purchaseOrderNo: 'POORD004365', productName: 'BF33单抛光片', spec: '85*85*0.40', unit: '片', quantity: 100, price: 14.0, amount: 1400.00 }
]

// 格式化金额
const formatCurrency = (value: number) => {
  return '¥' + value.toFixed(2).replace(/\d(?=(\d{3})+\.)/g, '$&,')
}

// 初始化
onMounted(() => {
  const now = new Date()
  // 默认设置为2025年11月以匹配模拟数据
  const startDate = '2025-11-01'
  const endDate = '2025-11-30'
  
  queryForm.dateRange = [startDate, endDate]
  statementInfo.startDate = startDate
  statementInfo.endDate = endDate
  
  // 加载数据
  tableData.value = [...mockData]
})

const handleCustomerChange = (val: string) => {
  statementInfo.customerName = val
}

const handleDateChange = (val: string[]) => {
  if (val) {
    statementInfo.startDate = val[0]
    statementInfo.endDate = val[1]
  } else {
    statementInfo.startDate = ''
    statementInfo.endDate = ''
  }
}

const handleSearch = () => {
  ElMessage.success('查询成功')
  // 实际逻辑：根据条件请求后端
  tableData.value = [...mockData] // 重置模拟数据
}

const handleSummary = () => {
  ElMessage.success('汇总计算完成')
}

const handlePrint = () => {
  window.print()
}

const handleExport = () => {
  ElMessage.success('正在导出Excel...')
}

// 合计行计算
const getSummaries = (param: { columns: TableColumnCtx<StatementItem>[]; data: StatementItem[] }) => {
  const { columns, data } = param
  const sums: string[] = []
  
  columns.forEach((column, index) => {
    if (index === 0) {
      sums[index] = '合计'
      return
    }
    // 只计算金额列
    if (column.property === 'amount') {
      const values = data.map(item => Number(item[column.property]))
      if (!values.every(value => Number.isNaN(value))) {
        const sum = values.reduce((prev, curr) => {
          const value = Number(curr)
          if (!Number.isNaN(value)) {
            return prev + curr
          } else {
            return prev
          }
        }, 0)
        sums[index] = formatCurrency(sum)
      } else {
        sums[index] = ''
      }
    } else {
      sums[index] = ''
    }
  })

  return sums
}
</script>

<style scoped>
.statement-container {
  padding: 20px;
}
.query-area {
  margin-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
  padding-bottom: 10px;
}
.statement-header {
  text-align: center;
  margin-bottom: 30px;
}
.company-name {
  font-size: 22px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 10px;
}
.statement-title {
  font-size: 28px;
  font-weight: bold;
  letter-spacing: 5px;
  margin-bottom: 20px;
  text-decoration: underline;
  text-underline-offset: 5px;
}
.statement-info {
  display: flex;
  justify-content: space-between;
  padding: 0 20px;
  font-size: 16px;
  color: #606266;
}
.info-item {
  display: flex;
  align-items: center;
}
.info-item .label {
  font-weight: bold;
}
.table-area {
  margin-top: 20px;
}
:deep(.el-table__footer-wrapper tbody td) {
  font-weight: bold;
  color: #F56C6C;
}
</style>
