<template>
  <div class="progress-board-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产进度看板</div>
        </div>
        <div class="header-right">
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <div class="search-bar mb-20">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="生产单号">
            <el-select
              v-model="searchForm.orderNo"
              placeholder="请选择或搜索生产单号"
              filterable
              allow-create
              default-first-option
              clearable
              style="width: 200px"
            >
              <el-option
                v-for="item in productionOrders"
                :key="item.production_no"
                :label="item.production_no + (item.product_name ? ` (${item.product_name})` : '')"
                :value="item.production_no"
              />
            </el-select>
          </el-form-item>
          <el-form-item label="工序">
            <el-input v-model="searchForm.processName" placeholder="请输入工序名称" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadData">查询</el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-row :gutter="20" class="summary-cards mb-20">
        <el-col :span="6">
          <el-card shadow="hover" class="summary-card">
            <div class="card-title">总计划数量</div>
            <div class="card-value">{{ summaryData.totalPlanQty }}</div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="summary-card">
            <div class="card-title">完工入库数量</div>
            <div class="card-value text-success">{{ summaryData.totalInboundQty }}</div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="summary-card">
            <div class="card-title">已报工数量</div>
            <div class="card-value text-primary">{{ summaryData.totalReportQty }}</div>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="summary-card">
            <div class="card-title">材料退库数量</div>
            <div class="card-value text-warning">{{ summaryData.totalMaterialReturnQty }}</div>
          </el-card>
        </el-col>
      </el-row>

      <el-table
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        v-loading="loading"
      >
        <el-table-column prop="order_no" label="生产单号" min-width="150" fixed />
        <el-table-column prop="process_name" label="工序" width="120" fixed />
        <el-table-column prop="plan_qty" label="计划数量" width="100" />
        <el-table-column prop="dispatched_qty" label="已派工" width="100" />
        <el-table-column prop="report_qty" label="报工数量" width="100" />
        <el-table-column prop="qualified_qty" label="合格数" width="100" />
        <el-table-column prop="inbound_qty" label="完工入库" width="100" />
        <el-table-column prop="material_return_qty" label="材料退库" width="100" />
        <el-table-column prop="qualified_rate" label="合格率" width="100">
          <template #default="scope">
            <span :class="scope.row.qualified_rate < 95 ? 'text-danger' : ''">
              {{ scope.row.qualified_rate }}%
            </span>
          </template>
        </el-table-column>
        <el-table-column label="完成率" width="160">
          <template #default="scope">
            <el-progress
              :percentage="scope.row.completion_rate"
              :status="scope.row.completion_rate === 100 ? 'success' : ''"
            />
          </template>
        </el-table-column>
        <el-table-column label="异常状态" min-width="220">
          <template #default="scope">
            <div class="exception-tags">
              <el-tag
                v-for="(tag, index) in scope.row.exception_tags"
                :key="index"
                :type="getExceptionTagType(tag)"
                size="small"
                class="mr-5 mb-5 cursor-pointer"
                @click="handleExceptionClick(tag)"
              >
                {{ tag }}
              </el-tag>
              <span v-if="!scope.row.exception_tags || scope.row.exception_tags.length === 0" class="text-gray">-</span>
            </div>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container mt-20" style="display: flex; justify-content: flex-end;">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getProgressBoard, getProductionMaterialReturnSummary } from '@/api/dispatchOrder'
import { productionOrderList } from '@/api/production'

const router = useRouter()

const searchForm = reactive({
  orderNo: '',
  processName: ''
})

const loading = ref(false)
const tableData = ref<any[]>([])
const productionOrders = ref<any[]>([])
const summaryData = reactive({
  totalPlanQty: 0,
  totalInboundQty: 0,
  totalReportQty: 0,
  totalMaterialReturnQty: 0,
  avgQualifiedRate: 0
})

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

onMounted(() => {
  fetchProductionOrders()
  loadData()
})

const fetchProductionOrders = async () => {
  try {
    const res = await productionOrderList({ page: 1, page_size: 1000 })
    if (res.code === 200) {
      productionOrders.value = res.data || []
    }
  } catch (error) {
    console.error('Failed to load production orders:', error)
  }
}

const buildMaterialReturnMap = (rows: any[]) => {
  const map: Record<string, number> = {}
  rows.forEach(item => {
    const productionOrderNo = String(item.productionOrderNo || item.production_order_no || '')
    if (!productionOrderNo) return
    map[productionOrderNo] = (map[productionOrderNo] || 0) + Number(item.returnQty || item.return_qty || 0)
  })
  return map
}

const loadData = async () => {
  loading.value = true
  try {
    const [progressRes, materialReturnRes] = await Promise.all([
      getProgressBoard({
        page: page.value,
        page_size: pageSize.value,
        order_no: searchForm.orderNo,
        process_name: searchForm.processName
      }),
      getProductionMaterialReturnSummary({
        page: 1,
        page_size: 5000,
        productionOrderNo: searchForm.orderNo || undefined,
        processName: searchForm.processName || undefined
      })
    ])

    const materialReturnMap = buildMaterialReturnMap(materialReturnRes?.data || [])

    if (progressRes.code === 200) {
      tableData.value = (progressRes.data || []).map((item: any) => ({
        ...item,
        material_return_qty: Number(materialReturnMap[item.order_no] || 0)
      }))
      total.value = progressRes.total || 0
      if (progressRes.summary) {
        summaryData.totalPlanQty = progressRes.summary.totalPlanQty || 0
        summaryData.totalInboundQty = progressRes.summary.totalInboundQty || 0
        summaryData.totalReportQty = progressRes.summary.totalReportQty || 0
        const qual = progressRes.summary.totalQualQty || 0
        const report = summaryData.totalReportQty
        summaryData.avgQualifiedRate = report > 0 ? Number(((qual / report) * 100).toFixed(2)) : 0
      } else {
        calculateSummary(tableData.value)
      }
      summaryData.totalMaterialReturnQty = Object.values(materialReturnMap).reduce((sum, qty) => sum + Number(qty || 0), 0)
    }
  } catch (error: any) {
    console.error('Failed to load progress board data:', error)
  } finally {
    loading.value = false
  }
}

const calculateSummary = (data: any[]) => {
  let plan = 0, inbound = 0, report = 0, qual = 0, materialReturn = 0
  data.forEach(item => {
    plan += item.plan_qty || 0
    inbound += item.inbound_qty || 0
    report += item.report_qty || 0
    qual += item.qualified_qty || 0
    materialReturn += item.material_return_qty || 0
  })
  summaryData.totalPlanQty = plan
  summaryData.totalInboundQty = inbound
  summaryData.totalReportQty = report
  summaryData.totalMaterialReturnQty = materialReturn
  summaryData.avgQualifiedRate = report > 0 ? Number(((qual / report) * 100).toFixed(2)) : 0
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  loadData()
}

const handleCurrentChange = (val: number) => {
  page.value = val
  loadData()
}

const getExceptionTagType = (tag: string) => {
  return tag === '已完成' ? 'success' : 'danger'
}

const handleExceptionClick = (tag: string) => {
  if (tag.includes('未派工')) {
    router.push({ name: 'TodayTask' })
  } else if (tag.includes('未入库')) {
    router.push({ name: 'DispatchInbound' })
  } else if (tag.includes('未报工')) {
    router.push({ name: 'ReportingOperation' })
  }
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-title {
  font-size: 18px;
  font-weight: bold;
}
.summary-card {
  text-align: center;
  padding: 10px 0;
}
.card-title {
  font-size: 14px;
  color: #606266;
  margin-bottom: 10px;
}
.card-value {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
}
.text-success {
  color: #67c23a;
}
.text-primary {
  color: #409eff;
}
.text-danger {
  color: #f56c6c;
}
.text-warning {
  color: #e6a23c;
}
.mb-20 {
  margin-bottom: 20px;
}
.mt-20 {
  margin-top: 20px;
}
.mr-5 {
  margin-right: 5px;
}
.mb-5 {
  margin-bottom: 5px;
}
.cursor-pointer {
  cursor: pointer;
}
.exception-tags {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
}
.text-gray {
  color: #909399;
}
</style>