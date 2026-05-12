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
              placeholder="请选择或输入客户名称" 
              style="width: 240px" 
              @change="handleCustomerChange"
              filterable
              remote
              reserve-keyword
              allow-create
              default-first-option
              clearable
              :loading="customerLoading"
              :remote-method="handleCustomerSearch"
            >
              <el-option
                v-for="customer in customerOptions"
                :key="customer"
                :label="customer"
                :value="customer"
              />
            </el-select>
          </el-form-item>
          <el-form-item>
            <div class="statement-source-note">对账来源：产品出库记录，按出库日期区间汇总</div>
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
            <el-button type="primary" :loading="loading" @click="handleSummary">汇总</el-button>
            <el-button type="success" :loading="loading" @click="handleSearch">按对账区间</el-button>
            <el-button plain type="success" @click="handleExportExcel">
              <el-icon><Download /></el-icon> 导出为1型对账单
            </el-button>
            <el-button plain type="success" @click="handleExportExcelType2">
              <el-icon><Download /></el-icon> 导出为2型对账单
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
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { TableColumnCtx } from 'element-plus'
import { getCustomerList } from '@/api/customer'
import { getSalesStatement, summarySalesStatement } from '@/api/sales'
import dayjs from 'dayjs'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'

// 查询表单
const queryForm = reactive({
  customerName: '',
  dateRange: [] as string[]
})

const statementInfo = reactive({
  customerName: '',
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
const customerLoading = ref(false)
const customerOptions = ref<string[]>([])

const loadCustomerOptions = async (keyword = '') => {
  customerLoading.value = true
  try {
    const res = await getCustomerList({ page: 1, pageSize: 50, keyword })
    if (res.code === 200) {
      const names = (res.data || [])
        .map((item: any) => item.customer_name || item.customerName || item.name || '')
        .map((name: string) => name.trim())
        .filter(Boolean)
      customerOptions.value = Array.from(new Set(names))
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || error.message || '客户列表加载失败')
  } finally {
    customerLoading.value = false
  }
}

const handleCustomerSearch = (keyword: string) => {
  loadCustomerOptions(keyword)
}

const normalizeStatementItem = (item: any): StatementItem => ({
  deliveryNo: item.deliveryNo || item.delivery_no || '',
  deliveryDate: item.deliveryDate || item.delivery_date ? dayjs(item.deliveryDate || item.delivery_date).format('YYYY-MM-DD') : '',
  purchaseOrderNo: item.purchaseOrderNo || item.purchase_order_no || '',
  productName: item.productName || item.product_name || '',
  spec: item.spec || item.specification || '',
  unit: item.unit || '片',
  quantity: Number(item.quantity) || 0,
  price: Number(item.price) || 0,
  amount: Number(item.amount) || 0
})

const syncStatementInfo = () => {
  statementInfo.customerName = (queryForm.customerName || '').trim()
  const range = queryForm.dateRange || []
  statementInfo.startDate = range[0] || ''
  statementInfo.endDate = range[1] || ''
}

const validateQuery = () => {
  syncStatementInfo()
  if (!statementInfo.customerName) {
    ElMessage.warning('请先选择客户')
    return false
  }
  if (!statementInfo.startDate || !statementInfo.endDate) {
    ElMessage.warning('请选择对账区间')
    return false
  }
  if (dayjs(statementInfo.startDate).isAfter(dayjs(statementInfo.endDate))) {
    ElMessage.warning('开始日期不能晚于结束日期')
    return false
  }
  return true
}

const fetchList = async (showSuccess = false) => {
  if (!validateQuery()) return
  loading.value = true
  try {
    const res = await getSalesStatement({
      customerName: statementInfo.customerName,
      startDate: statementInfo.startDate,
      endDate: statementInfo.endDate
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map(normalizeStatementItem)
      if (showSuccess) {
        ElMessage.success(`已按对账区间查询到 ${tableData.value.length} 条明细`)
      }
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || error.message || '查询报错')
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
onMounted(async () => {
  const startDate = dayjs().startOf('month').format('YYYY-MM-DD')
  const endDate = dayjs().endOf('month').format('YYYY-MM-DD')
  
  queryForm.dateRange = [startDate, endDate]
  statementInfo.startDate = startDate
  statementInfo.endDate = endDate
  
  await loadCustomerOptions()
})

const totalQuantity = computed(() => {
  return tableData.value.reduce((sum, item) => sum + (Number(item.quantity) || 0), 0)
})

const totalAmount = computed(() => {
  return tableData.value.reduce((sum, item) => sum + (Number(item.amount) || 0), 0)
})

const handleCustomerChange = (val: string) => {
  statementInfo.customerName = (val || '').trim()
}

const handleDateChange = (val?: string[]) => {
  if (val && val.length === 2) {
    statementInfo.startDate = val[0] || ''
    statementInfo.endDate = val[1] || ''
  } else {
    statementInfo.startDate = ''
    statementInfo.endDate = ''
  }
}

const handleSearch = () => {
  fetchList(true)
}

const handleSummary = async () => {
  if (!validateQuery()) return
  
  loading.value = true
  try {
    const res = await summarySalesStatement({
      customerName: statementInfo.customerName,
      startDate: statementInfo.startDate,
      endDate: statementInfo.endDate
    })
    if (res.code === 200) {
      const result = res.data || {}
      tableData.value = (result.items || []).map(normalizeStatementItem)
      ElMessage.success(`汇总成功：生成 ${result.createdCount || tableData.value.length} 条，数量 ${result.totalQuantity || totalQuantity.value}，金额 ${formatCurrency(result.totalAmount || totalAmount.value)}`)
    } else {
      ElMessage.error(res.message || '汇总失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || error.message || '汇总请求异常')
  } finally {
    loading.value = false
  }
}

// 金额转大写
const digitToChinese = (money: number) => {
  const cnNums = ['零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖']
  const cnIntRadix = ['', '拾', '佰', '仟']
  const cnIntUnits = ['', '万', '亿', '兆']
  const cnDecUnits = ['角', '分', '毫', '厘']
  const cnInteger = '整'
  const cnIntLast = '元'
  let integerNum = ''
  let decimalNum = ''
  let chineseStr = ''
  let parts: string[] = []
  if (money === 0) {
    return cnNums[0] + cnIntLast + cnInteger
  }
  money = parseFloat(money.toString())
  if (isNaN(money)) {
    return ''
  }
  money = Math.round(money * 100) / 100
  const moneyStr = money.toString()
  if (moneyStr.indexOf('.') === -1) {
    integerNum = moneyStr
    decimalNum = ''
  } else {
    parts = moneyStr.split('.')
    integerNum = parts[0] || ''
    decimalNum = (parts[1] || '').substring(0, 4)
  }
  if (parseInt(integerNum, 10) > 0) {
    let zeroCount = 0
    const IntLen = integerNum.length
    for (let i = 0; i < IntLen; i++) {
      const n = integerNum.substr(i, 1)
      const p = IntLen - i - 1
      const q = p / 4
      const m = p % 4
      if (n === '0') {
        zeroCount++
      } else {
        if (zeroCount > 0) {
          chineseStr += cnNums[0]
        }
        zeroCount = 0
        chineseStr += (cnNums[parseInt(n, 10)] || '') + (cnIntRadix[m] || '')
      }
      if (m === 0 && zeroCount < 4) {
        chineseStr += cnIntUnits[Math.floor(q)]
      }
    }
    chineseStr += cnIntLast
  }
  if (decimalNum !== '') {
    const decLen = decimalNum.length
    for (let i = 0; i < decLen; i++) {
      const n = decimalNum.substr(i, 1)
      if (n !== '0') {
        chineseStr += (cnNums[parseInt(n, 10)] || '') + (cnDecUnits[i] || '')
      }
    }
  }
  if (chineseStr === '') {
    chineseStr += cnNums[0] + cnIntLast + cnInteger
  } else if (decimalNum === '') {
    chineseStr += cnInteger
  }
  return chineseStr
}

const handleExportExcel = async () => {
  try {
    const workbook = new ExcelJS.Workbook()
    const worksheet = workbook.addWorksheet('1型对账单', {
      pageSetup: {
        paperSize: 9,
        orientation: 'landscape',
        fitToPage: false,
        scale: 95,
        horizontalCentered: true,
        verticalCentered: true,
        margins: {
          left: 0.1,
          right: 0.1,
          top: 0.75,
          bottom: 0.75,
          header: 0.3,
          footer: 0.3
        }
      }
    })

    worksheet.columns = [
      { width: 6 },  // 序号
      { width: 12 },   // 送货单号
      { width: 10 },   // 送货日期
      { width: 12 },   // 采购单号
      { width: 19 },   // 产品名称
      { width: 15 },   // 规格
      { width: 6 },    // 单位
      { width: 9 },    // 数量
      { width: 10 },   // 单价
      { width: 12 }    // 金额
    ]

    // 2. 公司名称 (合并10列)
    const titleRow = worksheet.addRow(['铜陵智芯半导体有限公司'])
    worksheet.mergeCells(`A${titleRow.number}:J${titleRow.number}`)
    titleRow.height = 45
    for (let i = 1; i <= 10; i++) {
      const cell = titleRow.getCell(i)
      cell.border = {
        top: { style: 'medium' },
        left: i === 1 ? { style: 'medium' } : undefined,
        right: i === 10 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' }
      }
      if (i === 1) {
        cell.font = { name: '宋体', size: 20, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
      }
    }

    // 3. 副标题 (合并10列)
    const subTitleRow = worksheet.addRow(['对 账 单'])
    worksheet.mergeCells(`A${subTitleRow.number}:J${subTitleRow.number}`)
    subTitleRow.height = 40
    for (let i = 1; i <= 10; i++) {
      const cell = subTitleRow.getCell(i)
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : undefined,
        right: i === 10 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' }
      }
      if (i === 1) {
        cell.font = { name: '宋体', size: 18, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
      }
    }

    // 4. 客户信息行 (合并前5列和后5列)
    const infoRow = worksheet.addRow([
      `客户名称：${statementInfo.customerName || '未选择'}`, '', '', '', '',
      `对账时间：${statementInfo.startDate} ~ ${statementInfo.endDate}`, '', '', '', ''
    ])
    worksheet.mergeCells(`A${infoRow.number}:E${infoRow.number}`)
    worksheet.mergeCells(`F${infoRow.number}:J${infoRow.number}`)
    infoRow.height = 30
    
    for (let i = 1; i <= 5; i++) {
      const cell = infoRow.getCell(i)
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' },
        right: i === 5 ? { style: 'thin' } : undefined
      }
      if (i === 1) {
        cell.font = { name: '宋体', size: 12, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'left', indent: 1 }
      }
    }

    for (let i = 6; i <= 10; i++) {
      const cell = infoRow.getCell(i)
      cell.border = {
        top: { style: 'thin' },
        left: i === 6 ? { style: 'thin' } : undefined,
        bottom: { style: 'thin' },
        right: i === 10 ? { style: 'medium' } : undefined
      }
      if (i === 6) {
        cell.font = { name: '宋体', size: 12, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'right', indent: 1 }
      }
    }

    // 5. 表头
    const headerRow = worksheet.addRow([
      '序号', '送货单号', '送货日期', '采购单号', '产品名称', '规格', '单位', '数量', '单价', '金额'
    ])
    headerRow.height = 25
    headerRow.eachCell((cell, colNumber) => {
      cell.font = { name: '宋体', size: 9, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'center', wrapText: true }
      cell.fill = {
        type: 'pattern',
        pattern: 'solid',
        fgColor: { argb: 'FFF9F9F9' }
      }
      cell.border = {
        top: { style: 'thin' },
        left: { style: 'thin' },
        right: colNumber === 10 ? { style: 'medium' } : { style: 'thin' },
        bottom: { style: 'thin' }
      }
    })

    // 6. 数据行
    tableData.value.forEach((item, index) => {
      const row = worksheet.addRow([
        index + 1,
        item.deliveryNo,
        item.deliveryDate,
        item.purchaseOrderNo,
        item.productName,
        item.spec,
        item.unit,
        item.quantity,
        item.price,
        item.amount
      ])
      const productNameLines = Math.ceil((item.productName || '').length / 12)
      const specLines = Math.ceil((item.spec || '').length / 10)
      const maxLines = Math.max(productNameLines, specLines, 1)
      row.height = Math.max(28, maxLines * 14)
      row.eachCell((cell, colNumber) => {
        cell.font = { name: '宋体', size: 8.5 }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
        if (colNumber === 5 || colNumber === 6) {
          cell.alignment = { vertical: 'middle', horizontal: 'left', wrapText: true }
        }
        if (colNumber === 9 || colNumber === 10) {
          cell.alignment.horizontal = 'right'
          cell.numFmt = '¥#,##0.00'
        }
        cell.border = {
          top: { style: 'thin' },
          left: { style: 'thin' },
          right: colNumber === 10 ? { style: 'medium' } : { style: 'thin' },
          bottom: { style: 'thin' }
        }
      })
    })

    const emptyRowsCount = Math.max(0, 8 - tableData.value.length)
    for (let i = 0; i < emptyRowsCount; i++) {
      const row = worksheet.addRow(['', '', '', '', '', '', '', '', '', ''])
      row.height = 25
      row.eachCell((cell, colNumber) => {
        cell.border = {
          top: { style: 'thin' },
          left: { style: 'thin' },
          right: colNumber === 10 ? { style: 'medium' } : { style: 'thin' },
          bottom: { style: 'thin' }
        }
      })
    }

    // 7. 合计行
    const summaryRow = worksheet.addRow(['合计：', '', '', '', '', '', '', totalQuantity.value, '', totalAmount.value])
    worksheet.mergeCells(`A${summaryRow.number}:G${summaryRow.number}`)
    summaryRow.height = 30
    summaryRow.eachCell((cell, colNumber) => {
      cell.font = { name: '宋体', size: 11, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'center' }
      if (colNumber === 1) cell.alignment.horizontal = 'right'
      if (colNumber === 10) {
        cell.alignment.horizontal = 'right'
        cell.numFmt = '¥#,##0.00'
      }
      cell.border = {
        top: { style: 'thin' },
        left: { style: 'thin' },
        right: colNumber === 10 ? { style: 'medium' } : { style: 'thin' },
        bottom: { style: 'thin' }
      }
    })

    // 8. 签字盖章区
    const signRow1 = worksheet.addRow(['送货单位（盖章）：', '', '', '', '', '收货单位（盖章）：', '', '', '', ''])
    worksheet.mergeCells(`A${signRow1.number}:E${signRow1.number}`)
    worksheet.mergeCells(`F${signRow1.number}:J${signRow1.number}`)
    signRow1.height = 40
    
    for (let i = 1; i <= 10; i++) {
      const cell = signRow1.getCell(i)
      cell.font = { name: '宋体', size: 12, bold: true }
      cell.alignment = { vertical: 'top', horizontal: 'left', indent: 2 }
      cell.border = {
        left: i === 1 ? { style: 'medium' } : (i === 6 ? { style: 'thin' } : undefined),
        right: i === 5 ? { style: 'thin' } : (i === 10 ? { style: 'medium' } : undefined)
      }
    }

    const signRow2 = worksheet.addRow(['日期：', '', '', '', '', '日期：', '', '', '', ''])
    worksheet.mergeCells(`A${signRow2.number}:E${signRow2.number}`)
    worksheet.mergeCells(`F${signRow2.number}:J${signRow2.number}`)
    signRow2.height = 35
    
    for (let i = 1; i <= 10; i++) {
      const cell = signRow2.getCell(i)
      cell.font = { name: '宋体', size: 12, bold: true }
      cell.alignment = { vertical: 'top', horizontal: 'left', indent: 2 }
      cell.border = {
        left: i === 1 ? { style: 'medium' } : (i === 6 ? { style: 'thin' } : undefined),
        right: i === 5 ? { style: 'thin' } : (i === 10 ? { style: 'medium' } : undefined),
        bottom: { style: 'medium' }
      }
    }

    worksheet.views = [{ state: 'frozen', ySplit: 5 }]
    worksheet.pageSetup.printTitlesRow = `${headerRow.number}:${headerRow.number}`

    const lastRow = worksheet.rowCount
    for (let rowNum = 1; rowNum <= lastRow; rowNum++) {
      const cell = worksheet.getCell(`A${rowNum}`)
      const existingBorder = cell.border || {}
      cell.border = {
        ...existingBorder,
        left: { style: 'medium' }
      }
    }
    worksheet.pageSetup.printArea = `A1:J${lastRow}`

    const buffer = await workbook.xlsx.writeBuffer()
    const fileName = `1型对账单_${queryForm.customerName}_${dayjs().format('YYYYMMDD')}.xlsx`
    saveAs(new Blob([buffer]), fileName)
    ElMessage.success('1型对账单导出成功')
  } catch (error: any) {
    console.error('1型对账单导出失败:', error)
    ElMessage.error('1型对账单导出失败')
  }
}

const handleExportExcelType2 = async () => {
  try {
    const workbook = new ExcelJS.Workbook()
    const worksheet = workbook.addWorksheet('2型对账单', {
      pageSetup: {
        paperSize: 9,
        orientation: 'landscape',
        fitToPage: false,
        scale: 95,
        horizontalCentered: true,
        verticalCentered: true,
        margins: {
          left: 0.1,
          right: 0.1,
          top: 0.75,
          bottom: 0.75,
          header: 0.3,
          footer: 0.3
        }
      }
    })

    worksheet.columns = [
      { width: 13 },  // 送货单号
      { width: 20 },  // 产品名称
      { width: 13 },  // 订单号
      { width: 15 },  // 规格
      { width: 4.5 }, // 单位
      { width: 8.5 }, // 数量
      { width: 9.5 }, // 单价
      { width: 12.5 },// 金额
      { width: 10 }   // 备注
    ]

    // 2. 公司名称 (合并9列)
    const titleRow = worksheet.addRow(['铜陵智芯半导体有限公司'])
    worksheet.mergeCells(`A${titleRow.number}:I${titleRow.number}`)
    titleRow.height = 45
    for (let i = 1; i <= 9; i++) {
      const cell = titleRow.getCell(i)
      cell.border = {
        top: { style: 'medium' },
        left: i === 1 ? { style: 'medium' } : undefined,
        right: i === 9 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' }
      }
      if (i === 1) {
        cell.font = { name: '宋体', size: 20, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
      }
    }

    // 3. 副标题 (合并9列)
    const subTitleRow = worksheet.addRow(['对 账 单'])
    worksheet.mergeCells(`A${subTitleRow.number}:I${subTitleRow.number}`)
    subTitleRow.height = 40
    for (let i = 1; i <= 9; i++) {
      const cell = subTitleRow.getCell(i)
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : undefined,
        right: i === 9 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' }
      }
      if (i === 1) {
        cell.font = { name: '宋体', size: 18, bold: true }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
      }
    }

    // 4. 客户名称与对账日期行
    const infoRow = worksheet.addRow([
      `客户名称：${statementInfo.customerName || '未选择'}`, '', '', '',
      `对账日期：${statementInfo.startDate} 至 ${statementInfo.endDate}`, '', '', '', ''
    ])
    worksheet.mergeCells(`A${infoRow.number}:D${infoRow.number}`)
    worksheet.mergeCells(`E${infoRow.number}:I${infoRow.number}`)
    infoRow.height = 30
    
    for (let i = 1; i <= 9; i++) {
      const cell = infoRow.getCell(i)
      cell.font = { name: '宋体', size: 11, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'center' }
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : (i === 5 ? { style: 'thin' } : undefined),
        right: i === 9 ? { style: 'medium' } : (i === 4 ? { style: 'thin' } : undefined),
        bottom: { style: 'thin' }
      }
      if (i === 1) {
        cell.alignment.horizontal = 'left'
        cell.alignment.indent = 1
      }
      if (i === 5) {
        cell.alignment.horizontal = 'right'
        cell.alignment.indent = 1
      }
    }

    // 5. 表头
    const headerRow = worksheet.addRow([
      '送货单号', '产品名称', '订单号', '规格', '单位', '数量', '单价(¥)', '金额', '备注'
    ])
    headerRow.height = 25
    headerRow.eachCell((cell, colNumber) => {
      cell.font = { name: '宋体', size: 9, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'center', wrapText: true }
      cell.border = {
        top: { style: 'thin' },
        left: { style: 'thin' },
        right: colNumber === 9 ? { style: 'medium' } : { style: 'thin' },
        bottom: { style: 'thin' }
      }
    })

    // 6. 数据行
    tableData.value.forEach((item) => {
      const row = worksheet.addRow([
        item.deliveryNo,
        item.productName,
        item.purchaseOrderNo,
        item.spec,
        item.unit,
        item.quantity,
        item.price,
        item.amount,
        ''
      ])
      const productNameLines2 = Math.ceil((item.productName || '').length / 12)
      const specLines2 = Math.ceil((item.spec || '').length / 10)
      const maxLines2 = Math.max(productNameLines2, specLines2, 1)
      row.height = Math.max(28, maxLines2 * 14)
      row.eachCell((cell, colNumber) => {
        cell.font = { name: '宋体', size: 8.5 }
        cell.alignment = { vertical: 'middle', horizontal: 'center' }
        if (colNumber === 2 || colNumber === 4) {
          cell.alignment = { vertical: 'middle', horizontal: 'left', wrapText: true }
        }
        if (colNumber === 7 || colNumber === 8) {
          cell.alignment.horizontal = 'right'
          cell.numFmt = '#,##0.00'
        }
        cell.border = {
          top: { style: 'thin' },
          left: { style: 'thin' },
          right: colNumber === 9 ? { style: 'medium' } : { style: 'thin' },
          bottom: { style: 'thin' }
        }
      })
    })

    const emptyRowsCount = Math.max(0, 8 - tableData.value.length)
    for (let i = 0; i < emptyRowsCount; i++) {
      const row = worksheet.addRow(['', '', '', '', '', '', '', '', ''])
      row.height = 25
      row.eachCell((cell, colNumber) => {
        cell.border = {
          top: { style: 'thin' },
          left: { style: 'thin' },
          right: colNumber === 9 ? { style: 'medium' } : { style: 'thin' },
          bottom: { style: 'thin' }
        }
      })
    }

    // 7. 合计金额行
    const totalRow = worksheet.addRow(['合计金额：', '', '', '', '', '', '', totalAmount.value, ''])
    worksheet.mergeCells(`A${totalRow.number}:G${totalRow.number}`)
    totalRow.height = 30
    for (let i = 1; i <= 9; i++) {
      const cell = totalRow.getCell(i)
      cell.font = { name: '宋体', size: 11, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'center' }
      if (i === 8) {
        cell.alignment.horizontal = 'right'
        cell.numFmt = '¥#,##0.00'
      }
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : (i === 8 || i === 9 ? { style: 'thin' } : undefined),
        right: i === 9 ? { style: 'medium' } : (i === 7 || i === 8 ? { style: 'thin' } : undefined),
        bottom: { style: 'thin' }
      }
    }

    // 8. 金额大写行
    const bigMoneyRow = worksheet.addRow([`金额大写：${digitToChinese(totalAmount.value)}` , '', '', '', '', '', '', '', ''])
    worksheet.mergeCells(`A${bigMoneyRow.number}:I${bigMoneyRow.number}`)
    bigMoneyRow.height = 30
    for (let i = 1; i <= 9; i++) {
      const cell = bigMoneyRow.getCell(i)
      cell.font = { name: '宋体', size: 11, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'left', indent: 1 }
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : undefined,
        right: i === 9 ? { style: 'medium' } : undefined,
        bottom: { style: 'thin' }
      }
    }

    // 9. 制表人与客户签字行
    const lastRow = worksheet.addRow(['制表人：', '', '', '', '客户确认签字（盖章）：', '', '', '', ''])
    worksheet.mergeCells(`A${lastRow.number}:D${lastRow.number}`)
    worksheet.mergeCells(`E${lastRow.number}:I${lastRow.number}`)
    lastRow.height = 40
    for (let i = 1; i <= 9; i++) {
      const cell = lastRow.getCell(i)
      cell.font = { name: '宋体', size: 11, bold: true }
      cell.alignment = { vertical: 'middle', horizontal: 'left', indent: 1 }
      cell.border = {
        top: { style: 'thin' },
        left: i === 1 ? { style: 'medium' } : (i === 5 ? { style: 'thin' } : undefined),
        right: i === 9 ? { style: 'medium' } : (i === 4 ? { style: 'thin' } : undefined),
        bottom: { style: 'medium' }
      }
    }

    worksheet.views = [{ state: 'frozen', ySplit: 5 }]
    worksheet.pageSetup.printTitlesRow = '5:5'

    const lastRow2 = worksheet.rowCount
    for (let rowNum = 1; rowNum <= lastRow2; rowNum++) {
      const cell = worksheet.getCell(`A${rowNum}`)
      const existingBorder = cell.border || {}
      cell.border = {
        ...existingBorder,
        left: { style: 'medium' }
      }
    }
    worksheet.pageSetup.printArea = `A1:I${lastRow2}`

    const buffer = await workbook.xlsx.writeBuffer()
    const fileName = `2型对账单_${queryForm.customerName}_${dayjs().format('YYYYMMDD')}.xlsx`
    saveAs(new Blob([buffer]), fileName)
    ElMessage.success('2型对账单导出成功')
  } catch (error: any) {
    console.error('2型对账单导出失败:', error)
    ElMessage.error('2型对账单导出失败')
  }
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
      const values = data.map(item => Number(item.amount))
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
  border-bottom: none;
  padding: 20px 24px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}
.statement-source-note {
  color: #475569;
  font-size: 14px;
  font-weight: 600;
  padding: 0 6px;
  line-height: 32px;
  white-space: nowrap;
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
/* 移除表格自带的顶部边框，因为它与 ui-info-row 的边框重叠可能导致颜色或宽度异常 */
.statement-table {
  border-top: none !important;
}
.statement-table :deep(.el-table__inner-wrapper::before) {
  display: none !important;
}
.statement-table :deep(.el-table__border-left-patch) {
  display: none !important;
}
.statement-table :deep(.el-scrollbar__bar) {
  z-index: 10;
}
/* 核心：统一所有边框颜色为 #333 */
.statement-table :deep(.el-table__row td),
.statement-table :deep(th.el-table__cell),
.statement-table :deep(.el-table__footer-wrapper tbody td) {
  border-color: #333 !important; 
  border-right: 1px solid #333 !important;
  border-bottom: 1px solid #333 !important;
}
/* 强制左侧边框 */
.statement-table :deep(.el-table__cell:first-child) {
  border-left: none !important; /* 已经有外层 statement-body-box 的边框了 */
}
/* 移除多余的阴影和伪类边框 */
.statement-table :deep(.el-table__inner-wrapper) {
  border-bottom: none !important;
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
  border-bottom: 1px solid #333; /* 加上底部边框，即客户名称下面的一条线 */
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
/* 去除斑马纹背景，改成纯白 */
.statement-table :deep(.el-table__body tr),
.statement-table :deep(.el-table__body td),
.statement-table :deep(.el-table__header th),
.statement-table :deep(.el-table__footer-wrapper tbody td) {
  background-color: #fff !important;
  font-family: 'SimSun', '宋体', serif !important; /* 强制表格内字体为宋体 */
  color: #000;
}
</style>
