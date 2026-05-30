<template>
  <div class="production-order-cost-report-container">
    <el-card class="report-card">
      <div class="page-header">
        <div>
          <div class="page-title">生产单成本核算</div>
          <div class="page-subtitle">按生产单汇总材料成本、工序产出、完工数量与预计毛利粗算</div>
        </div>
        <el-button plain type="success" :disabled="!overview.productionNo" @click="handleExport">
          <el-icon><Download /></el-icon>
          导出报表
        </el-button>
      </div>

      <div class="query-area">
        <el-form :inline="true">
          <el-form-item label="生产单号">
            <el-select
              v-model="productionOrderNo"
              filterable
              remote
              allow-create
              default-first-option
              reserve-keyword
              clearable
              placeholder="请选择或输入生产单号"
              style="width: 360px"
              :remote-method="fetchProductionOrderOptions"
              :loading="optionLoading"
            >
              <el-option
                v-for="item in productionOrderOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              />
            </el-select>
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
          type="warning"
          :closable="false"
          show-icon
          title="当前核算口径为：材料净领料成本 + 产品类型费率（人工/设备/制造费） + 完工数量/预计收入/预计毛利粗算。"
        />
      </div>

      <div class="summary-grid">
        <div v-for="card in overviewCards" :key="card.title" class="summary-card">
          <div class="summary-title">{{ card.title }}</div>
          <div class="summary-value">{{ card.value }}</div>
          <div class="summary-desc">{{ card.desc }}</div>
        </div>
      </div>

      <el-descriptions v-if="overview.productionNo" :column="4" border class="base-info-card">
        <el-descriptions-item label="生产单号">{{ overview.productionNo || '-' }}</el-descriptions-item>
        <el-descriptions-item label="订单号">{{ overview.orderNo || '-' }}</el-descriptions-item>
        <el-descriptions-item label="客户">{{ overview.customerName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="客户单号">{{ overview.customerOrderNo || '-' }}</el-descriptions-item>
        <el-descriptions-item label="产品名称">{{ overview.productName || '-' }}</el-descriptions-item>
        <el-descriptions-item label="规格">{{ overview.specification || '-' }}</el-descriptions-item>
        <el-descriptions-item label="产品类型">{{ getProductTypeName(overview.productType) }}</el-descriptions-item>
        <el-descriptions-item label="状态">{{ orderStatusLabel(overview.orderStatus) }}</el-descriptions-item>
        <el-descriptions-item label="交期">{{ overview.deliveryDate || '-' }}</el-descriptions-item>
        <el-descriptions-item label="计划日期">{{ overview.productionPlanDate || '-' }}</el-descriptions-item>
        <el-descriptions-item label="销售单价">{{ formatCurrency(overview.price) }}</el-descriptions-item>
        <el-descriptions-item label="良率">{{ formatPercent(overview.yieldRate) }}</el-descriptions-item>
        <el-descriptions-item label="单件人工费">{{ formatCurrency(overview.laborCostPerUnit) }}</el-descriptions-item>
        <el-descriptions-item label="单件设备费">{{ formatCurrency(overview.equipmentCostPerUnit) }}</el-descriptions-item>
        <el-descriptions-item label="单件制造费">{{ formatCurrency(overview.overheadCostPerUnit) }}</el-descriptions-item>
        <el-descriptions-item label="单件材料成本">{{ formatCurrency(overview.unitMaterialCost) }}</el-descriptions-item>
      </el-descriptions>

      <el-tabs v-model="activeTab" class="report-tabs">
        <el-tab-pane label="材料成本明细" name="material">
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

        <el-tab-pane label="工序产出汇总" name="process">
          <el-table
            v-loading="loading"
            :data="processSummary"
            border
            stripe
            style="width: 100%"
            :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
            :cell-style="{ textAlign: 'center' }"
          >
            <el-table-column type="index" label="序号" width="60" />
            <el-table-column prop="stepName" label="工序名称" min-width="140" />
            <el-table-column prop="planQuantity" label="计划数量" min-width="100" />
            <el-table-column prop="dispatchedQty" label="派工数量" min-width="100" />
            <el-table-column prop="reportedQty" label="报工数量" min-width="100" />
            <el-table-column prop="qualifiedQty" label="合格数量" min-width="100" />
            <el-table-column prop="reportedInQty" label="报工入库量" min-width="110" />
            <el-table-column prop="processInQty" label="工序入库量" min-width="110" />
            <el-table-column prop="reportRate" label="报工率" min-width="100">
              <template #default="{ row }">{{ formatPercent(row.reportRate) }}</template>
            </el-table-column>
            <el-table-column prop="qualifiedRate" label="合格率" min-width="100">
              <template #default="{ row }">{{ formatPercent(row.qualifiedRate) }}</template>
            </el-table-column>
            <el-table-column prop="completionRate" label="完工率" min-width="100">
              <template #default="{ row }">{{ formatPercent(row.completionRate) }}</template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
      </el-tabs>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Download, Refresh, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import * as XLSX from 'xlsx'

import { productionOrderList } from '@/api/production'
import { productionOrderCostReport } from '@/api/statistic'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

interface SelectOption {
  label: string
  value: string
}

interface OverviewData {
  orderNo: string
  productionNo: string
  customerName: string
  customerOrderNo: string
  customerMaterialNo: string
  productName: string
  specification: string
  productType: string
  orderStatus: string
  deliveryDate: string
  productionPlanDate: string
  orderQuantity: number
  planQuantity: number
  dispatchedQty: number
  reportedQty: number
  qualifiedQty: number
  stockInQty: number
  reportedStockInQty: number
  shippedQty: number
  price: number
  yieldRate: number
  materialOutboundQty: number
  materialReturnQty: number
  materialNetQty: number
  materialOutboundCost: number
  materialReturnCost: number
  materialNetCost: number
  laborCostPerUnit: number
  equipmentCostPerUnit: number
  overheadCostPerUnit: number
  laborCostTotal: number
  equipmentCostTotal: number
  overheadCostTotal: number
  otherCostTotal: number
  totalCost: number
  outputQtyBase: number
  unitMaterialCost: number
  unitTotalCost: number
  estimatedRevenue: number
  estimatedGrossProfit: number
  completionRate: number
  qualifiedRate: number
}

interface MaterialSummaryItem {
  materialCode: string
  materialName: string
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

interface ProcessSummaryItem {
  stepName: string
  planQuantity: number
  dispatchedQty: number
  reportedQty: number
  qualifiedQty: number
  reportedInQty: number
  processInQty: number
  reportRate: number
  qualifiedRate: number
  completionRate: number
}

const loading = ref(false)
const optionLoading = ref(false)
const activeTab = ref('material')
const productionOrderNo = ref('')
const productionOrderOptions = ref<SelectOption[]>([])
const productTypeDict = useDict('product_type')

const emptyOverview = (): OverviewData => ({
  orderNo: '',
  productionNo: '',
  customerName: '',
  customerOrderNo: '',
  customerMaterialNo: '',
  productName: '',
  specification: '',
  productType: '',
  orderStatus: '',
  deliveryDate: '',
  productionPlanDate: '',
  orderQuantity: 0,
  planQuantity: 0,
  dispatchedQty: 0,
  reportedQty: 0,
  qualifiedQty: 0,
  stockInQty: 0,
  reportedStockInQty: 0,
  shippedQty: 0,
  price: 0,
  yieldRate: 0,
  materialOutboundQty: 0,
  materialReturnQty: 0,
  materialNetQty: 0,
  materialOutboundCost: 0,
  materialReturnCost: 0,
  materialNetCost: 0,
  laborCostPerUnit: 0,
  equipmentCostPerUnit: 0,
  overheadCostPerUnit: 0,
  laborCostTotal: 0,
  equipmentCostTotal: 0,
  overheadCostTotal: 0,
  otherCostTotal: 0,
  totalCost: 0,
  outputQtyBase: 0,
  unitMaterialCost: 0,
  unitTotalCost: 0,
  estimatedRevenue: 0,
  estimatedGrossProfit: 0,
  completionRate: 0,
  qualifiedRate: 0
})

const overview = ref<OverviewData>(emptyOverview())
const materialSummary = ref<MaterialSummaryItem[]>([])
const processSummary = ref<ProcessSummaryItem[]>([])

const formatNumber = (value: number) => Number(value || 0).toFixed(2).replace(/\.00$/, '')
const formatCurrency = (value: number) => Number(value || 0).toFixed(2)
const formatPercent = (value: number) => `${Number(value || 0).toFixed(2)}%`
const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const orderStatusLabel = (value: string) => {
  const map: Record<string, string> = {
    pending: '待生产',
    in_production: '生产中',
    completed: '已完成'
  }
  return map[value] || value || '-'
}

const normalizeOverview = (raw: any): OverviewData => ({
  orderNo: raw.order_no || '',
  productionNo: raw.production_no || '',
  customerName: raw.customer_name || '',
  customerOrderNo: raw.customer_order_no || '',
  customerMaterialNo: raw.customer_material_no || '',
  productName: raw.product_name || '',
  specification: raw.specification || '',
  productType: raw.product_type || '',
  orderStatus: raw.order_status || '',
  deliveryDate: raw.delivery_date || '',
  productionPlanDate: raw.production_plan_date || '',
  orderQuantity: Number(raw.order_quantity) || 0,
  planQuantity: Number(raw.plan_quantity) || 0,
  dispatchedQty: Number(raw.dispatched_qty) || 0,
  reportedQty: Number(raw.reported_qty) || 0,
  qualifiedQty: Number(raw.qualified_qty) || 0,
  stockInQty: Number(raw.stock_in_qty) || 0,
  reportedStockInQty: Number(raw.reported_stock_in_qty) || 0,
  shippedQty: Number(raw.shipped_qty) || 0,
  price: Number(raw.price) || 0,
  yieldRate: Number(raw.yield_rate) || 0,
  materialOutboundQty: Number(raw.material_outbound_qty) || 0,
  materialReturnQty: Number(raw.material_return_qty) || 0,
  materialNetQty: Number(raw.material_net_qty) || 0,
  materialOutboundCost: Number(raw.material_outbound_cost) || 0,
  materialReturnCost: Number(raw.material_return_cost) || 0,
  materialNetCost: Number(raw.material_net_cost) || 0,
  laborCostPerUnit: Number(raw.labor_cost_per_unit) || 0,
  equipmentCostPerUnit: Number(raw.equipment_cost_per_unit) || 0,
  overheadCostPerUnit: Number(raw.overhead_cost_per_unit) || 0,
  laborCostTotal: Number(raw.labor_cost_total) || 0,
  equipmentCostTotal: Number(raw.equipment_cost_total) || 0,
  overheadCostTotal: Number(raw.overhead_cost_total) || 0,
  otherCostTotal: Number(raw.other_cost_total) || 0,
  totalCost: Number(raw.total_cost) || 0,
  outputQtyBase: Number(raw.output_qty_base) || 0,
  unitMaterialCost: Number(raw.unit_material_cost) || 0,
  unitTotalCost: Number(raw.unit_total_cost) || 0,
  estimatedRevenue: Number(raw.estimated_revenue) || 0,
  estimatedGrossProfit: Number(raw.estimated_gross_profit) || 0,
  completionRate: Number(raw.completion_rate) || 0,
  qualifiedRate: Number(raw.qualified_rate) || 0
})

const normalizeMaterialSummary = (items: any[]): MaterialSummaryItem[] =>
  (items || []).map(item => ({
    materialCode: item.material_code || '',
    materialName: item.material_name || '',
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

const normalizeProcessSummary = (items: any[]): ProcessSummaryItem[] =>
  (items || []).map(item => ({
    stepName: item.step_name || '',
    planQuantity: Number(item.plan_quantity) || 0,
    dispatchedQty: Number(item.dispatched_qty) || 0,
    reportedQty: Number(item.reported_qty) || 0,
    qualifiedQty: Number(item.qualified_qty) || 0,
    reportedInQty: Number(item.reported_in_qty) || 0,
    processInQty: Number(item.process_in_qty) || 0,
    reportRate: Number(item.report_rate) || 0,
    qualifiedRate: Number(item.qualified_rate) || 0,
    completionRate: Number(item.completion_rate) || 0
  }))

const overviewCards = computed(() => [
  {
    title: '净领料成本',
    value: formatCurrency(overview.value.materialNetCost),
    desc: `领料 ${formatCurrency(overview.value.materialOutboundCost)} / 退料 ${formatCurrency(overview.value.materialReturnCost)}`
  },
  {
    title: '人工设备制造费',
    value: formatCurrency(overview.value.otherCostTotal),
    desc: `人工 ${formatCurrency(overview.value.laborCostTotal)} / 设备 ${formatCurrency(overview.value.equipmentCostTotal)} / 制造 ${formatCurrency(overview.value.overheadCostTotal)}`
  },
  {
    title: '完工入库数量',
    value: String(overview.value.stockInQty || 0),
    desc: `报工合格 ${overview.value.qualifiedQty} / 已发货 ${overview.value.shippedQty}`
  },
  {
    title: '单件总成本',
    value: formatCurrency(overview.value.unitTotalCost),
    desc: `按产出基数 ${overview.value.outputQtyBase || 0} 计算`
  },
  {
    title: '预计收入',
    value: formatCurrency(overview.value.estimatedRevenue),
    desc: `销售单价 ${formatCurrency(overview.value.price)}`
  },
  {
    title: '预计毛利粗算',
    value: formatCurrency(overview.value.estimatedGrossProfit),
    desc: `总成本 ${formatCurrency(overview.value.totalCost)}`
  }
])

const fetchProductionOrderOptions = async (keyword = '') => {
  optionLoading.value = true
  try {
    const res = await productionOrderList({
      production_no: keyword,
      page_size: 50
    })
    if (res.code === 200) {
      productionOrderOptions.value = (res.data || []).map((item: any) => {
        const productionNo = item.production_no || item.productionNo || ''
        const productName = item.product_name || item.productName || ''
        const specification = item.specification || ''
        return {
          value: productionNo,
          label: specification ? `${productionNo} | ${productName} | ${specification}` : `${productionNo} | ${productName}`
        }
      })
    }
  } finally {
    optionLoading.value = false
  }
}

const fetchReport = async () => {
  if (!productionOrderNo.value.trim()) {
    ElMessage.warning('请选择或输入生产单号')
    return
  }

  loading.value = true
  try {
    const res = await productionOrderCostReport({
      production_order_no: productionOrderNo.value.trim()
    })
    if (res.code === 200) {
      const data = res.data || {}
      overview.value = normalizeOverview(data.overview || {})
      materialSummary.value = normalizeMaterialSummary(data.material_summary || [])
      processSummary.value = normalizeProcessSummary(data.process_summary || [])
    } else {
      ElMessage.error(res.message || '生产单成本核算查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.response?.data?.message || error.message || '生产单成本核算查询失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchReport()
}

const handleReset = () => {
  productionOrderNo.value = ''
  overview.value = emptyOverview()
  materialSummary.value = []
  processSummary.value = []
}

const handleExport = () => {
  const workbook = XLSX.utils.book_new()
  const overviewSheet = XLSX.utils.aoa_to_sheet([
    ['字段', '值'],
    ['生产单号', overview.value.productionNo],
    ['订单号', overview.value.orderNo],
    ['客户', overview.value.customerName],
    ['产品名称', overview.value.productName],
    ['规格', overview.value.specification],
    ['产品类型', getProductTypeName(overview.value.productType)],
    ['状态', orderStatusLabel(overview.value.orderStatus)],
    ['订单数量', overview.value.orderQuantity],
    ['计划数量', overview.value.planQuantity],
    ['派工数量', overview.value.dispatchedQty],
    ['报工数量', overview.value.reportedQty],
    ['合格数量', overview.value.qualifiedQty],
    ['完工入库数量', overview.value.stockInQty],
    ['已发货数量', overview.value.shippedQty],
    ['材料净领料成本', overview.value.materialNetCost],
    ['人工费合计', overview.value.laborCostTotal],
    ['设备费合计', overview.value.equipmentCostTotal],
    ['制造费合计', overview.value.overheadCostTotal],
    ['其他费用合计', overview.value.otherCostTotal],
    ['总成本', overview.value.totalCost],
    ['单件材料成本', overview.value.unitMaterialCost],
    ['单件总成本', overview.value.unitTotalCost],
    ['预计收入', overview.value.estimatedRevenue],
    ['预计毛利粗算', overview.value.estimatedGrossProfit]
  ])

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

  const processSheet = XLSX.utils.json_to_sheet(
    processSummary.value.map(item => ({
      工序名称: item.stepName,
      计划数量: item.planQuantity,
      派工数量: item.dispatchedQty,
      报工数量: item.reportedQty,
      合格数量: item.qualifiedQty,
      报工入库量: item.reportedInQty,
      工序入库量: item.processInQty,
      报工率: item.reportRate,
      合格率: item.qualifiedRate,
      完工率: item.completionRate
    }))
  )

  XLSX.utils.book_append_sheet(workbook, overviewSheet, '生产单概览')
  XLSX.utils.book_append_sheet(workbook, materialSheet, '材料成本明细')
  XLSX.utils.book_append_sheet(workbook, processSheet, '工序产出汇总')
  XLSX.writeFile(workbook, `生产单成本核算_${overview.value.productionNo || 'report'}.xlsx`)
}

onMounted(() => {
  fetchProductionOrderOptions('')
})
</script>

<style scoped>
.production-order-cost-report-container {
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
  font-size: 24px;
  line-height: 1.2;
  font-weight: 700;
  color: #303133;
}

.summary-desc {
  color: #606266;
  font-size: 12px;
}

.base-info-card {
  margin-bottom: 20px;
}

.report-tabs {
  margin-top: 8px;
}

@media (max-width: 768px) {
  .production-order-cost-report-container {
    padding: 12px;
  }

  .page-header {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
