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
import { getSalesStatement } from '@/api/sales'
import dayjs from 'dayjs'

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
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getSalesStatement({
      customerName: queryForm.customerName,
      startDate: statementInfo.startDate,
      endDate: statementInfo.endDate
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        deliveryNo: item.delivery_no || '',
        deliveryDate: item.delivery_date ? dayjs(item.delivery_date).format('YYYY-MM-DD') : '',
        purchaseOrderNo: item.purchase_order_no || '',
        productName: item.product_name || '',
        spec: item.spec || '',
        unit: item.unit || '片',
        quantity: item.quantity || 0,
        price: item.price || 0,
        amount: item.amount || 0
      }))
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

// 格式化金额
const formatCurrency = (value: number) => {
  if (!value) return '¥0.00'
  return '¥' + Number(value).toFixed(2).replace(/\d(?=(\d{3})+\.)/g, '$&,')
}

// 初始化
onMounted(() => {
  const now = new Date()
  const startDate = dayjs().startOf('month').format('YYYY-MM-DD')
  const endDate = dayjs().endOf('month').format('YYYY-MM-DD')
  
  queryForm.dateRange = [startDate, endDate]
  statementInfo.startDate = startDate
  statementInfo.endDate = endDate
  
  fetchList()
})

const handleCustomerChange = (val: string) => {
  statementInfo.customerName = val
}

const handleDateChange = (val: string[]) => {
  if (val && val.length === 2) {
    statementInfo.startDate = val[0]
    statementInfo.endDate = val[1]
  } else {
    statementInfo.startDate = ''
    statementInfo.endDate = ''
  }
}

const handleSearch = () => {
  fetchList()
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
