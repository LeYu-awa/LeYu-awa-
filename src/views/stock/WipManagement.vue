<template>
  <div class="wip-page">
    <el-card class="panel-card page-header-card">
      <div class="page-header">
        <div>
          <div class="page-title">半成品库位库存</div>
          <div class="page-desc">按库位、产品类型、产品、规格汇总当前库存，批次信息保留在明细中追溯。</div>
        </div>
        <div class="header-actions">
          <el-button type="primary" @click="activeTab = 'locationStock'">库位库存</el-button>
          <el-button type="success" @click="openInboundDialog">半成品入库</el-button>
          <el-button @click="openStocktakeDialog">盘点调整</el-button>
        </div>
      </div>

      <div class="summary-grid compact">
        <div class="summary-card">
          <div class="summary-label">半成品总量</div>
          <div class="summary-value">{{ dashboard.summary.total || 0 }}</div>
        </div>
        <div class="summary-card">
          <div class="summary-label">待加工</div>
          <div class="summary-value">{{ dashboard.summary.pending || 0 }}</div>
        </div>
        <div class="summary-card">
          <div class="summary-label">加工中</div>
          <div class="summary-value">{{ dashboard.summary.processing || 0 }}</div>
        </div>
        <div class="summary-card">
          <div class="summary-label">待成品入库</div>
          <div class="summary-value">{{ dashboard.summary.pending_stock_in || 0 }}</div>
        </div>
        <div class="summary-card danger">
          <div class="summary-label">不良品</div>
          <div class="summary-value">{{ dashboard.summary.defective || 0 }}</div>
        </div>
      </div>
    </el-card>

    <el-card class="panel-card">
      <el-form :model="overviewFilters" inline class="search-form">
        <el-form-item label="产品名称">
          <el-input v-model="overviewFilters.productName" clearable placeholder="如 BF33 / 石英" />
        </el-form-item>
        <el-form-item label="产品类型">
          <el-input v-model="overviewFilters.productType" clearable placeholder="按类型筛选" />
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
      <el-tab-pane label="库位库存" name="locationStock">
        <el-table v-loading="loading.locationStock" :data="locationStockList" border stripe>
          <el-table-column prop="workshop_location" label="库位" min-width="150" fixed="left" />
          <el-table-column prop="product_type" label="产品类型" min-width="110" />
          <el-table-column prop="product_name" label="产品名称" min-width="130" />
          <el-table-column prop="specification" label="规格" min-width="140" />
          <el-table-column prop="width_spec" label="宽度" width="90" />
          <el-table-column prop="thickness_spec" label="厚度" width="90" />
          <el-table-column prop="current_process" label="工序" min-width="110" />
          <el-table-column prop="storage_state" label="状态" min-width="120">
            <template #default="{ row }">
              <el-tag :type="storageTagType(row.storage_state)">{{ row.storage_state || '-' }}</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="total_quantity" label="库存数量" width="120" sortable />
          <el-table-column prop="batch_count" label="批次数" width="90" />
          <el-table-column prop="unit" label="单位" width="80" />
          <el-table-column label="操作" width="240" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openTraceFromStock(row)">轨迹</el-button>
              <el-button link type="primary" @click="openBatchesByStock(row)">批次明细</el-button>
              <el-button link type="warning" @click="openOutboundFromStock(row)">出库</el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-pagination
          class="pagination"
          v-model:current-page="locationStockPagination.page"
          v-model:page-size="locationStockPagination.pageSize"
          :page-sizes="[15, 30, 50, 100]"
          :total="locationStockPagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @size-change="handleLocationStockPageSizeChange"
          @current-change="fetchLocationStocks"
        />
      </el-tab-pane>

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
          <el-table-column label="操作" width="280" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openTraceByBatch(row.batch_no)">轨迹</el-button>
              <el-button link type="success" @click="openInboundDialog(row)">入库</el-button>
              <el-button link type="warning" @click="openOutboundDialog(row)">出库</el-button>
              <el-button link type="info" @click="openStocktakeDialog(row)">盘点</el-button>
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
          <el-table-column prop="stocktake_date" label="盘点时间" min-width="170">
            <template #default="{ row }">{{ formatTime(row.stocktake_date) }}</template>
          </el-table-column>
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
          <el-select v-model="traceBatchNo" filterable clearable placeholder="请选择批次号" style="width: 320px" @change="handleTraceBatchChange">
            <el-option v-for="item in inboundSourceRows()" :key="item.batch_no" :label="`${item.batch_no} / ${item.current_process} / ${item.quantity}`" :value="item.batch_no" />
          </el-select>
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
        <el-form-item label="批次号"><el-select v-model="stocktakeForm.batchNo" filterable clearable placeholder="请选择批次号" style="width:100%"><el-option v-for="item in inboundSourceRows()" :key="item.batch_no" :label="`${item.batch_no} / ${item.current_process} / ${item.quantity}`" :value="item.batch_no" /></el-select></el-form-item>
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
  wipLocationStocks,
  wipOutboundCreate,
  wipOutboundList,
  wipOverview,
  wipStocktakeCreate,
  wipStocktakeList,
  wipTraceList,
  extractPaginated,
} from '@/api/wip'

const route = useRoute()
const activeTab = ref('locationStock')
const inboundDialogVisible = ref(false)
const outboundDialogVisible = ref(false)
const stocktakeDialogVisible = ref(false)
const traceBatchNo = ref('')

const loading = reactive({
  locationStock: false,
  overview: false,
  inbound: false,
  outbound: false,
  stocktake: false,
  trace: false,
  dashboard: false,
})

const overviewFilters = reactive({
  productName: '',
  productType: '',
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
const locationStockPagination = createPagination()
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



const locationStockList = ref<any[]>([])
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
    productType: item.product_type || '',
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
    const data = res.data || {}
    dashboard.summary = data.summary || {}
    dashboard.board = Array.isArray(data.board) ? data.board : []
  } finally {
    loading.dashboard = false
  }
}

const fetchLocationStocks = async () => {
  loading.locationStock = true
  try {
    const res = await wipLocationStocks({
      ...buildFilters(),
      page: locationStockPagination.page,
      pageSize: locationStockPagination.pageSize,
    })
    const result = extractPaginated(res)
    locationStockList.value = result.data
    locationStockPagination.total = result.total
  } finally {
    loading.locationStock = false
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
    traceList.value = []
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

const handleTraceBatchChange = async () => {
  await fetchTrace()
}

const refreshAll = async () => {
  await Promise.all([fetchDashboard(), fetchLocationStocks(), fetchOverview(), fetchInboundList(), fetchOutboundList(), fetchStocktakeList()])
}

const resetPage = (pagination: { page: number }) => {
  pagination.page = 1
}

const resetAllPages = () => {
  boardPagination.page = 1
  ;[locationStockPagination, overviewPagination, inboundPagination, outboundPagination, stocktakePagination].forEach(resetPage)
}

const searchAll = async () => {
  resetAllPages()
  await refreshAll()
}

const handleLocationStockPageSizeChange = async () => {
  resetPage(locationStockPagination)
  await fetchLocationStocks()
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
    productType: '',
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

const applyStockFilters = (item: any) => {
  overviewFilters.productName = item.product_name || ''
  overviewFilters.productType = item.product_type || ''
  overviewFilters.specification = item.specification || ''
  overviewFilters.currentProcess = item.current_process || ''
  overviewFilters.workshopLocation = item.workshop_location || ''
  overviewFilters.storageState = item.storage_state || ''
  overviewFilters.batchNo = ''
  overviewFilters.dispatchNo = ''
}

const openBatchesByStock = async (item: any) => {
  applyStockFilters(item)
  overviewPagination.page = 1
  activeTab.value = 'overview'
  await fetchOverview()
}

const openTraceByBatch = async (batchNo?: string) => {
  if (!batchNo) {
    ElMessage.warning('未找到批次号')
    return
  }
  traceBatchNo.value = batchNo
  activeTab.value = 'trace'
  await fetchTrace()
}

const openTraceFromStock = async (item: any) => {
  applyStockFilters(item)
  overviewPagination.page = 1
  await fetchOverview()
  const batches = inboundSourceRows()
  if (batches.length === 0) {
    ElMessage.warning('当前库位下没有可追踪批次')
    return
  }
  if (batches.length === 1) {
    await openTraceByBatch(batches[0]?.batch_no)
    return
  }
  activeTab.value = 'overview'
  ElMessage.info('当前库位有多个批次，请在库存明细中点击对应批次的轨迹')
}

const openOutboundFromStock = async (item: any) => {
  applyStockFilters(item)
  overviewPagination.page = 1
  await fetchOverview()
  openOutboundDialog(overviewList.value[0])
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

const openStocktakeDialog = (item?: any) => {
  resetStocktakeForm()
  if (item?.batch_no) {
    stocktakeForm.batchNo = item.batch_no
    stocktakeForm.actualQuantity = Number(item.quantity) || 0
  }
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
  const batchNo = stocktakeForm.batchNo || ''
  await wipStocktakeCreate({ ...stocktakeForm, stocktakeDate: dayjs().format('YYYY-MM-DD HH:mm:ss') })
  ElMessage.success('盘点成功')
  stocktakeDialogVisible.value = false
  overviewFilters.batchNo = batchNo
  traceBatchNo.value = batchNo
  stocktakePagination.page = 1
  overviewPagination.page = 1
  activeTab.value = 'stocktake'
  await Promise.all([fetchStocktakeList(), fetchLocationStocks(), fetchOverview(), fetchTrace()])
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

.page-header-card {
  background: #fff;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.header-actions {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.page-title {
  font-size: 26px;
  font-weight: 800;
  color: #122033;
  letter-spacing: -0.02em;
}

.page-desc {
  margin-top: 8px;
  color: #5b6b7b;
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 12px;
}

.summary-card {
  padding: 14px 16px;
  border-radius: 8px;
  color: #1f2937;
  background: #f8fafc;
  border: 1px solid #e5e7eb;
}

.summary-card.danger {
  background: #fff7f7;
  border-color: #fecaca;
}

.summary-label {
  font-size: 13px;
  color: #64748b;
}

.summary-value {
  font-size: 30px;
  font-weight: 800;
  margin-top: 10px;
  color: #0f172a;
}

.summary-hint {
  margin-top: 6px;
  color: #64748b;
  font-size: 12px;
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

.workbench-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 300px;
  gap: 18px;
}

.workbench-main,
.workbench-side {
  min-width: 0;
}

.section-heading {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  margin-bottom: 14px;
}

.section-title {
  font-size: 20px;
  font-weight: 800;
  color: #102033;
}

.section-desc {
  margin-top: 4px;
  color: #64748b;
}

.batch-list {
  display: grid;
  gap: 14px;
  min-height: 160px;
}

.batch-card {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 260px;
  gap: 18px;
  padding: 18px;
  border-radius: 18px;
  background: #fff;
  border: 1px solid #e2e8f0;
  box-shadow: 0 14px 30px rgba(15, 23, 42, 0.06);
  border-left: 6px solid #2563eb;
}

.batch-card--success {
  border-left-color: #16a34a;
  background: linear-gradient(90deg, #f0fdf4 0%, #ffffff 36%);
}

.batch-card--danger {
  border-left-color: #dc2626;
  background: linear-gradient(90deg, #fef2f2 0%, #ffffff 36%);
}

.batch-card--processing {
  border-left-color: #d97706;
  background: linear-gradient(90deg, #fffbeb 0%, #ffffff 36%);
}

.batch-title-row {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-start;
}

.batch-name {
  font-size: 18px;
  font-weight: 800;
  color: #0f172a;
}

.batch-spec {
  margin-top: 6px;
  color: #64748b;
  word-break: break-all;
}

.batch-qty {
  text-align: right;
  color: #64748b;
}

.batch-qty strong {
  display: block;
  font-size: 30px;
  line-height: 1;
  color: #0f172a;
}

.status-route {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 34px minmax(0, 1fr);
  align-items: stretch;
  gap: 12px;
  margin-top: 18px;
}

.route-node {
  padding: 14px;
  border-radius: 14px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
}

.route-node.is-current {
  background: #eff6ff;
  border-color: #bfdbfe;
}

.route-node span,
.route-node em {
  display: block;
  color: #64748b;
  font-style: normal;
  font-size: 12px;
}

.route-node strong {
  display: block;
  margin: 6px 0;
  color: #102033;
  font-size: 17px;
}

.route-line {
  display: grid;
  place-items: center;
  color: #2563eb;
  font-size: 22px;
  font-weight: 800;
}

.batch-side {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 12px;
  padding-left: 18px;
  border-left: 1px dashed #cbd5e1;
}

.action-tip {
  color: #475569;
  line-height: 1.6;
}

.batch-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: auto;
}

.workbench-side {
  display: grid;
  gap: 14px;
  align-content: start;
}

.side-card,
.side-help {
  padding: 18px;
  border-radius: 18px;
  background: #fff;
  border: 1px solid #e2e8f0;
  box-shadow: 0 14px 30px rgba(15, 23, 42, 0.05);
}

.side-card.urgent {
  background: #f0fdf4;
  border-color: #bbf7d0;
}

.side-label {
  color: #64748b;
  font-size: 12px;
  font-weight: 700;
}

.side-title {
  margin-top: 8px;
  font-size: 18px;
  font-weight: 800;
  color: #102033;
}

.side-number {
  margin-top: 10px;
  font-size: 36px;
  font-weight: 900;
  color: #16a34a;
}

.side-number.danger {
  color: #dc2626;
}

.side-desc {
  color: #475569;
  line-height: 1.6;
}

.side-help {
  display: grid;
  gap: 8px;
  color: #334155;
  background: #f8fafc;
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

@media (max-width: 1180px) {
  .workbench-layout,
  .batch-card {
    grid-template-columns: 1fr;
  }

  .batch-side {
    padding-left: 0;
    padding-top: 14px;
    border-left: none;
    border-top: 1px dashed #cbd5e1;
  }
}

@media (max-width: 760px) {
  .wip-page {
    padding: 12px;
  }

  .flow-guide,
  .section-heading,
  .batch-title-row {
    align-items: flex-start;
    flex-direction: column;
  }

  .status-route {
    grid-template-columns: 1fr;
  }

  .route-line {
    transform: rotate(90deg);
  }
}
</style>
