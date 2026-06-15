<template>
  <div class="wip-page">
    <el-card class="panel-card hero-card">
      <template #header>
        <div class="hero-header">
          <div>
            <div class="page-title">半成品（WIP）流转看板</div>
            <div class="page-desc">按规格、工序、库位、状态查看 BF33 / 石英等半成品在车间的真实位置与流转阶段</div>
          </div>
          <div class="hero-actions">
            <el-button type="success" @click="openInboundDialog">半成品入库</el-button>
            <el-button type="warning" @click="openOutboundDialog">半成品出库</el-button>
            <el-button type="info" @click="openStocktakeDialog">盘点调整</el-button>
          </div>
        </div>
      </template>

      <div class="summary-grid">
        <div class="summary-card blue">
          <div class="summary-label">WIP总量</div>
          <div class="summary-value">{{ dashboard.summary.total || 0 }}</div>
        </div>
        <div class="summary-card orange">
          <div class="summary-label">待加工</div>
          <div class="summary-value">{{ dashboard.summary.pending || 0 }}</div>
        </div>
        <div class="summary-card gold">
          <div class="summary-label">加工中</div>
          <div class="summary-value">{{ dashboard.summary.processing || 0 }}</div>
        </div>
        <div class="summary-card green">
          <div class="summary-label">待入库成品</div>
          <div class="summary-value">{{ dashboard.summary.pending_stock_in || 0 }}</div>
        </div>
        <div class="summary-card purple">
          <div class="summary-label">线上暂存</div>
          <div class="summary-value">{{ dashboard.summary.line_side || 0 }}</div>
        </div>
        <div class="summary-card red">
          <div class="summary-label">不良品</div>
          <div class="summary-value">{{ dashboard.summary.defective || 0 }}</div>
        </div>
      </div>

      <div class="process-strip">
        <div class="process-item">
          <span>切割片</span>
          <strong>{{ dashboard.summary.cutting || 0 }}</strong>
        </div>
        <div class="process-item">
          <span>研磨片</span>
          <strong>{{ dashboard.summary.grinding || 0 }}</strong>
        </div>
        <div class="process-item">
          <span>抛光片</span>
          <strong>{{ dashboard.summary.polishing || 0 }}</strong>
        </div>
      </div>

    </el-card>

    <el-card class="panel-card">
      <el-form :model="overviewFilters" inline class="search-form">
        <el-form-item label="产品名称">
          <el-input v-model="overviewFilters.productName" clearable placeholder="如 BF33 / 石英" />
        </el-form-item>
        <el-form-item label="规格">
          <el-input v-model="overviewFilters.specification" clearable placeholder="如 85*0.25" />
        </el-form-item>
        <el-form-item label="工序">
          <el-select v-model="overviewFilters.currentProcess" clearable placeholder="全部工序" style="width: 180px">
            <el-option label="切割片" value="切割片" />
            <el-option label="研磨片" value="研磨片" />
            <el-option label="抛光片" value="抛光片" />
            <el-option label="成品待入库" value="成品待入库" />
          </el-select>
        </el-form-item>
        <el-form-item label="库位">
          <el-input v-model="overviewFilters.workshopLocation" clearable placeholder="如 研磨片前暂存区" />
        </el-form-item>
        <el-form-item label="派工单号">
          <el-input v-model="overviewFilters.dispatchNo" clearable placeholder="按派工单筛选" />
        </el-form-item>
        <el-form-item label="批次号">
          <el-input v-model="overviewFilters.batchNo" clearable placeholder="按批次号筛选" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="overviewFilters.storageState" clearable placeholder="全部状态" style="width: 180px">
            <el-option label="待加工" value="待加工" />
            <el-option label="加工中" value="加工中" />
            <el-option label="已完工待转运" value="已完工待转运" />
            <el-option label="线上暂存" value="线上暂存" />
            <el-option label="不良品" value="不良品" />
            <el-option label="待成品入库" value="待成品入库" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="searchAll">查询</el-button>
          <el-button @click="resetFilters">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-tabs v-model="activeTab" class="tabs-panel">
      <el-tab-pane label="工序看板" name="board">
        <div class="board-grid">
          <el-card
            v-for="item in pagedBoard"
            :key="`${item.productName}-${item.specification}-${item.currentProcess}-${item.workshopLocation}-${item.storageState}`"
            shadow="hover"
            class="board-card"
            @click="handleBoardClick(item)"
          >
            <div class="board-top">
              <div>
                <div class="board-title">{{ item.productName }}</div>
                <div class="board-spec">{{ item.specification }} / 宽度 {{ item.widthSpec }}</div>
              </div>
              <el-tag :type="storageTagType(item.storageState)">{{ item.storageState }}</el-tag>
            </div>
            <div class="board-main-number">{{ item.totalQuantity }}</div>
            <div class="board-row">当前工序：{{ item.currentProcess }}</div>
            <div class="board-row">工序库位：{{ item.workshopLocation }}</div>
            <div class="board-row">批次数：{{ item.batchCount }}</div>
            <div class="board-bottom">
              <span>待加工 {{ item.pendingQty }}</span>
              <span>加工中 {{ item.processingQty }}</span>
              <span>已完成 {{ item.completedQty }}</span>
            </div>
          </el-card>
        </div>
        <el-pagination
          class="pagination"
          v-model:current-page="boardPagination.page"
          v-model:page-size="boardPagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="dashboard.board.length"
          layout="total, sizes, prev, pager, next, jumper"
          background
        />
      </el-tab-pane>

      <el-tab-pane label="库存明细" name="overview">
        <el-table v-loading="loading.overview" :data="overviewList" border stripe>
          <el-table-column prop="product_name" label="产品名称" min-width="120" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="width_spec" label="宽度" width="90" />
          <el-table-column prop="thickness_spec" label="厚度" width="90" />
          <el-table-column prop="batch_no" label="批次号" min-width="180" />
          <el-table-column prop="current_process" label="当前工序" min-width="120" />
          <el-table-column prop="next_process" label="下一工序" min-width="120" />
          <el-table-column prop="workshop_location" label="工序库位" min-width="150" />
          <el-table-column prop="storage_state" label="存放状态" min-width="120">
            <template #default="{ row }">
              <el-tag :type="storageTagType(row.storage_state)">{{ row.storage_state }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="quantity" label="数量" width="100" />
          <el-table-column prop="dispatch_no" label="派工单" min-width="140" />
          <el-table-column prop="operator_name" label="操作人" min-width="100" />
          <el-table-column label="操作" width="150" fixed="right">
            <template #default="{ row }">
              <el-button link type="success" @click="openInboundDialog(row)">入库</el-button>
              <el-button link type="warning" @click="openOutboundDialog(row)">出库</el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-pagination
          class="pagination"
          v-model:current-page="overviewPagination.page"
          v-model:page-size="overviewPagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="overviewPagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @size-change="handleOverviewPageSizeChange"
          @current-change="fetchOverview"
        />
      </el-tab-pane>

      <el-tab-pane label="入库记录" name="inbound">
        <el-table v-loading="loading.inbound" :data="inboundList" border stripe>
          <el-table-column prop="inbound_no" label="入库单号" min-width="140" />
          <el-table-column prop="product_name" label="产品名称" min-width="120" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="current_process" label="工序" min-width="120" />
          <el-table-column prop="workshop_location" label="入库库位" min-width="140" />
          <el-table-column prop="storage_state" label="状态" min-width="120" />
          <el-table-column prop="quantity" label="数量" width="100" />
          <el-table-column prop="operator_name" label="操作人" min-width="100" />
        </el-table>
        <el-pagination
          class="pagination"
          v-model:current-page="inboundPagination.page"
          v-model:page-size="inboundPagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="inboundPagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @size-change="handleInboundPageSizeChange"
          @current-change="fetchInboundList"
        />
      </el-tab-pane>

      <el-tab-pane label="出库记录" name="outbound">
        <el-table v-loading="loading.outbound" :data="outboundList" border stripe>
          <el-table-column prop="outbound_no" label="出库单号" min-width="140" />
          <el-table-column prop="product_name" label="产品名称" min-width="120" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="current_process" label="当前工序" min-width="120" />
          <el-table-column prop="target_process" label="去向工序" min-width="120" />
          <el-table-column prop="target_location" label="去向库位" min-width="140" />
          <el-table-column prop="quantity" label="数量" width="100" />
          <el-table-column prop="operator_name" label="操作人" min-width="100" />
        </el-table>
        <el-pagination
          class="pagination"
          v-model:current-page="outboundPagination.page"
          v-model:page-size="outboundPagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="outboundPagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @size-change="handleOutboundPageSizeChange"
          @current-change="fetchOutboundList"
        />
      </el-tab-pane>

      <el-tab-pane label="盘点记录" name="stocktake">
        <el-table v-loading="loading.stocktake" :data="stocktakeList" border stripe>
          <el-table-column prop="stocktake_no" label="盘点单号" min-width="140" />
          <el-table-column prop="batch_no" label="批次号" min-width="180" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="workshop_location" label="工序库位" min-width="140" />
          <el-table-column prop="book_quantity" label="账面数量" width="100" />
          <el-table-column prop="actual_quantity" label="实际数量" width="100" />
          <el-table-column prop="diff_quantity" label="差异" width="100" />
        </el-table>
        <el-pagination
          class="pagination"
          v-model:current-page="stocktakePagination.page"
          v-model:page-size="stocktakePagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="stocktakePagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @size-change="handleStocktakePageSizeChange"
          @current-change="fetchStocktakeList"
        />
      </el-tab-pane>

      <el-tab-pane label="流转轨迹" name="trace">
        <div class="trace-search">
          <el-input v-model="traceBatchNo" placeholder="请输入批次号" clearable style="max-width: 280px" />
          <el-button type="primary" @click="fetchTrace">查询轨迹</el-button>
        </div>
        <el-timeline>
          <el-timeline-item v-for="item in traceList" :key="item.id" :timestamp="formatTime(item.operate_at)">
            <div class="trace-item">
              <div class="trace-title">{{ item.trace_type }} / 单号：{{ item.biz_no }}</div>
              <div>{{ item.from_process || '-' }}（{{ item.from_location || '-' }}） → {{ item.to_process || '-' }}（{{ item.to_location || '-' }}）</div>
              <div>数量变化：{{ item.change_qty }}，结存：{{ item.balance_qty }}</div>
              <div>操作人：{{ item.operator_name || '-' }}</div>
            </div>
          </el-timeline-item>
        </el-timeline>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="inboundDialogVisible" title="半成品入库" width="720px">
      <el-form :model="inboundForm" label-width="110px">
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="选择库存"><el-select v-model="inboundSelectedBatchNo" filterable clearable placeholder="选库存后自动带出工序" style="width:100%" @change="handleInboundBatchChange"><el-option v-for="item in inboundSourceRows()" :key="item.batch_no" :label="`${item.batch_no} / ${item.current_process} / ${item.quantity}`" :value="item.batch_no" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="产品名称"><el-input v-model="inboundForm.productName" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="规格"><el-input v-model="inboundForm.specification" placeholder="如 85*0.25" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="当前工序"><el-select v-model="inboundForm.currentProcess" style="width:100%" @change="handleInboundProcessChange"><el-option label="切割片" value="切割片" /><el-option label="研磨片" value="研磨片" /><el-option label="抛光片" value="抛光片" /><el-option label="成品待入库" value="成品待入库" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="下一工序"><el-input v-model="inboundForm.nextProcess" readonly /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="工序库位"><el-input v-model="inboundForm.workshopLocation" placeholder="如 研磨片前暂存区" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="存放状态"><el-select v-model="inboundForm.storageState" style="width:100%"><el-option label="待加工" value="待加工" /><el-option label="加工中" value="加工中" /><el-option label="已完工待转运" value="已完工待转运" /><el-option label="线上暂存" value="线上暂存" /><el-option label="不良品" value="不良品" /><el-option label="待成品入库" value="待成品入库" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="数量"><el-input-number v-model="inboundForm.quantity" :min="0" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="派工单"><el-input v-model="inboundForm.dispatchNo" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="操作人"><el-input v-model="inboundForm.operatorName" /></el-form-item></el-col>
          <el-col :span="24"><el-form-item label="备注"><el-input v-model="inboundForm.remark" type="textarea" :rows="3" /></el-form-item></el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="inboundDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitInbound">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="outboundDialogVisible" title="半成品出库" width="720px">
      <el-form :model="outboundForm" label-width="110px">
        <el-row :gutter="16">
          <el-col :span="12"><el-form-item label="批次号"><el-select v-model="outboundForm.batchNo" filterable clearable placeholder="选批次后自动带出工序" style="width:100%" @change="handleOutboundBatchChange"><el-option v-for="item in inboundSourceRows()" :key="item.batch_no" :label="`${item.batch_no} / ${item.current_process} / ${item.quantity}`" :value="item.batch_no" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="出库类型"><el-select v-model="outboundForm.outboundType" style="width:100%" @change="handleOutboundTypeChange"><el-option label="转下道工序" value="transfer_next" /><el-option label="生产退库" value="production_return" /><el-option label="报废" value="scrap" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="目标工序"><el-input v-model="outboundForm.targetProcess" readonly /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="目标库位"><el-input v-model="outboundForm.targetLocation" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="状态"><el-select v-model="outboundForm.status" style="width:100%"><el-option label="待加工" value="pending" /><el-option label="加工中" value="processing" /><el-option label="已完成" value="completed" /></el-select></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="数量"><el-input-number v-model="outboundForm.quantity" :min="0" style="width:100%" /></el-form-item></el-col>
          <el-col :span="12"><el-form-item label="操作人"><el-input v-model="outboundForm.operatorName" /></el-form-item></el-col>
          <el-col :span="24"><el-form-item label="备注"><el-input v-model="outboundForm.remark" type="textarea" :rows="3" /></el-form-item></el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="outboundDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitOutbound">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="stocktakeDialogVisible" title="半成品盘点" width="560px">
      <el-form :model="stocktakeForm" label-width="110px">
        <el-form-item label="批次号"><el-input v-model="stocktakeForm.batchNo" /></el-form-item>
        <el-form-item label="实际数量"><el-input-number v-model="stocktakeForm.actualQuantity" :min="0" style="width:100%" /></el-form-item>
        <el-form-item label="操作人"><el-input v-model="stocktakeForm.operatorName" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="stocktakeForm.remark" type="textarea" :rows="3" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="stocktakeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitStocktake">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'
import { useRoute } from 'vue-router'
import {
  wipDashboard,
  wipInboundCreate,
  wipInboundList,
  wipOutboundCreate,
  wipOutboundList,
  wipOverview,
  wipStocktakeCreate,
  wipStocktakeList,
  wipTraceList,
  extractPaginated,
} from '@/api/wip'

const route = useRoute()
const activeTab = ref('board')
const inboundDialogVisible = ref(false)
const outboundDialogVisible = ref(false)
const stocktakeDialogVisible = ref(false)
const traceBatchNo = ref('')

const loading = reactive({
  overview: false,
  inbound: false,
  outbound: false,
  stocktake: false,
  trace: false,
  dashboard: false,
})

const overviewFilters = reactive({
  productName: '',
  specification: '',
  currentProcess: '',
  workshopLocation: '',
  storageState: '',
  dispatchNo: '',
  batchNo: '',
})

const createPagination = () => reactive({
  page: 1,
  pageSize: 15,
  total: 0,
})

const boardPagination = reactive({ page: 1, pageSize: 15 })
const overviewPagination = createPagination()
const inboundPagination = createPagination()
const outboundPagination = createPagination()
const stocktakePagination = createPagination()

const dashboard = reactive<any>({
  summary: {},
  board: [],
})

const pagedBoard = computed(() => {
  const start = (boardPagination.page - 1) * boardPagination.pageSize
  return dashboard.board.slice(start, start + boardPagination.pageSize)
})

const overviewList = ref<any[]>([])
const inboundList = ref<any[]>([])
const outboundList = ref<any[]>([])
const stocktakeList = ref<any[]>([])
const traceList = ref<any[]>([])
const inboundSelectedBatchNo = ref('')

const processOptions = ['切割片', '研磨片', '抛光片', '成品待入库']

const inboundSourceRows = () => overviewList.value.filter((item) => Number(item.quantity) > 0)

const findInventoryByBatchNo = (batchNo: string) => overviewList.value.find((item) => item.batch_no === batchNo)

const inferNextProcess = (process?: string) => {
  const index = processOptions.indexOf(process || '')
  return index >= 0 && index < processOptions.length - 1 ? processOptions[index + 1] ?? '' : ''
}

const defaultLocation = (process?: string, status = 'pending') => {
  if (!process) return '车间待处理区'
  if (status === 'completed') return `${process}后暂存区`
  if (process.includes('成品')) return '成品待入库区'
  if (process.includes('不良')) return '不良品区'
  return `${process}前暂存区`
}

const defaultStorageState = (process?: string, status = 'pending') => {
  if (process?.includes('成品')) return '待成品入库'
  if (status === 'completed') return '已完工待转运'
  if (status === 'processing') return '加工中'
  return '待加工'
}

const fillInboundFromInventory = (item: any) => {
  if (!item) return
  const currentProcess = item.current_process || ''
  const nextProcess = item.next_process || inferNextProcess(currentProcess)
  Object.assign(inboundForm, {
    batchNo: '',
    productionOrderNo: item.production_order_no || '',
    dispatchNo: item.dispatch_no || '',
    productCode: item.product_code || '',
    productName: item.product_name || '',
    specification: item.specification || '',
    widthSpec: item.width_spec || '',
    thicknessSpec: item.thickness_spec || '',
    currentProcess: nextProcess || currentProcess,
    nextProcess: inferNextProcess(nextProcess),
    storageState: defaultStorageState(nextProcess || currentProcess),
    quantity: Number(item.quantity) || 0,
    workshopLocation: defaultLocation(nextProcess || currentProcess),
    locationDetail: item.location_detail || '',
    unit: item.unit || 'PCS',
  })
}

const fillOutboundFromInventory = (item: any) => {
  if (!item) return
  outboundForm.batchNo = item.batch_no || ''
  outboundForm.productionOrderNo = item.production_order_no || ''
  outboundForm.dispatchNo = item.dispatch_no || ''
  outboundForm.quantity = Number(item.quantity) || 0
  applyOutboundTarget(item)
}

const applyOutboundTarget = (item = findInventoryByBatchNo(outboundForm.batchNo)) => {
  if (!item) return
  if (outboundForm.outboundType === 'production_return') {
    outboundForm.targetProcess = item.current_process || ''
    outboundForm.targetLocation = '半成品仓库'
    outboundForm.status = 'completed'
    return
  }
  if (outboundForm.outboundType === 'scrap') {
    outboundForm.targetProcess = '报废'
    outboundForm.targetLocation = '不良品区'
    outboundForm.status = 'completed'
    return
  }
  const targetProcess = inferNextProcess(item.current_process) || item.next_process || '成品待入库'
  outboundForm.targetProcess = targetProcess
  outboundForm.targetLocation = defaultLocation(targetProcess, 'pending')
  outboundForm.status = 'processing'
}

const inboundForm = reactive({
  batchNo: '',
  productionOrderNo: '',
  dispatchNo: '',
  inboundType: '上道工序产出',
  sourceType: 'process',
  sourceNo: '',
  productCode: '',
  productName: '',
  specification: '',
  widthSpec: '',
  thicknessSpec: '',
  currentProcess: '切割片',
  nextProcess: '研磨片',
  storageState: '待加工',
  quantity: 0,
  workshopLocation: '',
  locationDetail: '',
  operatorName: '',
  remark: '',
  unit: 'PCS',
})

const outboundForm = reactive({
  batchNo: '',
  productionOrderNo: '',
  dispatchNo: '',
  outboundType: 'transfer_next',
  targetProcess: '',
  targetType: 'process',
  targetNo: '',
  targetLocation: '',
  status: 'processing',
  quantity: 0,
  operatorName: '',
  remark: '',
})

const stocktakeForm = reactive({
  batchNo: '',
  actualQuantity: 0,
  operatorName: '',
  remark: '',
})

const buildFilters = () => ({ ...overviewFilters })

const fetchDashboard = async () => {
  loading.dashboard = true
  try {
    const res = await wipDashboard(buildFilters())
    Object.assign(dashboard, res.data || { summary: {}, board: [] })
  } finally {
    loading.dashboard = false
  }
}

const fetchOverview = async () => {
  loading.overview = true
  try {
    const res = await wipOverview({
      ...buildFilters(),
      page: overviewPagination.page,
      pageSize: overviewPagination.pageSize,
    })
    const result = extractPaginated(res)
    overviewList.value = result.data
    overviewPagination.total = result.total
  } finally {
    loading.overview = false
  }
}

const fetchInboundList = async () => {
  loading.inbound = true
  try {
    const res = await wipInboundList({
      productName: overviewFilters.productName,
      specification: overviewFilters.specification,
      currentProcess: overviewFilters.currentProcess,
      batchNo: overviewFilters.batchNo,
      page: inboundPagination.page,
      pageSize: inboundPagination.pageSize,
    })
    const result = extractPaginated(res)
    inboundList.value = result.data
    inboundPagination.total = result.total
  } finally {
    loading.inbound = false
  }
}

const fetchOutboundList = async () => {
  loading.outbound = true
  try {
    const res = await wipOutboundList({
      productName: overviewFilters.productName,
      specification: overviewFilters.specification,
      currentProcess: overviewFilters.currentProcess,
      batchNo: overviewFilters.batchNo,
      page: outboundPagination.page,
      pageSize: outboundPagination.pageSize,
    })
    const result = extractPaginated(res)
    outboundList.value = result.data
    outboundPagination.total = result.total
  } finally {
    loading.outbound = false
  }
}

const fetchStocktakeList = async () => {
  loading.stocktake = true
  try {
    const res = await wipStocktakeList({
      specification: overviewFilters.specification,
      batchNo: overviewFilters.batchNo,
      page: stocktakePagination.page,
      pageSize: stocktakePagination.pageSize,
    })
    const result = extractPaginated(res)
    stocktakeList.value = result.data
    stocktakePagination.total = result.total
  } finally {
    loading.stocktake = false
  }
}

const fetchTrace = async () => {
  if (!traceBatchNo.value) {
    ElMessage.warning('请输入批次号')
    return
  }
  loading.trace = true
  try {
    const res = await wipTraceList(traceBatchNo.value)
    traceList.value = res.data || []
  } finally {
    loading.trace = false
  }
}

const refreshAll = async () => {
  await Promise.all([fetchDashboard(), fetchOverview(), fetchInboundList(), fetchOutboundList(), fetchStocktakeList()])
}

const resetPage = (pagination: { page: number }) => {
  pagination.page = 1
}

const resetAllPages = () => {
  boardPagination.page = 1
  ;[overviewPagination, inboundPagination, outboundPagination, stocktakePagination].forEach(resetPage)
}

const searchAll = async () => {
  resetAllPages()
  await refreshAll()
}

const handleOverviewPageSizeChange = async () => {
  resetPage(overviewPagination)
  await fetchOverview()
}

const handleInboundPageSizeChange = async () => {
  resetPage(inboundPagination)
  await fetchInboundList()
}

const handleOutboundPageSizeChange = async () => {
  resetPage(outboundPagination)
  await fetchOutboundList()
}

const handleStocktakePageSizeChange = async () => {
  resetPage(stocktakePagination)
  await fetchStocktakeList()
}

const resetFilters = async () => {
  Object.assign(overviewFilters, {
    productName: '',
    specification: '',
    currentProcess: '',
    workshopLocation: '',
    storageState: '',
    dispatchNo: '',
    batchNo: '',
  })
  await searchAll()
}

const resetInboundForm = () => {
  Object.assign(inboundForm, {
    batchNo: '',
    productionOrderNo: '',
    dispatchNo: '',
    inboundType: '上道工序产出',
    sourceType: 'process',
    sourceNo: '',
    productCode: '',
    productName: '',
    specification: '',
    widthSpec: '',
    thicknessSpec: '',
    currentProcess: '切割片',
    nextProcess: '研磨片',
    storageState: '待加工',
    quantity: 0,
    workshopLocation: '',
    locationDetail: '',
    operatorName: '',
    remark: '',
    unit: 'PCS',
  })
}

const resetOutboundForm = () => {
  Object.assign(outboundForm, {
    batchNo: '',
    productionOrderNo: '',
    dispatchNo: '',
    outboundType: 'transfer_next',
    targetProcess: '',
    targetType: 'process',
    targetNo: '',
    targetLocation: '',
    status: 'processing',
    quantity: 0,
    operatorName: '',
    remark: '',
  })
}

const resetStocktakeForm = () => {
  Object.assign(stocktakeForm, {
    batchNo: '',
    actualQuantity: 0,
    operatorName: '',
    remark: '',
  })
}

const openInboundDialog = (item?: any) => {
  resetInboundForm()
  const source = item || inboundSourceRows()[0]
  inboundSelectedBatchNo.value = ''
  if (source) {
    inboundSelectedBatchNo.value = source.batch_no || ''
    fillInboundFromInventory(source)
  }
  inboundDialogVisible.value = true
}

const openOutboundDialog = (item?: any) => {
  resetOutboundForm()
  const source = item || inboundSourceRows()[0]
  if (source) {
    fillOutboundFromInventory(source)
  }
  outboundDialogVisible.value = true
}

const openStocktakeDialog = () => {
  resetStocktakeForm()
  stocktakeDialogVisible.value = true
}

const handleInboundBatchChange = (batchNo: string) => {
  const item = findInventoryByBatchNo(batchNo)
  if (item) {
    fillInboundFromInventory(item)
  }
}

const handleInboundProcessChange = (process: string) => {
  inboundForm.nextProcess = inferNextProcess(process)
  inboundForm.workshopLocation = defaultLocation(process)
  inboundForm.storageState = defaultStorageState(process)
}

const handleOutboundBatchChange = (batchNo: string) => {
  const item = findInventoryByBatchNo(batchNo)
  if (item) {
    fillOutboundFromInventory(item)
  }
}

const handleOutboundTypeChange = () => {
  applyOutboundTarget()
}

const submitInbound = async () => {
  await wipInboundCreate({ ...inboundForm, inboundDate: dayjs().format('YYYY-MM-DD') })
  ElMessage.success('半成品入库成功')
  inboundDialogVisible.value = false
  activeTab.value = 'inbound'
  await refreshAll()
}

const submitOutbound = async () => {
  await wipOutboundCreate({ ...outboundForm, outboundDate: dayjs().format('YYYY-MM-DD') })
  ElMessage.success('半成品出库成功')
  outboundDialogVisible.value = false
  activeTab.value = 'outbound'
  await refreshAll()
}

const submitStocktake = async () => {
  await wipStocktakeCreate({ ...stocktakeForm, stocktakeDate: dayjs().format('YYYY-MM-DD') })
  ElMessage.success('盘点成功')
  stocktakeDialogVisible.value = false
  await refreshAll()
}

const handleBoardClick = (item: any) => {
  activeTab.value = 'overview'
  overviewFilters.productName = item.productName || ''
  overviewFilters.specification = item.specification || ''
  overviewFilters.currentProcess = item.currentProcess || ''
  overviewFilters.workshopLocation = item.workshopLocation || ''
  overviewFilters.storageState = item.storageState || ''
  overviewPagination.page = 1
  fetchOverview()
}

const storageTagType = (state?: string) => {
  switch (state) {
    case '待成品入库':
      return 'success'
    case '线上暂存':
      return 'warning'
    case '不良品':
      return 'danger'
    case '加工中':
      return 'primary'
    default:
      return 'info'
  }
}

const formatTime = (value?: string) => {
  if (!value) return '-'
  return dayjs(value).format('YYYY-MM-DD HH:mm:ss')
}

onMounted(() => {
  const dispatchNo = typeof route.query.dispatchNo === 'string' ? route.query.dispatchNo : ''
  if (dispatchNo) {
    overviewFilters.dispatchNo = dispatchNo
  }
  refreshAll()
})
</script>

<style scoped>
.wip-page {
  padding: 20px;
  background: #f5f7fb;
  min-height: 100%;
}

.panel-card {
  border: none;
  border-radius: 16px;
  margin-bottom: 16px;
}

.hero-card {
  background: linear-gradient(135deg, #ffffff 0%, #eef4ff 100%);
}

.hero-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #1f2d3d;
}

.page-desc {
  margin-top: 8px;
  color: #5b6b7b;
}

.hero-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 14px;
  margin-bottom: 16px;
}

.summary-card {
  padding: 18px;
  border-radius: 14px;
  color: #1f2937;
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
  border: 1px solid #e5e7eb;
  box-shadow: 0 8px 20px rgba(15, 23, 42, 0.06);
}

.summary-card.blue,
.summary-card.orange,
.summary-card.gold,
.summary-card.green,
.summary-card.purple,
.summary-card.red {
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
}

.summary-label {
  font-size: 13px;
  color: #64748b;
}

.summary-value {
  font-size: 30px;
  font-weight: 700;
  margin-top: 10px;
  color: #0f172a;
}

.process-strip {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}

.process-item {
  background: #fff;
  border-radius: 12px;
  padding: 14px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  color: #334155;
}

.process-item strong {
  font-size: 22px;
  color: #111827;
}

.search-form {
  margin-bottom: 0;
}

.tabs-panel {
  margin-top: 6px;
}

.pagination {
  margin-top: 16px;
  justify-content: flex-end;
}

.board-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 16px;
}

.board-card {
  cursor: pointer;
  border-radius: 16px;
}

.board-top {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  align-items: flex-start;
}

.board-title {
  font-size: 18px;
  font-weight: 700;
  color: #1f2937;
}

.board-spec {
  margin-top: 6px;
  color: #6b7280;
}

.board-main-number {
  font-size: 34px;
  font-weight: 700;
  color: #2563eb;
  margin: 18px 0 12px;
}

.board-row {
  color: #475569;
  line-height: 1.9;
}

.board-bottom {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 14px;
  padding-top: 12px;
  border-top: 1px solid #e5e7eb;
  color: #64748b;
  font-size: 13px;
}

.trace-search {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
}

.trace-item {
  line-height: 1.9;
}

.trace-title {
  font-weight: 700;
  color: #1f2937;
}
</style>
