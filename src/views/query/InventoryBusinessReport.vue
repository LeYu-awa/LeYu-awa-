<template>
  <div class="inventory-business-report-container">
    <el-card class="report-card">
      <div class="page-header">
        <div>
          <div class="page-title">库存统计报表</div>
          <div class="page-subtitle">按日期区间汇总产品出库、物料领料与金额数据，默认展示当月统计</div>
        </div>
        <div class="header-actions">
          <el-button plain type="success" @click="handleExport">
            <el-icon><Download /></el-icon>
            导出报表
          </el-button>
        </div>
      </div>

      <div class="query-area">
        <el-form :inline="true" :model="queryForm">
          <el-form-item label="统计区间">
            <el-date-picker
              v-model="queryForm.dateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
              style="width: 300px"
            />
          </el-form-item>
          <el-form-item label="客户">
            <el-input v-model="queryForm.customerCode" placeholder="客户编码或客户名称" clearable />
          </el-form-item>
          <el-form-item label="产品关键词">
            <el-input v-model="queryForm.productKeyword" placeholder="产品编码/名称/规格" clearable />
          </el-form-item>
          <el-form-item label="物料关键词">
            <el-input v-model="queryForm.materialKeyword" placeholder="物料编码/名称/规格" clearable />
          </el-form-item>
          <el-form-item label="生产单号">
            <el-input v-model="queryForm.productionOrderNo" placeholder="按生产单筛选领料" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :loading="loading" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
            <el-button @click="handleReset">
              <el-icon><Refresh /></el-icon>
              重置
            </el-button>
          </el-form-item>
        </el-form>
        <el-alert
          type="info"
          :closable="false"
          show-icon
          title="物料领用成本按来源入库单价优先，若缺失则回退物料默认单价；产品金额按产品出库单价汇总。"
        />
      </div>

      <div class="summary-grid">
        <div v-for="card in overviewCards" :key="card.title" class="summary-card">
          <div class="summary-title">{{ card.title }}</div>
          <div class="summary-value">{{ card.value }}</div>
          <div class="summary-desc">{{ card.desc }}</div>
        </div>
      </div>

      <el-tabs v-model="activeTab" class="report-tabs">
        <el-tab-pane label="产品出库汇总" name="product">
          <el-table
            v-loading="loading"
            :data="productSummary"
            border
            stripe
            style="width: 100%"
            :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
            :cell-style="{ textAlign: 'center' }"
          >
            <el-table-column type="index" label="序号" width="60" />
            <el-table-column prop="productCode" label="产品编码" min-width="130" />
            <el-table-column prop="materialName" label="产品名称" min-width="160" />
            <el-table-column prop="productType" label="产品类型" min-width="110">
              <template #default="{ row }">{{ getProductTypeName(row.productType) }}</template>
            </el-table-column>
            <el-table-column prop="specification" label="规格" min-width="140" />
            <el-table-column prop="unit" label="单位" width="80" />
            <el-table-column prop="customerDisplay" label="客户" min-width="140" />
            <el-table-column prop="outboundQty" label="出库数量" min-width="110">
              <template #default="{ row }">{{ formatNumber(row.outboundQty) }}</template>
            </el-table-column>
            <el-table-column prop="returnQty" label="退库数量" min-width="110">
              <template #default="{ row }">{{ formatNumber(row.returnQty) }}</template>
            </el-table-column>
            <el-table-column prop="netQty" label="净出库数量" min-width="120">
              <template #default="{ row }">{{ formatNumber(row.netQty) }}</template>
            </el-table-column>
            <el-table-column prop="avgPrice" label="平均单价" min-width="110">
              <template #default="{ row }">{{ formatCurrency(row.avgPrice) }}</template>
            </el-table-column>
            <el-table-column prop="outboundAmount" label="出库金额" min-width="120">
              <template #default="{ row }">{{ formatCurrency(row.outboundAmount) }}</template>
            </el-table-column>
            <el-table-column prop="returnAmount" label="退库金额" min-width="120">
              <template #default="{ row }">{{ formatCurrency(row.returnAmount) }}</template>
            </el-table-column>
            <el-table-column prop="netAmount" label="净金额" min-width="120">
              <template #default="{ row }">{{ formatCurrency(row.netAmount) }}</template>
            </el-table-column>
          </el-table>
        </el-tab-pane>

        <el-tab-pane label="物料领料汇总" name="material">
          <el-table
            v-loading="loading"
            :data="materialSummary"
            border
            stripe
            style="width: 100%"
            :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
            :cell-style="{ textAlign: 'center' }"
          >
            <el-table-column type="index" label="序号" width="60" />
            <el-table-column prop="materialCode" label="物料编码" min-width="130" />
            <el-table-column prop="materialName" label="材料名称" min-width="150" />
            <el-table-column prop="materialCategoryLabel" label="材料类型" min-width="110" />
            <el-table-column prop="productType" label="产品类型" min-width="110">
              <template #default="{ row }">{{ getProductTypeName(row.productType) }}</template>
            </el-table-column>
            <el-table-column prop="specification" label="规格" min-width="140" />
            <el-table-column prop="unit" label="单位" width="80" />
            <el-table-column prop="outboundQty" label="领料数量" min-width="110">
              <template #default="{ row }">{{ formatNumber(row.outboundQty) }}</template>
            </el-table-column>
            <el-table-column prop="returnQty" label="退料数量" min-width="110">
              <template #default="{ row }">{{ formatNumber(row.returnQty) }}</template>
            </el-table-column>
            <el-table-column prop="netQty" label="净领用数量" min-width="120">
              <template #default="{ row }">{{ formatNumber(row.netQty) }}</template>
            </el-table-column>
            <el-table-column prop="avgPrice" label="平均单价" min-width="110">
              <template #default="{ row }">{{ formatCurrency(row.avgPrice) }}</template>
            </el-table-column>
            <el-table-column prop="outboundAmount" label="领料金额" min-width="120">
              <template #default="{ row }">{{ formatCurrency(row.outboundAmount) }}</template>
            </el-table-column>
            <el-table-column prop="returnAmount" label="退料金额" min-width="120">
              <template #default="{ row }">{{ formatCurrency(row.returnAmount) }}</template>
            </el-table-column>
            <el-table-column prop="netAmount" label="净领料成本" min-width="130">
              <template #default="{ row }">{{ formatCurrency(row.netAmount) }}</template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Download, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import * as XLSX from 'xlsx'

import { inventoryBusinessReport } from '@/api/statistic'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

interface OverviewData {
  startDate: string
  endDate: string
  productItemCount: number
  productOutboundQty: number
  productReturnQty: number
  productNetQty: number
  productOutboundAmount: number
  productReturnAmount: number
  productNetAmount: number
  materialItemCount: number
  materialOutboundQty: number
  materialReturnQty: number
  materialNetQty: number
  materialOutboundAmount: number
  materialReturnAmount: number
  materialNetAmount: number
  combinedNetAmount: number
}

interface ProductSummaryItem {
  productCode: string
  materialName: string
  productType: string
  specification: string
  unit: string
  customerCode: string
  customer: string
  customerDisplay: string
  outboundQty: number
  returnQty: number
  netQty: number
  avgPrice: number
  outboundAmount: number
  returnAmount: number
  netAmount: number
}

interface MaterialSummaryItem {
  materialCode: string
  materialName: string
  materialCategory: string
  materialCategoryLabel: string
  productType: string
  specification: string
  unit: string
  outboundQty: number
  returnQty: number
  netQty: number
  avgPrice: number
  outboundAmount: number
  returnAmount: number
  netAmount: number
}

const currentMonthRange = (): [string, string] => [
  dayjs().startOf('month').format('YYYY-MM-DD'),
  dayjs().endOf('month').format('YYYY-MM-DD')
]

const queryForm = reactive({
  dateRange: currentMonthRange(),
  customerCode: '',
  productKeyword: '',
  materialKeyword: '',
  productionOrderNo: ''
})

const loading = ref(false)
const activeTab = ref('product')
const productTypeDict = useDict('product_type')
const overview = ref<OverviewData>({
  startDate: '',
  endDate: '',
  productItemCount: 0,
  productOutboundQty: 0,
  productReturnQty: 0,
  productNetQty: 0,
  productOutboundAmount: 0,
  productReturnAmount: 0,
  productNetAmount: 0,
  materialItemCount: 0,
  materialOutboundQty: 0,
  materialReturnQty: 0,
  materialNetQty: 0,
  materialOutboundAmount: 0,
  materialReturnAmount: 0,
  materialNetAmount: 0,
  combinedNetAmount: 0
})
const productSummary = ref<ProductSummaryItem[]>([])
const materialSummary = ref<MaterialSummaryItem[]>([])

const formatNumber = (value: number) => Number(value || 0).toFixed(2).replace(/\.00$/, '')
const formatCurrency = (value: number) => Number(value || 0).toFixed(2)
const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const buildParams = () => ({
  start_date: queryForm.dateRange?.[0] || '',
  end_date: queryForm.dateRange?.[1] || '',
  customer_code: queryForm.customerCode.trim(),
  product_keyword: queryForm.productKeyword.trim(),
  material_keyword: queryForm.materialKeyword.trim(),
  production_order_no: queryForm.productionOrderNo.trim()
})

const normalizeOverview = (raw: any): OverviewData => ({
  startDate: raw.start_date || '',
  endDate: raw.end_date || '',
  productItemCount: Number(raw.product_item_count) || 0,
  productOutboundQty: Number(raw.product_outbound_qty) || 0,
  productReturnQty: Number(raw.product_return_qty) || 0,
  productNetQty: Number(raw.product_net_qty) || 0,
  productOutboundAmount: Number(raw.product_outbound_amount) || 0,
  productReturnAmount: Number(raw.product_return_amount) || 0,
  productNetAmount: Number(raw.product_net_amount) || 0,
  materialItemCount: Number(raw.material_item_count) || 0,
  materialOutboundQty: Number(raw.material_outbound_qty) || 0,
  materialReturnQty: Number(raw.material_return_qty) || 0,
  materialNetQty: Number(raw.material_net_qty) || 0,
  materialOutboundAmount: Number(raw.material_outbound_amount) || 0,
  materialReturnAmount: Number(raw.material_return_amount) || 0,
  materialNetAmount: Number(raw.material_net_amount) || 0,
  combinedNetAmount: Number(raw.combined_net_amount) || 0
})

const normalizeProductSummary = (items: any[]): ProductSummaryItem[] =>
  (items || []).map(item => ({
    productCode: item.product_code || '',
    materialName: item.material_name || '',
    productType: item.product_type || '',
    specification: item.specification || '',
    unit: item.unit || '',
    customerCode: item.customer_code || '',
    customer: item.customer || '',
    customerDisplay: item.customer || item.customer_code || '',
    outboundQty: Number(item.outbound_qty) || 0,
    returnQty: Number(item.return_qty) || 0,
    netQty: Number(item.net_qty) || 0,
    avgPrice: Number(item.avg_price) || 0,
    outboundAmount: Number(item.outbound_amount) || 0,
    returnAmount: Number(item.return_amount) || 0,
    netAmount: Number(item.net_amount) || 0
  }))

const normalizeMaterialSummary = (items: any[]): MaterialSummaryItem[] =>
  (items || []).map(item => ({
    materialCode: item.material_code || '',
    materialName: item.material_name || '',
    materialCategory: item.material_category || '',
    materialCategoryLabel: item.material_category_label || item.material_category || '',
    productType: item.product_type || '',
    specification: item.specification || '',
    unit: item.unit || '',
    outboundQty: Number(item.outbound_qty) || 0,
    returnQty: Number(item.return_qty) || 0,
    netQty: Number(item.net_qty) || 0,
    avgPrice: Number(item.avg_price) || 0,
    outboundAmount: Number(item.outbound_amount) || 0,
    returnAmount: Number(item.return_amount) || 0,
    netAmount: Number(item.net_amount) || 0
  }))

const fetchReport = async () => {
  loading.value = true
  try {
    const res = await inventoryBusinessReport(buildParams())
    if (res.code === 200) {
      const data = res.data || {}
      overview.value = normalizeOverview(data.overview || {})
      productSummary.value = normalizeProductSummary(data.product_summary || [])
      materialSummary.value = normalizeMaterialSummary(data.material_summary || [])
    } else {
      ElMessage.error(res.message || '统计查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || error.message || '统计查询失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  if (!queryForm.dateRange?.[0] || !queryForm.dateRange?.[1]) {
    ElMessage.warning('请选择统计区间')
    return
  }
  fetchReport()
}

const handleReset = () => {
  queryForm.dateRange = currentMonthRange()
  queryForm.customerCode = ''
  queryForm.productKeyword = ''
  queryForm.materialKeyword = ''
  queryForm.productionOrderNo = ''
  fetchReport()
}

const overviewCards = computed(() => [
  {
    title: '产品净出库数量',
    value: formatNumber(overview.value.productNetQty),
    desc: `出库 ${formatNumber(overview.value.productOutboundQty)} / 退库 ${formatNumber(overview.value.productReturnQty)}`
  },
  {
    title: '产品净出库金额',
    value: formatCurrency(overview.value.productNetAmount),
    desc: `覆盖 ${overview.value.productItemCount} 个产品项`
  },
  {
    title: '物料净领用数量',
    value: formatNumber(overview.value.materialNetQty),
    desc: `领料 ${formatNumber(overview.value.materialOutboundQty)} / 退料 ${formatNumber(overview.value.materialReturnQty)}`
  },
  {
    title: '物料净领料成本',
    value: formatCurrency(overview.value.materialNetAmount),
    desc: `覆盖 ${overview.value.materialItemCount} 个物料项`
  },
  {
    title: '产品出库总金额',
    value: formatCurrency(overview.value.productOutboundAmount),
    desc: `${overview.value.startDate || '-'} 至 ${overview.value.endDate || '-'}`
  },
  {
    title: '业务净金额合计',
    value: formatCurrency(overview.value.combinedNetAmount),
    desc: '产品出库净额 + 物料净领料成本'
  }
])

const handleExport = () => {
  const workbook = XLSX.utils.book_new()

  const overviewSheet = XLSX.utils.aoa_to_sheet([
    ['统计项', '值'],
    ['统计区间', `${overview.value.startDate || ''} 至 ${overview.value.endDate || ''}`],
    ['产品项数', overview.value.productItemCount],
    ['产品出库数量', overview.value.productOutboundQty],
    ['产品退库数量', overview.value.productReturnQty],
    ['产品净出库数量', overview.value.productNetQty],
    ['产品出库金额', overview.value.productOutboundAmount],
    ['产品退库金额', overview.value.productReturnAmount],
    ['产品净出库金额', overview.value.productNetAmount],
    ['物料项数', overview.value.materialItemCount],
    ['物料领料数量', overview.value.materialOutboundQty],
    ['物料退料数量', overview.value.materialReturnQty],
    ['物料净领用数量', overview.value.materialNetQty],
    ['物料领料金额', overview.value.materialOutboundAmount],
    ['物料退料金额', overview.value.materialReturnAmount],
    ['物料净领料成本', overview.value.materialNetAmount],
    ['业务净金额合计', overview.value.combinedNetAmount]
  ])

  const productSheet = XLSX.utils.json_to_sheet(
    productSummary.value.map(item => ({
      产品编码: item.productCode,
      产品名称: item.materialName,
      产品类型: getProductTypeName(item.productType),
      规格: item.specification,
      单位: item.unit,
      客户: item.customerDisplay,
      出库数量: item.outboundQty,
      退库数量: item.returnQty,
      净出库数量: item.netQty,
      平均单价: item.avgPrice,
      出库金额: item.outboundAmount,
      退库金额: item.returnAmount,
      净金额: item.netAmount
    }))
  )

  const materialSheet = XLSX.utils.json_to_sheet(
    materialSummary.value.map(item => ({
      物料编码: item.materialCode,
      材料名称: item.materialName,
      材料类型: item.materialCategoryLabel,
      产品类型: getProductTypeName(item.productType),
      规格: item.specification,
      单位: item.unit,
      领料数量: item.outboundQty,
      退料数量: item.returnQty,
      净领用数量: item.netQty,
      平均单价: item.avgPrice,
      领料金额: item.outboundAmount,
      退料金额: item.returnAmount,
      净领料成本: item.netAmount
    }))
  )

  XLSX.utils.book_append_sheet(workbook, overviewSheet, '汇总概览')
  XLSX.utils.book_append_sheet(workbook, productSheet, '产品出库汇总')
  XLSX.utils.book_append_sheet(workbook, materialSheet, '物料领料汇总')
  XLSX.writeFile(workbook, `库存统计报表_${dayjs().format('YYYYMMDD_HHmmss')}.xlsx`)
}

onMounted(() => {
  fetchReport()
})
</script>

<style scoped>
.inventory-business-report-container {
  padding: 20px;
}

.report-card {
  min-height: calc(100vh - 120px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 20px;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #303133;
}

.page-subtitle {
  margin-top: 8px;
  color: #909399;
  font-size: 13px;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.query-area {
  margin-bottom: 20px;
  padding: 20px;
  border-radius: 12px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  border: 1px solid rgba(80, 121, 158, 0.08);
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.summary-card {
  padding: 18px 20px;
  border-radius: 12px;
  background: #fff;
  border: 1px solid #ebeef5;
  box-shadow: 0 6px 18px rgba(31, 45, 61, 0.04);
}

.summary-title {
  color: #909399;
  font-size: 13px;
}

.summary-value {
  margin: 10px 0 6px;
  font-size: 28px;
  line-height: 1;
  font-weight: 700;
  color: #303133;
}

.summary-desc {
  color: #606266;
  font-size: 12px;
}

.report-tabs {
  margin-top: 8px;
}

@media (max-width: 768px) {
  .inventory-business-report-container {
    padding: 12px;
  }

  .page-header {
    flex-direction: column;
    align-items: stretch;
  }

  .header-actions {
    justify-content: flex-start;
  }
}
</style>
