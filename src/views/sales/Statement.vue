<template>
  <div class="statement-container">
    <el-card>
      <div class="page-title">对账单</div>
      <!-- 顶部查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="queryForm" class="demo-form-inline">
          <el-form-item label="客户名称">
            <el-select 
              v-model="queryForm.customerName" 
              placeholder="请选择或输入" 
              style="width: 200px" 
              @change="handleCustomerChange"
              filterable
              allow-create
              default-first-option
            >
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
            <el-button plain type="primary" @click="handlePrint">
              <el-icon><Printer /></el-icon> 打印对账单
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 中间对账单区域（包含标题和表格，作为一个整体大框） -->
      <div class="statement-document">
        <!-- 所有内容包裹在一个大边框里 -->
        <div class="statement-body-box">
          <!-- 头部标题区 -->
          <div class="statement-header-ui">
            <div class="ui-title">铜陵智芯半导体有限公司</div>
            <div class="ui-subtitle">对 账 单</div>
          </div>
          
          <!-- 客户信息区 -->
          <div class="ui-info-row">
            <div class="info-left">客户名称：{{ statementInfo.customerName || '未选择' }}</div>
            <div class="info-right">对账时间：{{ statementInfo.startDate }} --- {{ statementInfo.endDate }}</div>
          </div>

          <!-- 底部明细表格区 -->
          <div class="table-area">
            <el-table
              :data="tableData"
              border
              show-summary
              :summary-method="getSummaries"
              style="width: 100%; border: none;"
              class="statement-table"
              :header-cell-style="{ color: '#000', textAlign: 'center', fontWeight: 'bold', backgroundColor: '#fff', borderColor: '#333' }"
              :cell-style="{ borderColor: '#333' }"
            >
            <el-table-column type="index" label="序号" width="60" align="center" />
            <el-table-column prop="deliveryNo" label="送货单号" min-width="130" align="center" />
            <el-table-column prop="deliveryDate" label="送货日期" min-width="110" align="center" />
            <el-table-column prop="purchaseOrderNo" label="采购单号" min-width="130" align="center" />
            <el-table-column prop="productName" label="产品名称" min-width="150" align="center" />
            <el-table-column prop="spec" label="规格" min-width="120" align="center" />
            <el-table-column prop="unit" label="单位" min-width="60" align="center" />
            <el-table-column prop="quantity" label="数量" min-width="100" align="center" />
            <el-table-column prop="price" label="单价" min-width="100" align="right">
              <template #default="scope">
                {{ formatCurrency(scope.row.price) }}
              </template>
            </el-table-column>
            <el-table-column prop="amount" label="金额" min-width="120" align="right">
              <template #default="scope">
                {{ formatCurrency(scope.row.amount) }}
              </template>
            </el-table-column>
          </el-table>
        </div>

        <!-- 底部签字区 (无边框，留出盖章空间) -->
        <div class="signature-area">
          <div class="sign-block">
            <div class="sign-text">送货单位（盖章）：</div>
            <div class="sign-date">日期：</div>
          </div>
          <div class="sign-block">
            <div class="sign-text">收货单位（盖章）：</div>
            <div class="sign-date">日期：</div>
          </div>
        </div>
        <!-- 闭合 statement-body-box -->
        </div>
      </div>
    </el-card>

    <!-- 隐藏的打印模板 (包裹在一个固定高度、隐藏溢出的容器中，防止撑开网页) -->
    <div style="height: 0; overflow: hidden;">
      <div id="print-statement-template" style="display: none;">
        <div style="font-family: 'SimSun', '宋体', serif; width: 100%; color: #000; box-sizing: border-box;">
          <table style="width: 100%; border-collapse: collapse; text-align: center; font-size: 14px; table-layout: fixed;">
          <!-- 1. 公司名称 (外边框: 左右上) -->
          <tr>
            <td class="print-company-title" colspan="10" style="padding: 10px 6px 5px 6px; font-weight: bold; border-top: 1px solid #333; border-left: 1px solid #333; border-right: 1px solid #333; border-bottom: none;">
              铜陵智芯半导体有限公司
            </td>
          </tr>
          
          <!-- 2. 副标题 (外边框: 左右, 底部加线与客户信息隔开) -->
          <tr>
            <td class="print-statement-title" colspan="10" style="padding: 5px 6px 15px 6px; font-weight: bold; letter-spacing: 20px; border-left: 1px solid #333; border-right: 1px solid #333; border-bottom: 1px solid #333; border-top: none;">
              对 账 单
            </td>
          </tr>
          
          <!-- 3. 客户名称与时间 (外边框: 左右, 底部与表格隔开) -->
          <tr>
            <td colspan="2" style="border-left: 1px solid #333; border-top: none; border-bottom: 1px solid #333; border-right: none; padding: 8px; text-align: right; font-weight: bold; font-size: 16px;">
              客户名称：
            </td>
            <td colspan="4" style="border-top: none; border-bottom: 1px solid #333; border-left: none; border-right: none; padding: 8px; text-align: left; font-weight: bold; font-size: 16px;">
              {{ statementInfo.customerName || '未选择' }}
            </td>
            <td colspan="4" style="border-right: 1px solid #333; border-top: none; border-bottom: 1px solid #333; border-left: none; padding: 8px; text-align: right; font-size: 16px; padding-right: 20px;">
              对账时间：{{ statementInfo.startDate }} --- {{ statementInfo.endDate }}
            </td>
          </tr>
          
          <!-- 4. 表头 -->
          <tr style="font-weight: normal; font-size: 16px;">
            <td style="border: 1px solid #333; padding: 6px; width: 6%;">序号</td>
            <td style="border: 1px solid #333; padding: 6px; width: 12%;">送货单号</td>
            <td style="border: 1px solid #333; padding: 6px; width: 12%;">送货日期</td>
            <td style="border: 1px solid #333; padding: 6px; width: 12%;">采购单号</td>
            <td style="border: 1px solid #333; padding: 6px; width: 16%;">产品名称</td>
            <td style="border: 1px solid #333; padding: 6px; width: 12%;">规格</td>
            <td style="border: 1px solid #333; padding: 6px; width: 6%;">单位</td>
            <td style="border: 1px solid #333; padding: 6px; width: 8%;">数量</td>
            <td style="border: 1px solid #333; padding: 6px; width: 8%;">单价</td>
            <td style="border: 1px solid #333; padding: 6px; width: 8%;">金额</td>
          </tr>
          
          <!-- 5. 数据行 -->
          <tr v-for="(item, index) in tableData" :key="index" style="font-size: 14px; height: 30px;">
            <td style="border: 1px solid #333; padding: 6px;">{{ index + 1 }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.deliveryNo }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.deliveryDate }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.purchaseOrderNo }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.productName }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.spec }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.unit }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ item.quantity }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ formatCurrency(item.price) }}</td>
            <td style="border: 1px solid #333; padding: 6px;">{{ formatCurrency(item.amount) }}</td>
          </tr>
          
          <!-- 6. 填补空行 -->
          <tr v-for="i in Math.max(0, 10 - tableData.length)" :key="'empty'+i" style="height: 30px;">
            <td style="border: 1px solid #333; padding: 6px;">&nbsp;</td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
          </tr>
          
          <!-- 7. 合计行 -->
          <tr style="height: 30px; font-size: 15px;">
            <td colspan="7" style="border: 1px solid #333; padding: 6px; text-align: left; font-weight: bold;">合计：</td>
            <td style="border: 1px solid #333; padding: 6px; font-weight: bold;">{{ totalQuantity }}</td>
            <td style="border: 1px solid #333; padding: 6px;"></td>
            <td style="border: 1px solid #333; padding: 6px; text-align: right; font-weight: bold;">{{ formatCurrency(totalAmount) }}</td>
          </tr>

          <!-- 8. 底部签字区空行 (外边框: 左右) -->
          <tr style="height: 20px;">
            <td colspan="10" style="border-left: 1px solid #333; border-right: 1px solid #333; border-top: none; border-bottom: none; padding: 6px;">&nbsp;</td>
          </tr>
          
          <!-- 9. 底部签字区 (外边框: 左右) -->
          <tr style="height: 40px; font-size: 15px;">
            <td colspan="5" style="border-left: 1px solid #333; border-top: none; border-bottom: none; border-right: none; padding: 6px; text-align: left; padding-left: 50px; vertical-align: top;">送货单位（盖章）：</td>
            <td colspan="5" style="border-right: 1px solid #333; border-top: none; border-bottom: none; border-left: none; padding: 6px; text-align: left; padding-left: 50px; vertical-align: top;">收货单位（盖章）：</td>
          </tr>
          <tr style="height: 40px; font-size: 15px;">
            <td colspan="5" style="border-left: 1px solid #333; border-bottom: 1px solid #333; border-top: none; border-right: none; padding: 6px; text-align: left; padding-left: 50px; vertical-align: bottom; padding-bottom: 15px;">日期：</td>
            <td colspan="5" style="border-right: 1px solid #333; border-bottom: 1px solid #333; border-top: none; border-left: none; padding: 6px; text-align: left; padding-left: 50px; vertical-align: bottom; padding-bottom: 15px;">日期：</td>
          </tr>
        </table>
      </div>
    </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Printer } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { TableColumnCtx } from 'element-plus'
import { getSalesStatement } from '@/api/sales'
import dayjs from 'dayjs'
import printJS from 'print-js'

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

const totalQuantity = computed(() => {
  return tableData.value.reduce((sum, item) => sum + (Number(item.quantity) || 0), 0)
})

const totalAmount = computed(() => {
  return tableData.value.reduce((sum, item) => sum + (Number(item.amount) || 0), 0)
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
  // 先把隐藏的元素显示出来，打印完再隐藏
  const printElement = document.getElementById('print-statement-template')
  if (printElement) {
    printElement.style.display = 'block'
  }

  setTimeout(() => {
    printJS({
      printable: 'print-statement-template',
      type: 'html',
      targetStyles: ['*'],
      documentTitle: '对账单',
      style: `
        @page { size: A4 landscape; margin: 10mm; }
        body { -webkit-print-color-adjust: exact; print-color-adjust: exact; }
        /* 强制覆盖所有的 table border 以确保干净 */
        table { border-collapse: collapse !important; }
        td { box-sizing: border-box !important; }
        .print-company-title { font-size: 40px !important; }
        .print-statement-title { font-size: 32px !important; }
      `,
      onPrintDialogClose: () => {
        // 打印对话框关闭后，重新隐藏元素
        if (printElement) {
          printElement.style.display = 'none'
        }
      }
    })
  }, 100)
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
  /* 交由全局控制 */
  background-color: #fff;
  min-height: 100%;
}
.query-area {
  margin-bottom: 20px;
  /* 移除底部的横线 */
  border-bottom: none;
  padding-bottom: 10px;
}
.statement-document {
  /* 外层完全不带边框 */
  border: none; 
  padding: 0; 
  background-color: #fff;
  box-shadow: none;
  font-family: 'SimSun', '宋体', serif; /* 设置整个文档区域为宋体 */
  margin-top: 20px;
}
.statement-body-box {
  /* 这里是包围客户信息、表格和底部盖章区的那个大长方形黑框 */
  border: 1px solid #333;
}
.statement-header-ui {
  margin-bottom: 0;
  padding-top: 20px; /* 给标题上方留出空间 */
  border: none; /* 标题区没有边框 */
}
.ui-title {
  text-align: center;
  font-size: 28px;
  font-weight: bold;
  letter-spacing: 2px;
  margin-bottom: 10px;
  color: #000; /* 改为纯黑 */
}
.ui-subtitle {
  text-align: center;
  font-size: 24px;
  font-weight: bold;
  letter-spacing: 10px;
  margin-bottom: 30px;
  color: #000; /* 改为纯黑 */
}
.ui-info-row {
  display: flex;
  justify-content: space-between;
  border-top: 1px solid #333; 
  border-bottom: none; 
  padding: 12px 20px;
  background-color: #fff;
  font-size: 15px;
  font-weight: bold;
  color: #000;
}
.signature-area {
  display: flex;
  justify-content: space-between;
  padding: 40px 60px; /* 给上下左右留出充足的盖章空间 */
  font-size: 16px;
  font-weight: bold;
  color: #000;
  /* 底部签字区也不需要边框了，由外层 statement-body-box 包裹 */
}
.sign-block {
  display: flex;
  flex-direction: column;
  gap: 30px; /* 盖章单位和日期之间的垂直距离 */
}
.sign-text, .sign-date {
  min-width: 200px;
}
/* 去除斑马纹背景，改成纯白，且加深表格线条 */
.statement-table {
  background-color: #fff !important;
  font-family: 'SimSun', '宋体', serif !important; /* 强制表格内字体为宋体 */
  border-top: 1px solid #333; /* 顶部线条变细一点 */
}
.statement-table :deep(.el-table__body tr),
.statement-table :deep(.el-table__body td),
.statement-table :deep(.el-table__header th),
.statement-table :deep(.el-table__footer-wrapper tbody td) {
  background-color: #fff !important;
  font-family: 'SimSun', '宋体', serif !important; /* 强制表格内字体为宋体 */
}
.statement-table :deep(.el-table__row td),
.statement-table :deep(th.el-table__cell) {
  border-color: #333; /* 把表格内部线条改为 #333，比纯黑柔和一点，视觉上显得没那么粗 */
  color: #000;
  border-width: 1px; /* 强制1px宽度，防止表格组件内部样式叠加变粗 */
}
.statement-table :deep(.el-table__border-left-patch) {
  background-color: transparent; /* 去除左侧多余的边框修补 */
}
:deep(.el-table__footer-wrapper tbody td) {
  font-weight: bold;
  color: #000;
  border-color: #333; /* 合计行线条 */
  border-width: 1px;
}
</style>
