﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿﻿<template>
  <div class="today-dispatch-container">
    <el-card shadow="never" v-loading="loading">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">
            今日任务/车间工作台
            <el-tag type="success" effect="plain" class="page-title-tag">
              {{ selectedDateDisplay }}
            </el-tag>
          </div>
        </div>
        <div class="header-right">
          <el-date-picker
            v-model="selectedDate"
            type="date"
            placeholder="选择日期"
            value-format="YYYY-MM-DD"
            style="width: 160px"
            @change="handleDateChange"
          />
          <el-button link type="primary" @click="refresh" class="refresh-btn">
            刷新
          </el-button>
        </div>
      </div>

      <!-- 今日统计指标 (取代原车间看板) -->
      <el-row :gutter="20" class="mb-20">
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日计划投入</div>
              <div class="metric-value">{{ stats.total }}</div>
              <div class="metric-sub-label">待派工: {{ pendingCount }} | 进行中: {{ inProgressCount }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日已入库</div>
              <div class="metric-value success">{{ stats.completed }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">今日剩余</div>
              <div class="metric-value warning">{{ stats.remaining }}</div>
            </div>
          </div>
        </el-col>
        <el-col :span="6">
          <div class="metric-card">
            <div class="metric-content">
              <div class="metric-label">缺料任务数</div>
              <div class="metric-value danger">{{ materialMissingCount }}</div>
            </div>
          </div>
        </el-col>
      </el-row>

      <div class="section-spacer"></div>

      <!-- 筛选 Tab -->
      <div class="filter-tabs mb-20">
        <el-tabs v-model="activeTab" @tab-change="handleTabChange">
          <el-tab-pane label="待料" name="material_missing" />
        <el-tab-pane label="待派工" name="pending" />
        <el-tab-pane label="生产中" name="in_progress" />
        <el-tab-pane label="部分完成" name="partial" />
        <el-tab-pane label="已完成" name="done" />
        </el-tabs>
      </div>

      <el-alert
        v-if="totalTasks === 0"
        type="info"
        show-icon
        :closable="false"
        title="今日暂无符合条件的任务。"
        style="margin-bottom: 16px"
      />

      <div class="dispatch-hint mb-10" v-if="activeTab === 'pending' || activeTab === 'material_missing' || activeTab === 'partial' || activeTab === 'in_progress'">
        <el-icon><InfoFilled /></el-icon>
        <span v-if="activeTab === 'material_missing'" class="hint-text">待料任务请先做 <b>物料检查</b> 查看缺什么，再去 <b>生产领料</b> 或联系仓库备料；物料齐后再转回待派工。</span>
        <span v-else-if="activeTab === 'pending'" class="hint-text">派工前先确认物料是否到齐；派工后先去 <b>生产领料</b>，再开始生产。</span>
        <span v-else-if="activeTab === 'partial'" class="hint-text">当前任务已派工但未全部完成，请根据现场情况继续做 <b>生产登记</b>、<b>完工入库</b>、<b>结余处理</b>，或把完好剩料转去 <b>材料退库</b>。</span>
        <span v-else class="hint-text">当前任务正在生产中；做完一部分后先去 <b>生产登记</b>，需要留线/转废料/回仓时可做 <b>结余处理</b>，完工产品再去 <b>确认入库</b>，完好剩料回仓请走 <b>材料退库</b>。</span>
      </div>

      <div class="flow-tip-bar mb-20">
        <span class="flow-step is-active">1. 今日任务</span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">2. 派工</span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">3. 备料/领料</span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">4. 生产登记</span>
        <span class="flow-arrow">→</span>
        <span class="flow-step">5. 产品入库</span>
        <span class="flow-arrow">→</span>
        <span class="flow-step is-warning">6. 剩料退仓</span>
      </div>

      <!-- 任务列表 -->
      <div v-for="orderNo in orderGroups" :key="orderNo" class="group-section" :class="{ 'is-highlighted': highlightedTaskId && (groupedData[orderNo] || []).some(item => item.taskId === highlightedTaskId) }">
        <div class="group-header" @click="toggleGroup(orderNo)">
          <el-icon class="toggle-icon" :class="{ 'is-collapsed': collapsedGroups.includes(orderNo) }">
            <CaretBottom />
          </el-icon>
          <span class="group-name">订单：{{ orderNo }}</span>
          <span class="product-info ml-20" v-if="groupedData[orderNo]?.[0]">
            产品：{{ groupedData[orderNo][0].productName }} ({{ groupedData[orderNo][0].productSpec }})
          </span>
          <div class="group-header-actions" @click.stop>
            <el-button size="small" type="primary" plain @click="openReDispatchDialog(orderNo)">再派工</el-button>
            <el-tag v-if="(groupedData[orderNo] || []).length > 0" size="small" type="success">
              {{ (groupedData[orderNo] || []).length }} 条任务
            </el-tag>
          </div>
        </div>

        <el-collapse-transition>
          <div v-show="!collapsedGroups.includes(orderNo)">
            <el-table
              :data="groupedData[orderNo] || []"
              border
              stripe
              style="width: 100%"
              class="dispatch-table"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
              :row-class-name="tableRowClassName"
              row-key="taskId"
            >
              <el-table-column label="定位" width="70">
                <template #default="scope">
                  <el-tag v-if="scope.row.taskId === highlightedTaskId" type="danger" effect="dark">当前</el-tag>
                  <span v-else class="muted-text">-</span>
                </template>
              </el-table-column>
              <el-table-column prop="processName" label="工序" min-width="120" />
              <el-table-column prop="plannedShift" label="计划班次" width="110" />
              <el-table-column prop="machineName" label="计划机台" width="130">
                <template #default="scope">
                  <span>{{ resolveMachineName(scope.row.machineName) }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="planQuantity" label="计划数量" width="100" />
              <el-table-column prop="dispatchedQuantity" label="累计已派工" width="100" />
              <el-table-column prop="reworkDispatchQuantity" label="结余待续做" width="100" />
              <el-table-column prop="remainingDispatchQuantity" label="本次可派工" width="100" />
              <el-table-column prop="wipAvailableQty" label="前道半成品" width="110" />
              <el-table-column prop="pendingMaterialQty" label="原料待派" width="100" />
              <el-table-column prop="reportedQty" label="已生产登记" width="100" />
              <el-table-column prop="goodQuantity" label="合格" width="80" />
              <el-table-column prop="inboundQty" label="已入库" width="90" />
              <el-table-column label="当前卡点" min-width="130">
                <template #default="scope">
                  <el-tag :type="scope.row.stageType" effect="plain">{{ scope.row.stageText }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column label="材料处理进度" min-width="180">
                <template #default="scope">
                  <div class="material-progress-cell">
                    <el-tag :type="scope.row.materialProgressType || 'info'" effect="plain">{{ scope.row.materialProgressText || '未检查' }}</el-tag>
                    <el-tag v-if="getMaterialWaitBadge(scope.row)" :type="getMaterialWaitBadge(scope.row)?.type || 'info'" effect="light" size="small">
                      {{ getMaterialWaitBadge(scope.row)?.text }}
                    </el-tag>
                  </div>
                </template>
              </el-table-column>
              <el-table-column label="下一步去向" min-width="260">
                <template #default="scope">
                  <div class="next-step-cell">
                    <span class="next-step-text">{{ getNextActionText(scope.row) }}</span>
                    <div v-if="scope.row.dispatchStatus === 'material_missing' && latestMaterialWaitRecord(scope.row)" class="wait-record-card">
                      <div class="wait-record-title">待料记录</div>
                      <div class="wait-record-line">原因：{{ latestMaterialWaitRecord(scope.row)?.reason || '未填写' }}</div>
                      <div v-if="latestMaterialWaitRecord(scope.row)?.materialInfo" class="wait-record-line">缺料信息：{{ latestMaterialWaitRecord(scope.row)?.materialInfo }}</div>
                      <div class="wait-record-line">转待料：{{ formatWaitRecordTime(latestMaterialWaitRecord(scope.row)?.waitAt) }} / {{ latestMaterialWaitRecord(scope.row)?.waitOperator || '未知' }}</div>
                      <div v-if="latestMaterialWaitRecord(scope.row)?.status === 'resolved' && latestMaterialWaitRecord(scope.row)?.resolveAt" class="wait-record-line is-success">
                        已恢复：{{ formatWaitRecordTime(latestMaterialWaitRecord(scope.row)?.resolveAt) }} / {{ latestMaterialWaitRecord(scope.row)?.resolveOperator || '未知' }}
                      </div>
                    </div>
                    <div v-if="scope.row.dispatchStatus === 'material_missing' && scope.row.materialShortages?.length" class="shortage-list">
                      <div class="shortage-title">缺料明细：</div>
                      <div v-for="item in scope.row.materialShortages" :key="`${scope.row.taskId}-${item.materialCode || item.materialName}`" class="shortage-item">
                        <div class="shortage-row">
                          <span class="shortage-name">{{ item.materialName }}</span>
                          <el-button type="primary" link size="small" @click="goMaterialIssueByShortage(scope.row, item)">按此缺料去领料</el-button>
                        </div>
                        <span class="shortage-detail">需 {{ item.requiredQty }}{{ item.unit }} / 可用 {{ item.availableForPlan }}{{ item.unit }} / 缺 {{ item.shortageQty }}{{ item.unit }}</span>
                      </div>
                    </div>
                  </div>
                </template>
              </el-table-column>
              <el-table-column prop="dispatchNo" label="派工单号" min-width="160" show-overflow-tooltip />
              <el-table-column prop="operatorName" label="操作人" width="120" show-overflow-tooltip />
              <el-table-column label="操作" width="220" fixed="right">
                <template #default="scope">
                  <div class="table-actions compact">
                    <el-button v-if="getPrimaryAction(scope.row)" :type="getPrimaryAction(scope.row)?.type || 'primary'" size="small" @click="handleRowAction(getPrimaryAction(scope.row)?.key, scope.row)">
                      {{ getPrimaryAction(scope.row)?.label }}
                    </el-button>
                    <el-tag v-else-if="isRowCompleted(scope.row)" type="success">已完成</el-tag>
                    <el-tag v-else type="info" effect="plain">{{ scope.row.stageText }}</el-tag>
                    <el-dropdown v-if="getMoreActions(scope.row).length" trigger="click" @command="command => handleRowAction(command as RowActionKey, scope.row)">
                      <el-button size="small">
                        更多
                        <el-icon class="el-icon--right"><ArrowDown /></el-icon>
                      </el-button>
                      <template #dropdown>
                        <el-dropdown-menu>
                          <el-dropdown-item v-for="action in getMoreActions(scope.row)" :key="action.key" :command="action.key">
                            {{ action.label }}
                          </el-dropdown-item>
                        </el-dropdown-menu>
                      </template>
                    </el-dropdown>
                  </div>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-transition>
      </div>

      <div v-if="orderGroups.length === 0" class="empty-state">
        <el-empty description="暂无符合条件的任务" />
      </div>
    </el-card>

    <el-dialog v-model="reDispatchVisible" title="再派工" width="780px" destroy-on-close>
      <div v-if="reDispatchRows.length === 0" class="redispatch-empty">
        <el-empty description="当前订单没有可再派工的流线或结余" />
      </div>
      <template v-else>
        <div class="redispatch-tip mb-10">
          选择要承接结余/半成品的工序，再进入派工确认。
        </div>
        <el-table
          :data="reDispatchRows"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="processName" label="工序" min-width="120" />
          <el-table-column prop="plannedShift" label="班次" width="90" />
          <el-table-column prop="machineName" label="机台" min-width="120">
            <template #default="scope">
              <span>{{ resolveMachineName(scope.row.machineName) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="reworkDispatchQuantity" label="结余待续做" width="110" />
          <el-table-column prop="wipAvailableQty" label="前道半成品" width="110" />
          <el-table-column prop="remainingDispatchQuantity" label="本次可派工" width="110" />
          <el-table-column prop="dispatchNo" label="已派工单" min-width="150" show-overflow-tooltip />
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="scope">
              <el-button type="primary" size="small" @click="startReDispatch(scope.row)">加到此工序</el-button>
            </template>
          </el-table-column>
        </el-table>
      </template>
      <template #footer>
        <el-button @click="reDispatchVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="confirmVisible" title="派工确认" width="600px" destroy-on-close>
      <el-form :model="confirmForm" label-width="110px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="计划总量">
              <el-input v-model="confirmForm.targetQuantity" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="本次派工数量">
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="1" :max="confirmForm.remainingQuantity" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工单号">
              <el-input :model-value="confirmForm.dispatchNo || '确认派工后自动生成'" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="生产订单">
              <el-input v-model="confirmForm.productionOrderNo" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="工序">
              <el-input v-model="confirmForm.processName" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="工序组">
              <el-input v-model="confirmForm.processGroup" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="班次">
              <el-select v-model="confirmForm.shift" placeholder="选择班次" style="width: 100%" :disabled="confirmForm.shiftLocked">
                <el-option v-for="item in shiftOptions" :key="item" :label="item" :value="item" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="机台">
              <el-select v-model="confirmForm.machine" placeholder="选择机台" style="width: 100%">
                <el-option v-for="item in machineOptions" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="操作员">
              <el-select
                v-model="confirmForm.operator"
                filterable
                allow-create
                clearable
                default-first-option
                placeholder="请输入或选择操作员"
                style="width: 100%"
              >
                <el-option v-for="item in operatorOptions" :key="item" :label="item" :value="item" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="计划数量">
              <el-input v-model="confirmForm.planQuantity" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工数量">
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="1" :max="confirmForm.remainingQuantity" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="扫码">
              <el-input v-model="confirmForm.scanCode" placeholder="扫描派工单号" />
            </el-form-item>
          </el-col>
        </el-row>

        <div class="dialog-actions">
          <el-button @click="simulateScan">模拟扫码</el-button>
          <div class="dialog-spacer"></div>
          <el-button @click="confirmVisible = false" :disabled="submitLoading || previewPreparingLoading || printPreviewLoading">取消</el-button>
          <el-button :loading="previewPreparingLoading" :disabled="submitLoading || printPreviewLoading" @click="handleOpenPrintPreview">打印派工单</el-button>
          <el-button type="primary" :loading="submitLoading" @click="handleConfirm">确认派工</el-button>
        </div>
      </el-form>
    </el-dialog>

    <DispatchPrintPreviewDialog
      v-model="printPreviewVisible"
      ref="printPreviewRef"
      :items="printPreviewList"
      :current-user="currentUser"
      :confirm-loading="printPreviewLoading"
      title="派工单打印预览"
      confirm-text="确认并打印"
      @confirm="handlePreviewConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import dayjs from 'dayjs'
import { CaretBottom, InfoFilled } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import DispatchPrintPreviewDialog from '@/components/DispatchPrintPreviewDialog.vue'
import { getEquipmentList } from '@/api/equipment'
import { productionOrderList } from '@/api/production'
import { getDispatchOrders, printDispatchOrder } from '@/api/dispatchOrder'
import { processTaskDispatch, processTaskList, processTaskStatusUpdate, processTaskMaterialCheck } from '@/api/processTask'
import { getEmployeeList } from '@/api/employee'
import { useUserStore } from '@/stores/user'
import { normalizeAssignedEmployees } from '@/utils/employee'
import {
  buildEquipmentLookup,
  createEquipmentOptions,
  createLegacyEquipmentOption,
  isSchedulableEquipment,
  normalizeEquipmentList,
  resolveEquipmentDisplay,
  type EquipmentOption,
  type EquipmentRecord
} from '@/utils/equipment'
import type { DispatchPrintPreviewItem } from '@/utils/dispatchPrint'

type MaterialCheckItem = {
  materialId?: number
  materialCode: string
  materialName: string
  specification: string
  unit: string
  requiredQty: number
  currentStock: number
  minStock: number
  availableForPlan: number
  shortageQty: number
  isEnough: boolean
}

type MaterialProgressState = 'not_checked' | 'waiting' | 'partially_ready' | 'ready'

type MaterialProgressItem = {
  materialId?: number
  shortageQty?: number
  pickedQty?: number
  status?: string
  lastOutboundNo?: string
}

type MaterialWaitRecordItem = {
  recordId?: number
  reason?: string
  materialInfo?: string
  status?: string
  waitOperator?: string
  waitAt?: string
  resolveOperator?: string
  resolveAt?: string
}

type RowActionKey =
  | 'material_issue'
  | 'start_dispatch'
  | 'continue_dispatch'
  | 'reporting'
  | 'product_inbound'
  | 'material_return'
  | 'material_check'
  | 'to_pending_material'
  | 'material_arrived'
  | 'remaining_action'

type RowAction = {
  key: RowActionKey
  label: string
  type: 'primary' | 'success' | 'warning' | 'danger' | 'info'
}

type MaterialWaitBadge = {
  text: string
  type: 'success' | 'warning' | 'danger' | 'info'
}

type TodayRow = {
  taskId: number
  productionOrderNo: string
  productName: string
  productSpec: string
  sequence: number
  processName: string
  processGroup: string
  taskDate: string
  planQuantity: number
  completedQuantity: number
  remainingQuantity: number
  targetQuantity: number
  goodQuantity: number
  paramSummary: string
  plannedShift: string
  machineName: string
  dispatchStatus: string
  inboundStatus: string
  reportedQty: number
  inboundQty: number
  hasNextProcess: boolean
  hasDispatch: boolean
  dispatchedQuantity: number
  reworkDispatchQuantity: number
  remainingDispatchQuantity: number
  availableDispatchQuantity: number
  wipAvailableQty: number
  pendingMaterialQty: number
  dispatchNo: string
  operatorName: string
  stageText: string
  stageType: 'success' | 'warning' | 'danger' | 'primary' | 'info'
  materialShortages?: MaterialCheckItem[]
  materialCheckMessage?: string
  materialProgress?: MaterialProgressItem[]
  materialWaitRecords?: MaterialWaitRecordItem[]
  materialProgressText?: string
  materialProgressType?: 'info' | 'warning' | 'success' | 'danger'
  materialProgressState?: MaterialProgressState
  nextActionText?: string
}

type ProductionOrderMeta = {
  orderId?: number
  productName: string
  productSpec: string
  completedQuantity?: number
  customerCode?: string
  customerName?: string
  customerOrderNo?: string
  customerMaterialNo?: string
  deliveryDate?: string
  unit?: string
  remark?: string
}

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const selectedDate = ref<string>(String(route.query.date || dayjs().format('YYYY-MM-DD')))
const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))
const activeTab = ref(String(route.query.status || 'pending'))
const loading = ref(false)
const highlightedTaskId = ref<number | null>(route.query.taskId ? Number(route.query.taskId) : null)
const totalTasks = computed(() => orderGroups.value.reduce((sum, orderNo) => sum + (groupedData[orderNo]?.length || 0), 0))

// 统计各状态任务数
const pendingCount = ref(0)
const materialMissingCount = ref(0)
const inProgressCount = ref(0)

// 增加统计数据源
const stats = reactive({
  total: 0,
  completed: 0,
  remaining: 0
})

const orderGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const collapsedGroups = ref<string[]>([])
const machineOptions = ref<EquipmentOption[]>([])
const operatorOptions = ref<string[]>([])
const shiftOptions = ['白班', '中班', '夜班']
const equipmentList = ref<EquipmentRecord[]>([])
const equipmentLookup = computed(() => buildEquipmentLookup(equipmentList.value))
const shiftOrderMap: Record<string, number> = {
  白班: 1,
  中班: 2,
  夜班: 3
}
const currentUser = computed(() => userStore.userInfo?.username || '管理员')
const orderPreviewCache = new Map<string, ProductionOrderMeta>()

const confirmVisible = ref(false)
const reDispatchVisible = ref(false)
const reDispatchRows = ref<TodayRow[]>([])
const submitLoading = ref(false)
const previewPreparingLoading = ref(false)
const printPreviewVisible = ref(false)
const printPreviewLoading = ref(false)
const printPreviewList = ref<DispatchPrintPreviewItem[]>([])
const printPreviewRef = ref<InstanceType<typeof DispatchPrintPreviewDialog> | null>(null)
const currentConfirmRow = ref<TodayRow | null>(null)
const printFlowState = reactive({
  dispatched: false,
  dispatchNo: '',
  dispatchId: 0
})
const confirmForm = reactive({
  taskId: 0,
  dispatchNo: '',
  productionOrderNo: '',
  processName: '',
  processGroup: '',
  shift: '',
  shiftLocked: false,
  machine: '',
  operator: '',
  planQuantity: 0,
  targetQuantity: 0,
  dispatchQuantity: 0,
  scanCode: '',
  remainingQuantity: 0
})

function getMaterialProgressMap(row: Pick<TodayRow, 'materialProgress'>) {
  const progressList = Array.isArray(row.materialProgress) ? row.materialProgress : []
  const progressMap = new Map<number, MaterialProgressItem>()
  progressList.forEach(item => {
    const materialId = Number(item.materialId || 0)
    if (materialId > 0) {
      progressMap.set(materialId, item)
    }
  })
  return progressMap
}

function getMaterialProgress(row: Pick<TodayRow, 'dispatchStatus' | 'materialShortages' | 'materialCheckMessage' | 'materialProgress' | 'materialWaitRecords'>) {
  const shortages = row.materialShortages || []
  const progressMap = getMaterialProgressMap(row)
  const processedCount = shortages.filter(item => {
    const materialId = Number(item.materialId || 0)
    if (materialId <= 0) {
      return false
    }
    const progressItem = progressMap.get(materialId)
    const pickedQty = Number(progressItem?.pickedQty || 0)
    return pickedQty > 0 || progressItem?.status === 'done'
  }).length
  const remainingCount = Math.max(shortages.length - processedCount, 0)

  if (shortages.length > 0 && processedCount > 0 && remainingCount > 0) {
    return {
      text: `已处理 ${processedCount} 项，还差 ${remainingCount} 项`,
      type: 'warning' as const,
      state: 'partially_ready' as const
    }
  }
  if (shortages.length > 0 && remainingCount === 0) {
    return {
      text: `缺料已处理 ${processedCount} 项`,
      type: 'success' as const,
      state: 'ready' as const
    }
  }
  const latestWaitRecord = latestMaterialWaitRecord(row)
  if (latestWaitRecord?.status === 'resolved') {
    return {
      text: shortages.length > 0 ? `已恢复，仍待处理 ${shortages.length} 项` : '待料已恢复',
      type: shortages.length > 0 ? 'warning' as const : 'success' as const,
      state: shortages.length > 0 ? 'partially_ready' as const : 'ready' as const
    }
  }
  if (row.dispatchStatus === 'material_missing') {
    if (shortages.length > 1) {
      return {
        text: `仍缺 ${shortages.length} 项`,
        type: 'danger' as const,
        state: 'waiting' as const
      }
    }
    if (shortages.length === 1) {
      return {
        text: `仍缺 1 项`,
        type: 'danger' as const,
        state: 'waiting' as const
      }
    }
    return {
      text: '待料处理中',
      type: 'warning' as const,
      state: 'waiting' as const
    }
  }
  if (shortages.length > 0) {
    return {
      text: `缺料待处理 ${shortages.length} 项`,
      type: 'warning' as const,
      state: 'partially_ready' as const
    }
  }
  if (row.materialCheckMessage) {
    return {
      text: '已齐料',
      type: 'success' as const,
      state: 'ready' as const
    }
  }
  return {
    text: '未检查',
    type: 'info' as const,
    state: 'not_checked' as const
  }
}

function latestMaterialWaitRecord(row: Pick<TodayRow, 'materialWaitRecords'>) {
  const records = Array.isArray(row.materialWaitRecords) ? row.materialWaitRecords : []
  return records[0]
}

function getMaterialWaitBadge(row: Pick<TodayRow, 'dispatchStatus' | 'materialShortages' | 'materialWaitRecords'>): MaterialWaitBadge | null {
  if (row.dispatchStatus === 'material_missing') {
    const shortageCount = row.materialShortages?.length || 0
    return {
      text: shortageCount > 0 ? `待料中 · 缺料${shortageCount}项` : '待料中',
      type: 'danger'
    }
  }
  const latestRecord = latestMaterialWaitRecord(row)
  if (latestRecord?.status === 'resolved') {
    return {
      text: '已恢复',
      type: 'success'
    }
  }
  return null
}

function formatWaitRecordTime(value?: string) {
  if (!value) {
    return '--'
  }
  const time = dayjs(value)
  return time.isValid() ? time.format('MM-DD HH:mm') : value
}

function hasRemainingActionEntry(row: Pick<TodayRow, 'dispatchNo'>) {
  return Boolean(String(row.dispatchNo || '').trim())
}

function buildPrimaryAction(row: TodayRow): RowAction | null {
  if (row.dispatchStatus === 'material_missing') {
    return { key: 'material_issue', label: '去备料/领料', type: 'primary' }
  }
  if (canStartDispatch(row)) {
    return { key: 'start_dispatch', label: '开始派工', type: 'primary' }
  }
  if (needsReportingAction(row)) {
    return { key: 'reporting', label: getReportingActionLabel(row), type: 'success' }
  }
  if (hasPendingInbound(row)) {
    return { key: 'product_inbound', label: '产品入库', type: 'success' }
  }
  if (canGoMaterialReturn(row)) {
    return { key: 'material_return', label: '完好剩料退仓', type: 'warning' }
  }
  if (canContinueDispatch(row)) {
    return { key: 'continue_dispatch', label: '继续派工', type: 'primary' }
  }
  return null
}

function buildMoreActions(row: TodayRow): RowAction[] {
  const primaryActionKey = buildPrimaryAction(row)?.key
  const actions: RowAction[] = []
  if (isRowCompleted(row)) {
    return actions
  }
  if (row.dispatchStatus === 'material_missing') {
    actions.push({ key: 'material_check', label: '查看缺料', type: 'info' })
    actions.push({ key: 'material_arrived', label: '物料已齐', type: 'success' })
    if (hasRemainingActionEntry(row)) {
      actions.push({ key: 'remaining_action', label: '结余处理', type: 'warning' })
    }
    return actions.filter(action => action.key !== primaryActionKey)
  }
  if (isPendingDispatchRow(row)) {
    actions.push({ key: 'material_check', label: '物料检查', type: 'info' })
    actions.push({ key: 'to_pending_material', label: '转待料', type: 'warning' })
    if (canContinueDispatch(row)) {
      actions.push({ key: 'continue_dispatch', label: '继续派工', type: 'primary' })
    }
    actions.push({ key: 'material_issue', label: '去备料/领料', type: 'primary' })
    if (hasRemainingActionEntry(row)) {
      actions.push({ key: 'remaining_action', label: '结余处理', type: 'warning' })
    }
    return actions.filter(action => action.key !== primaryActionKey)
  }
  if (hasPendingInbound(row) && primaryActionKey !== 'product_inbound') {
    actions.push({ key: 'product_inbound', label: '产品入库', type: 'success' })
  }
  if (canGoMaterialReturn(row) && primaryActionKey !== 'material_return') {
    actions.push({ key: 'material_return', label: '完好剩料退仓', type: 'warning' })
  }
  if (hasRemainingActionEntry(row) && primaryActionKey !== 'remaining_action') {
    actions.push({ key: 'remaining_action', label: '结余处理', type: 'warning' })
  }
  return actions.filter(action => action.key !== primaryActionKey)
}

function getPrimaryAction(row: TodayRow) {
  return buildPrimaryAction(row)
}

function getMoreActions(row: TodayRow) {
  return buildMoreActions(row)
}

function handleRowAction(actionKey: RowActionKey | undefined, row: TodayRow) {
  if (!actionKey) {
    return
  }
  switch (actionKey) {
    case 'material_issue':
      goMaterialIssue(row)
      return
    case 'start_dispatch':
    case 'continue_dispatch':
      openConfirm(row)
      return
    case 'reporting':
      goReporting(row)
      return
    case 'product_inbound':
      goProductInbound(row)
      return
    case 'material_return':
      goMaterialReturn(row)
      return
    case 'material_check':
      handleMaterialCheck(row)
      return
    case 'to_pending_material':
      handleToPendingMaterial(row)
      return
    case 'material_arrived':
      handleMaterialArrived(row)
      return
    case 'remaining_action':
      goRemainingAction(row)
      return
  }
}

function mapTaskToTodayRow(task: any, meta?: ProductionOrderMeta | null): TodayRow {
  const targetQty = Number(task?.target_quantity || 0)
  const goodQty = Number(task?.good_quantity || 0)
  const dispatchedQuantity = Number(task?.dispatched_quantity || 0)
  const reworkDispatchQuantity = Number(task?.rework_dispatch_quantity ?? task?.wip_qty ?? 0)
  const availableDispatchQuantity = Number(task?.available_dispatch_quantity ?? task?.remaining_dispatch_quantity ?? Math.max(targetQty - dispatchedQuantity, 0))
  const remainingDispatchQuantity = Number(task?.remaining_dispatch_quantity ?? availableDispatchQuantity)
  const wipAvailableQty = Number(task?.wip_available_qty ?? task?.wip_qty ?? 0)
  const pendingMaterialQty = Number(task?.pending_material_qty ?? 0)
  const materialProgressList = Array.isArray(task?.material_progress)
    ? task.material_progress.map((item: any) => ({
      materialId: Number(item?.material_id || item?.materialId || 0) || undefined,
      shortageQty: Number(item?.shortage_qty || item?.shortageQty || 0),
      pickedQty: Number(item?.picked_qty || item?.pickedQty || 0),
      status: String(item?.status || ''),
      lastOutboundNo: String(item?.last_outbound_no || item?.lastOutboundNo || '')
    }))
    : []
  const materialWaitRecords = Array.isArray(task?.material_wait_records)
    ? task.material_wait_records.map((item: any) => ({
      recordId: Number(item?.record_id || item?.recordId || 0) || undefined,
      reason: String(item?.reason || ''),
      materialInfo: String(item?.material_info || item?.materialInfo || ''),
      status: String(item?.status || ''),
      waitOperator: String(item?.wait_operator || item?.waitOperator || ''),
      waitAt: String(item?.wait_at || item?.waitAt || ''),
      resolveOperator: String(item?.resolve_operator || item?.resolveOperator || ''),
      resolveAt: String(item?.resolve_at || item?.resolveAt || '')
    }))
    : []
  const materialProgress = getMaterialProgress({
    dispatchStatus: String(task?.dispatch_status || 'pending'),
    materialShortages: [],
    materialCheckMessage: '',
    materialProgress: materialProgressList,
    materialWaitRecords
  })
  return {
    taskId: Number(task?.task_id || 0),
    productionOrderNo: String(task?.production_order_no || ''),
    productName: meta?.productName || '',
    productSpec: meta?.productSpec || '',
    sequence: Number(task?.sequence || 0),
    processName: String(task?.step_name || ''),
    processGroup: String(task?.step_group || task?.step_name || '未分组'),
    taskDate: String(task?.task_date || '').slice(0, 10),
    targetQuantity: targetQty,
    goodQuantity: goodQty,
    planQuantity: targetQty,
    completedQuantity: goodQty,
    remainingQuantity: Math.max(targetQty - goodQty, 0),
    paramSummary: summarizeParams(task?.process_params),
    plannedShift: String(task?.shift || ''),
    machineName: String(task?.machine_name || ''),
    dispatchStatus: String(task?.dispatch_status || 'pending'),
    inboundStatus: String(task?.inbound_status || 'none'),
    reportedQty: Number(task?.reported_quantity || task?.reported_qty || 0),
    inboundQty: Number(task?.inbound_qty || 0),
    hasNextProcess: Boolean(task?.has_next_process || task?.hasNextProcess),
    hasDispatch: Boolean(task?.dispatch_no || dispatchedQuantity || Number(task?.reported_quantity || task?.reported_qty || 0) > 0),
    dispatchedQuantity,
    reworkDispatchQuantity: Math.max(reworkDispatchQuantity, 0),
    remainingDispatchQuantity: Math.max(remainingDispatchQuantity, 0),
    availableDispatchQuantity: Math.max(availableDispatchQuantity, 0),
    wipAvailableQty: Math.max(wipAvailableQty, 0),
    pendingMaterialQty: Math.max(pendingMaterialQty, 0),
    dispatchNo: String(task?.dispatch_no || ''),
    operatorName: String(task?.operator_name || ''),
    stageText: '',
    stageType: 'info',
    materialProgress: materialProgressList,
    materialWaitRecords,
    materialProgressText: materialProgress.text,
    materialProgressType: materialProgress.type,
    materialProgressState: materialProgress.state,
    nextActionText: getNextActionText({
      dispatchStatus: String(task?.dispatch_status || 'pending'),
      inboundStatus: String(task?.inbound_status || 'none'),
      remainingDispatchQuantity: Math.max(remainingDispatchQuantity, 0),
      planQuantity: Number(task?.plan_quantity || 0),
      reportedQty: Number(task?.reported_quantity || task?.reported_qty || 0),
      dispatchedQuantity,
      goodQuantity: goodQty,
      inboundQty: Number(task?.inbound_qty || 0),
      hasNextProcess: Boolean(task?.has_next_process || task?.hasNextProcess),
      hasDispatch: Boolean(task?.dispatch_no || dispatchedQuantity || Number(task?.reported_quantity || task?.reported_qty || 0) > 0),
      materialProgress: materialProgressList,
      dispatchNo: String(task?.dispatch_no || '')
    })
  }
}

function handleTabChange(tabName: string | number) {
  activeTab.value = String(tabName)
  loadData()
}

async function handleMaterialCheck(row: TodayRow) {
  try {
    const res = await processTaskMaterialCheck(row.taskId, { auto_update: true })
    const result = res.data
    row.materialShortages = Array.isArray(result?.items)
      ? result.items
        .filter((item: any) => !item?.is_enough)
        .map((item: any) => ({
          materialId: Number(item?.material_id || item?.materialId || 0) || undefined,
          materialCode: String(item?.material_code || item?.materialCode || ''),
          materialName: String(item?.material_name || item?.materialName || ''),
          specification: String(item?.specification || ''),
          unit: String(item?.unit || ''),
          requiredQty: Number(item?.required_qty || item?.requiredQty || 0),
          currentStock: Number(item?.current_stock || item?.currentStock || 0),
          minStock: Number(item?.min_stock || item?.minStock || 0),
          availableForPlan: Number(item?.available_for_plan || item?.availableForPlan || 0),
          shortageQty: Number(item?.shortage_qty || item?.shortageQty || 0),
          isEnough: Boolean(item?.is_enough ?? item?.isEnough)
        }))
      : []
    row.materialCheckMessage = String(result?.message || '')
    {
      const materialProgress = getMaterialProgress(row)
      row.materialProgressText = materialProgress.text
      row.materialProgressType = materialProgress.type
      row.materialProgressState = materialProgress.state
    }

    if (result?.is_enough) {
      row.materialShortages = []
      row.materialCheckMessage = '物料齐套，可派工'
      {
        const materialProgress = getMaterialProgress(row)
        row.materialProgressText = materialProgress.text
        row.materialProgressType = materialProgress.type
        row.materialProgressState = materialProgress.state
      }
      ElMessage.success(result.message || '物料齐套，可派工')
      await loadData()
      return
    }

    const shortages = row.materialShortages || []
    const shortageSummary = shortages.length > 0
      ? shortages.map(item => `${item.materialName} 缺 ${item.shortageQty}${item.unit}`).join('；')
      : String(result?.message || '物料不足，已标记待料')

    try {
      await ElMessageBox.confirm(
        `${shortageSummary}。是否现在去生产领料页查看对应材料并处理备料？`,
        '待料处理',
        {
          confirmButtonText: '去生产领料',
          cancelButtonText: '留在当前页',
          type: 'warning'
        }
      )
      const firstShortage = shortages[0]
      router.push({
        name: 'MaterialOut',
        query: {
          productionOrderNo: row.productionOrderNo,
          taskId: String(row.taskId),
          materialId: String(firstShortage?.materialId || ''),
          shortageQty: String(firstShortage?.shortageQty || '')
        }
      })
    } catch (_) {}
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '物料检查失败')
  }
}

async function handleToPendingMaterial(row: TodayRow) {
  try {
    const promptResult = await ElMessageBox.prompt('请填写待料原因，便于采购/仓库追踪处理', '转待料确认', {
      confirmButtonText: '确认转待料',
      cancelButtonText: '取消',
      inputType: 'textarea',
      inputPlaceholder: '例如：主材未到、辅料不足、仓库未备料',
      inputValidator: value => Boolean(value && value.trim()),
      inputErrorMessage: '待料原因不能为空'
    })
    const reason = String((promptResult as { value?: string })?.value || '').trim()
    const res = await processTaskStatusUpdate(row.taskId, {
      dispatch_status: 'material_missing',
      reason,
      material_info: reason
    })
    if (res.code !== 200) {
      ElMessage.error(res.message || '标记待料失败')
      return
    }
    activeTab.value = 'material_missing'
    ElMessage.warning(`订单 ${row.productionOrderNo} 已转入“待料”`)
    await loadData()
  } catch (error: any) {
    if (error === 'cancel' || error === 'close') {
      return
    }
    ElMessage.error(error.message || '标记待料失败')
  }
}

async function handleMaterialArrived(row: TodayRow) {
  try {
    const res = await processTaskStatusUpdate(row.taskId, { dispatch_status: 'pending' })
    if (res.code !== 200) {
      ElMessage.error(res.message || '更新待派工失败')
      return
    }
    row.materialShortages = []
    row.materialCheckMessage = '物料已齐，可恢复派工'
    {
      const materialProgress = getMaterialProgress(row)
      row.materialProgressText = materialProgress.text
      row.materialProgressType = materialProgress.type
      row.materialProgressState = materialProgress.state
    }
    activeTab.value = 'pending'
    ElMessage.success(`订单 ${row.productionOrderNo} 物料已齐，已转回“待派工”`)
    await loadData()
  } catch (error: any) {
    ElMessage.error(error.message || '更新待派工失败')
  }
}

function resolveMachineName(machineValue: string) {
  if (!machineValue) return '未配置机台'
  return machineValue.split(',').map(m => resolveEquipmentDisplay(m.trim(), equipmentLookup.value)).join(', ')
}

function tableRowClassName({ row }: { row: TodayRow }) {
  const classNames: string[] = []
  if (row.dispatchStatus === 'material_missing') {
    classNames.push('material-missing-row')
  }
  if (row.taskId === highlightedTaskId.value) {
    classNames.push('highlighted-task-row')
  }
  return classNames.join(' ')
}

async function loadEquipmentCatalog() {
  try {
    const res = await getEquipmentList()
    if (res.code === 200) {
      equipmentList.value = normalizeEquipmentList(res.data)
      return
    }
  } catch (_) {}
  equipmentList.value = []
}

async function loadOperatorOptions() {
  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      operatorOptions.value = normalizeAssignedEmployees(res.data || []).map(item => item.name)
    }
  } catch (_) {
    operatorOptions.value = []
  }
}

async function loadOrderMetaMap() {
  const orderMetaMap = new Map<string, ProductionOrderMeta>()
  try {
    const res = await productionOrderList()
    if (res.code === 200 && Array.isArray(res.data)) {
      res.data.forEach((item: any) => {
        const productionNo = item?.production_no
        if (!productionNo) {
          return
        }
        const meta: ProductionOrderMeta = {
          orderId: Number(item?.order_id || item?.id || 0) || undefined,
          productName: item?.product_name || '',
          productSpec: item?.specification || '',
          completedQuantity: item?.completed_quantity || 0,
          customerCode: item?.customer?.customer_code || item?.customer_code || '',
          customerName: item?.customer_name || item?.customer?.customer_name || '',
          customerOrderNo: item?.customer_order_no || item?.order_no || '',
          customerMaterialNo: item?.customer_material_no || '',
          deliveryDate: item?.delivery_date || '',
          unit: item?.product?.unit || '',
          remark: item?.remark || ''
        }
        orderMetaMap.set(productionNo, meta)
        orderPreviewCache.set(productionNo, meta)
      })
    }
  } catch (_) {}
  return orderMetaMap
}

function genDispatchNo() {
  confirmForm.dispatchNo = ''
}

function resetPrintFlowState() {
  previewPreparingLoading.value = false
  printPreviewVisible.value = false
  printPreviewLoading.value = false
  printPreviewList.value = []
  printFlowState.dispatched = false
  printFlowState.dispatchNo = ''
  printFlowState.dispatchId = 0
}

function validateConfirmForm() {
  if (!confirmForm.shift) {
    ElMessage.warning('请先选择班次')
    return false
  }
  if (!confirmForm.machine) {
    ElMessage.warning('请先选择机台')
    return false
  }
  if (!confirmForm.operator) {
    ElMessage.warning('请先选择操作员')
    return false
  }
  if (!confirmForm.dispatchQuantity || confirmForm.dispatchQuantity <= 0) {
    ElMessage.warning('请先填写有效的派工数量')
    return false
  }
  if (confirmForm.dispatchQuantity > confirmForm.remainingQuantity) {
    ElMessage.warning('派工数量不能超过待派工数量')
    return false
  }
  return true
}

async function fetchOrderPreviewMeta(productionOrderNo: string) {
  const cached = orderPreviewCache.get(productionOrderNo)
  if (cached) {
    return cached
  }

  try {
    const res = await productionOrderList({
      production_no: productionOrderNo,
      page: 1,
      page_size: 1
    })
    if (res.code === 200 && Array.isArray(res.data) && res.data.length > 0) {
      const item = res.data[0]
      const meta: ProductionOrderMeta = {
        orderId: Number(item?.order_id || item?.id || 0) || undefined,
        productName: item?.product_name || '',
        productSpec: item?.specification || '',
        completedQuantity: item?.completed_quantity || 0,
        customerCode: item?.customer?.customer_code || item?.customer_code || '',
        customerName: item?.customer_name || item?.customer?.customer_name || '',
        customerOrderNo: item?.customer_order_no || item?.order_no || '',
        customerMaterialNo: item?.customer_material_no || '',
        deliveryDate: item?.delivery_date || '',
        unit: item?.product?.unit || '',
        remark: item?.remark || ''
      }
      orderPreviewCache.set(productionOrderNo, meta)
      return meta
    }
  } catch (_) {}

  return null
}

async function fetchLatestTaskRow(taskId: number, productionOrderNo: string) {
  const res = await processTaskList({
    production_order_no: productionOrderNo
  })
  if (res.code !== 200 || !Array.isArray(res.data)) {
    throw new Error(res.message || '获取最新任务数据失败')
  }

  const task = res.data.find((item: any) => Number(item?.task_id || 0) === Number(taskId))
  if (!task) {
    throw new Error('当前任务不存在或已被调整，请刷新后重试')
  }

  const meta = orderPreviewCache.get(productionOrderNo) || await fetchOrderPreviewMeta(productionOrderNo)
  return mapTaskToTodayRow(task, meta)
}

function fillConfirmFormFromRow(row: TodayRow) {
  confirmForm.taskId = row.taskId
  confirmForm.productionOrderNo = row.productionOrderNo
  confirmForm.processName = row.processName
  confirmForm.processGroup = row.processGroup
  confirmForm.shift = row.plannedShift || shiftOptions[0] || ''
  confirmForm.shiftLocked = Boolean(row.plannedShift)
  confirmForm.planQuantity = row.planQuantity
  confirmForm.targetQuantity = row.targetQuantity
  confirmForm.remainingQuantity = row.remainingDispatchQuantity
  confirmForm.dispatchQuantity = row.remainingDispatchQuantity
  confirmForm.scanCode = ''
  confirmForm.operator = row.operatorName.split(',').map(item => item.trim()).find(Boolean) || operatorOptions.value[0] || ''
}

async function syncConfirmFormWithLatestTask(showWarning = false) {
  if (!currentConfirmRow.value) {
    return null
  }
  const latestRow = await fetchLatestTaskRow(currentConfirmRow.value.taskId, currentConfirmRow.value.productionOrderNo)
  currentConfirmRow.value = latestRow
  fillConfirmFormFromRow(latestRow)
  loadMachineOptions(latestRow)
  confirmForm.machine = latestRow.machineName || machineOptions.value[0]?.value || ''

  if (showWarning) {
    if (latestRow.remainingDispatchQuantity <= 0) {
      ElMessage.warning('当前任务已无可派数量，列表已按最新状态刷新')
    } else {
      ElMessage.warning(`当前剩余可派数量已更新为 ${latestRow.remainingDispatchQuantity}`)
    }
  }
  return latestRow
}

async function handleDispatchSubmitError(error: any) {
  const message = error?.message || '派工异常'
  if (message.includes('超出剩余可派数量') || message.includes('当前剩余可派数量为')) {
    try {
      await syncConfirmFormWithLatestTask(true)
      await loadData()
    } catch (_) {}
  }
  ElMessage.error(message)
}

function buildPreviewItem(row: TodayRow, meta: ProductionOrderMeta | null): DispatchPrintPreviewItem {
  return {
    dispatch_id: printFlowState.dispatchId || 0,
    task_id: row.taskId,
    dispatch_no: printFlowState.dispatchNo || confirmForm.dispatchNo || '确认派工后自动生成',
    product_name: row.productName || meta?.productName || '',
    process_name: row.processName,
    operator_name: confirmForm.operator || row.operatorName || '',
    plan_qty: confirmForm.dispatchQuantity || 0,
    reported_qty: 0,
    qualified_qty: 0,
    remaining_qty: confirmForm.dispatchQuantity || 0,
    plan_start_at: row.taskDate || selectedDate.value,
    print_status: 'unprinted',
    inbound_status: 'none',
    report_status: 'pending',
    dispatch_status: printFlowState.dispatched ? 'in_progress' : row.dispatchStatus,
    production_order_no: confirmForm.productionOrderNo,
    product_spec: row.productSpec || meta?.productSpec || '',
    printed_at: '',
    inbound_qty: 0,
    good_qty: 0,
    target_qty: confirmForm.targetQuantity || row.targetQuantity || 0,
    customer_code: meta?.customerCode || '',
    customer_name: meta?.customerName || '',
    customer_contract_no: meta?.customerOrderNo || '',
    customer_material_code: meta?.customerMaterialNo || '',
    delivery_date: meta?.deliveryDate || '',
    unit: meta?.unit || 'PCS',
    remark: meta?.remark || ''
  }
}

async function fetchDispatchPrintList(dispatchNo: string) {
  const res = await getDispatchOrders({
    page: 1,
    page_size: 20,
    dispatch_no: dispatchNo
  })
  if (res.code !== 200) {
    throw new Error(res.message || '获取派工单打印数据失败')
  }
  const items = Array.isArray(res.data) ? (res.data as DispatchPrintPreviewItem[]) : []
  if (items.length === 0) {
    throw new Error('未查询到刚创建的派工单，请稍后重试')
  }
  return items
}

async function markPrintedItems(items: DispatchPrintPreviewItem[]) {
  const pendingItems = items.filter(item => item.print_status !== 'printed' && item.dispatch_id)
  await Promise.all(pendingItems.map(item => printDispatchOrder(item.dispatch_id as number)))
}

function isRowCompleted(row: Pick<TodayRow, 'dispatchStatus'>) {
  return row.dispatchStatus === 'done'
}

function hasRemainingDispatch(row: Pick<TodayRow, 'remainingDispatchQuantity'>) {
  return row.remainingDispatchQuantity > 0
}

function isPendingDispatchRow(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'remainingDispatchQuantity' | 'planQuantity' | 'reportedQty' | 'goodQuantity' | 'inboundQty' | 'hasNextProcess'>) {
  return row.dispatchStatus !== 'material_missing' && !isRowCompleted(row) && hasRemainingDispatch(row)
}

function hasPendingReport(row: Pick<TodayRow, 'hasDispatch' | 'reportedQty' | 'dispatchedQuantity'>) {
  return row.hasDispatch && row.reportedQty < row.dispatchedQuantity
}

function hasPendingInbound(row: Pick<TodayRow, 'goodQuantity' | 'inboundQty' | 'hasNextProcess'>) {
  return !row.hasNextProcess && row.goodQuantity > 0 && row.inboundQty < row.goodQuantity
}

function canContinueDispatch(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'remainingDispatchQuantity' | 'planQuantity' | 'reportedQty' | 'dispatchedQuantity' | 'goodQuantity' | 'inboundQty' | 'hasNextProcess'>) {
  return isPendingDispatchRow(row) && row.dispatchedQuantity > 0
}

function canStartDispatch(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'remainingDispatchQuantity' | 'planQuantity' | 'reportedQty' | 'dispatchedQuantity' | 'goodQuantity' | 'inboundQty' | 'hasNextProcess'>) {
  return isPendingDispatchRow(row) && row.dispatchedQuantity <= 0
}

function needsReportingAction(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'planQuantity' | 'reportedQty' | 'dispatchedQuantity' | 'goodQuantity' | 'inboundQty' | 'hasDispatch' | 'hasNextProcess'>) {
  return !isRowCompleted(row) && row.hasDispatch && hasPendingReport(row)
}

function getReportingActionLabel(_row: Pick<TodayRow, 'goodQuantity' | 'inboundQty'>) {
  return '去生产登记'
}

function canGoMaterialReturn(row: Pick<TodayRow, 'hasDispatch' | 'dispatchStatus' | 'materialProgress'>) {
  if (!row.hasDispatch || row.dispatchStatus === 'done') {
    return false
  }
  const progressList = Array.isArray(row.materialProgress) ? row.materialProgress : []
  return progressList.some(item => Number(item.pickedQty || 0) > 0)
}
function getNextActionText(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'remainingDispatchQuantity' | 'planQuantity' | 'reportedQty' | 'dispatchedQuantity' | 'goodQuantity' | 'inboundQty' | 'hasDispatch' | 'hasNextProcess' | 'materialProgress' | 'dispatchNo'>) {
  if (row.dispatchStatus === 'material_missing') {
    return '当前卡在备料/领料，请先补齐缺料，恢复后再继续派工、生产登记或结余处理'
  }
  if (row.dispatchStatus === 'done') {
    if (row.hasNextProcess) {
      return '本工序已完成，合格品已作为半成品流转到下一工序，不需要产品入库'
    }
    if (hasPendingInbound(row)) {
      return '末道工序生产已完成，待产品部门入库；生产排程可继续处理结余或剩料退仓'
    }
    return '本工序已完成：生产登记、入库/流转、材料闭环均已结束'
  }
  if (!row.hasDispatch && isPendingDispatchRow(row)) {
    return row.dispatchedQuantity > 0 ? '还有待派数量，继续派工后再安排备料/领料' : '先开始派工，再进入备料/领料'
  }
  if (row.hasDispatch && row.reportedQty <= 0) {
    return hasRemainingActionEntry(row) ? '已派工，下一步去生产登记；若现场需留线/转废料/回仓，也可做结余处理' : '已派工，下一步去生产登记；中间工序完工后流转为半成品'
  }
  if (hasPendingInbound(row)) {
    return hasRemainingActionEntry(row) ? '末道合格品待产品部门入库；生产排程可继续做结余处理或剩料退仓' : '末道合格品待产品部门入库；生产排程可继续推进后续处理'
  }
  if (hasPendingReport(row)) {
    return hasRemainingActionEntry(row) ? '还有已派数量未登记，请继续生产登记；如本次结余需处理，可走结余处理' : '还有已派数量未登记，请继续生产登记；中间工序完成后流转为半成品'
  }
  if (canGoMaterialReturn(row)) {
    return hasRemainingActionEntry(row) ? '产品已处理完成，可视现场情况先做结余处理或完好剩料退仓，完成材料闭环' : '产品已处理完成，下一步做完好剩料退仓，完成材料闭环'
  }
  return '等待进入下一生产环节'
}

function getTaskStage(row: Pick<TodayRow, 'dispatchStatus' | 'inboundStatus' | 'reportedQty' | 'goodQuantity' | 'inboundQty' | 'hasDispatch' | 'hasNextProcess' | 'materialProgress'>) {
  if (row.dispatchStatus === 'material_missing') {
    return { stageText: '待料中', stageType: 'danger' as const }
  }
  if (row.dispatchStatus === 'done') {
    if (row.hasNextProcess) {
      return { stageText: '半成品已流转', stageType: 'success' as const }
    }
    if (hasPendingInbound(row)) {
      return { stageText: '生产完成待产品入库', stageType: 'warning' as const }
    }
    return { stageText: '已完成', stageType: 'success' as const }
  }
  if (!row.hasDispatch) {
    return { stageText: '待派工', stageType: 'primary' as const }
  }
  if (row.reportedQty <= 0) {
    return { stageText: '已派工待生产登记', stageType: 'warning' as const }
  }
  if (hasPendingInbound(row)) {
    return { stageText: '待产品部门入库', stageType: 'warning' as const }
  }
  if (canGoMaterialReturn(row)) {
    return { stageText: '待剩料退仓', stageType: 'warning' as const }
  }
  return { stageText: '生产执行中', stageType: 'warning' as const }
}

function goMaterialIssue(row: TodayRow) {
  router.push({
    name: 'MaterialOut',
    query: {
      productionOrderNo: row.productionOrderNo,
      taskId: String(row.taskId)
    }
  })
}

function goMaterialIssueByShortage(row: TodayRow, item: MaterialCheckItem) {
  router.push({
    name: 'MaterialOut',
    query: {
      productionOrderNo: row.productionOrderNo,
      taskId: String(row.taskId),
      materialId: String(item.materialId || ''),
      shortageQty: String(item.shortageQty || '')
    }
  })
}

function goMaterialReturn(row: TodayRow) {
  const dispatchNoList = row.dispatchNo.split(',').map(item => item.trim()).filter(Boolean)
  router.push({
    name: 'MaterialReturn',
    query: {
      productionOrderNo: row.productionOrderNo,
      outboundType: 'production',
      dispatchNo: dispatchNoList[0] || '',
      dispatchNos: dispatchNoList.join(','),
      taskId: String(row.taskId)
    }
  })
}

function goReporting(row: TodayRow) {
  const dispatchNoList = row.dispatchNo.split(',').map(item => item.trim()).filter(Boolean)
  const query = dispatchNoList.length > 0
    ? { dispatchNo: dispatchNoList[0], dispatchNos: dispatchNoList.join(','), taskId: String(row.taskId), productionOrderNo: row.productionOrderNo }
    : { orderNo: row.productionOrderNo, taskId: String(row.taskId), productionOrderNo: row.productionOrderNo }
  router.push({ name: 'ReportingOperation', query })
}

function goProductInbound(row: TodayRow) {
  const dispatchNoList = row.dispatchNo.split(',').map(item => item.trim()).filter(Boolean)
  const pendingInboundQty = Math.max(Number(row.goodQuantity || 0) - Number(row.inboundQty || 0), 0)
  router.push({
    name: 'ProductStockIn',
    query: {
      productionOrderNo: row.productionOrderNo,
      inboundQty: String(pendingInboundQty),
      goodQty: String(Number(row.goodQuantity || 0)),
      currentInboundQty: String(Number(row.inboundQty || 0)),
      dispatchNo: dispatchNoList[0] || '',
      taskId: String(row.taskId),
      remark: '工序完成后待手工确认入库'
    }
  })
}

function goRemainingAction(row: TodayRow) {
  const dispatchNoList = row.dispatchNo.split(',').map(item => item.trim()).filter(Boolean)
  if (dispatchNoList.length <= 0) {
    ElMessage.warning('当前任务暂无派工单号，无法进行结余处理')
    return
  }
  router.push({
    name: 'ReportingOperation',
    query: {
      dispatchNo: dispatchNoList[0],
      dispatchNos: dispatchNoList.join(','),
      taskId: String(row.taskId),
      productionOrderNo: row.productionOrderNo,
      openRemainingAction: '1'
    }
  })
}

function summarizeParams(jsonStr?: string) {
  if (!jsonStr) {
    return ''
  }
  try {
    const obj = JSON.parse(jsonStr)
    const entries = Object.entries(obj)
    if (entries.length === 0) {
      return ''
    }
    return entries
      .slice(0, 3)
      .map(([key, value]) => `${key}:${value}`)
      .join('，')
  } catch (_) {
    return jsonStr || ''
  }
}

function getShiftOrder(shift: string) {
  return shiftOrderMap[String(shift || '').trim()] ?? Number.MAX_SAFE_INTEGER
}

function compareTodayRows(a: TodayRow, b: TodayRow) {
  const sequenceDiff = Number(a.sequence || 0) - Number(b.sequence || 0)
  if (sequenceDiff !== 0) return sequenceDiff

  const shiftDiff = getShiftOrder(a.plannedShift) - getShiftOrder(b.plannedShift)
  if (shiftDiff !== 0) return shiftDiff

  const machineDiff = String(a.machineName || '').localeCompare(String(b.machineName || ''), 'zh-CN')
  if (machineDiff !== 0) return machineDiff

  return Number(a.taskId || 0) - Number(b.taskId || 0)
}

function toggleGroup(group: string) {
  const index = collapsedGroups.value.indexOf(group)
  if (index > -1) {
    collapsedGroups.value.splice(index, 1)
    return
  }
  collapsedGroups.value.push(group)
}

function handleDateChange(val?: string) {
  if (val) {
    loadData()
  }
}

function getReDispatchRows(orderNo: string) {
  return (groupedData[orderNo] || []).filter(row => row.dispatchStatus !== 'material_missing' && !isRowCompleted(row) && row.remainingDispatchQuantity > 0 && (row.reworkDispatchQuantity > 0 || row.wipAvailableQty > 0))
}

function openReDispatchDialog(orderNo: string) {
  reDispatchRows.value = getReDispatchRows(orderNo)
  reDispatchVisible.value = true
}

async function startReDispatch(row: TodayRow) {
  reDispatchVisible.value = false
  await openConfirm(row)
}

function loadMachineOptions(row: TodayRow) {
  const options = createEquipmentOptions(equipmentList.value.filter(item => isSchedulableEquipment(item)))
  const seen = new Set(options.map(item => item.value))
  const legacy = createLegacyEquipmentOption(row.machineName, equipmentLookup.value)
  if (legacy && !seen.has(legacy.value)) {
    options.push(legacy)
  }
  machineOptions.value = options
}

async function openConfirm(row: TodayRow) {
  if (row.dispatchStatus === 'material_missing') {
    ElMessage.error('当前任务缺料，请先确认为“待派工”后再进行操作。')
    return
  }

  await loadOperatorOptions()
  currentConfirmRow.value = row
  resetPrintFlowState()

  try {
    const latestRow = await syncConfirmFormWithLatestTask(false)
    if (!latestRow) {
      ElMessage.warning('当前任务信息丢失，请刷新后重试')
      return
    }
    if (latestRow.dispatchStatus === 'material_missing') {
      ElMessage.error('当前任务缺料，请先确认为“待派工”后再进行操作。')
      await loadData()
      return
    }
    if (latestRow.remainingDispatchQuantity <= 0) {
      ElMessage.warning('当前任务已无可派数量')
      await loadData()
      return
    }
    confirmVisible.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '获取任务信息失败')
  }
}

async function ensureCurrentConfirmRow() {
  if (!currentConfirmRow.value) {
    throw new Error('当前未选择任务')
  }
  const latestRow = await syncConfirmFormWithLatestTask(false)
  if (!latestRow) {
    throw new Error('当前任务信息丢失，请刷新后重试')
  }
  if (latestRow.dispatchStatus === 'material_missing') {
    throw new Error('当前任务缺料，请先恢复待派工后再派工')
  }
  if (latestRow.remainingDispatchQuantity <= 0) {
    throw new Error('当前任务已无可派数量')
  }
  return latestRow
}

async function submitDispatch(_printAfter = false) {
  if (!validateConfirmForm()) {
    return null
  }
  submitLoading.value = true
  try {
    const latestRow = await ensureCurrentConfirmRow()
    const res = await processTaskDispatch(latestRow.taskId, {
      shift: confirmForm.shift,
      machine: confirmForm.machine,
      operator: confirmForm.operator,
      dispatch_quantity: confirmForm.dispatchQuantity
    })
    if (res.code !== 200) {
      throw new Error(res.message || '派工失败')
    }
    const dispatchNo = String(res.data?.dispatch_no || '')
    const dispatchId = Number(res.data?.dispatch_id || 0)
    confirmForm.dispatchNo = dispatchNo
    printFlowState.dispatched = true
    printFlowState.dispatchNo = dispatchNo
    printFlowState.dispatchId = dispatchId
    genDispatchNo()
    confirmVisible.value = false
    ElMessage.success('派工成功')
    await loadData()
    return {
      dispatchNo,
      dispatchId,
      row: latestRow
    }
  } catch (error: any) {
    await handleDispatchSubmitError(error)
    return null
  } finally {
    submitLoading.value = false
  }
}

async function handleConfirm() {
  await submitDispatch(false)
}

function simulateScan() {
  if (!confirmForm.dispatchNo) {
    confirmForm.scanCode = `SIM-${Date.now()}`
    return
  }
  confirmForm.scanCode = confirmForm.dispatchNo
}

async function handleOpenPrintPreview() {
  if (!validateConfirmForm()) {
    return
  }
  previewPreparingLoading.value = true
  try {
    let dispatchInfo
    if (!printFlowState.dispatched || !printFlowState.dispatchNo) {
      dispatchInfo = await submitDispatch(true)
      if (!dispatchInfo) {
        return
      }
    }

    const row = currentConfirmRow.value || dispatchInfo?.row
    if (!row) {
      throw new Error('当前任务信息丢失，请刷新后重试')
    }
    const meta = orderPreviewCache.get(row.productionOrderNo) || await fetchOrderPreviewMeta(row.productionOrderNo)
    const dispatchNo = printFlowState.dispatchNo || dispatchInfo?.dispatchNo || confirmForm.dispatchNo
    const dispatchList = dispatchNo ? await fetchDispatchPrintList(dispatchNo) : []
    printPreviewList.value = dispatchList.length > 0 ? dispatchList : [buildPreviewItem(row, meta)]
    printPreviewVisible.value = true
    await nextTick()
  } catch (error: any) {
    ElMessage.error(error.message || '准备打印预览失败')
  } finally {
    previewPreparingLoading.value = false
  }
}

async function handlePreviewConfirm() {
  if (printPreviewList.value.length <= 0) {
    ElMessage.warning('暂无可打印的派工单')
    return
  }
  printPreviewLoading.value = true
  try {
    await printPreviewRef.value?.print()
    await markPrintedItems(printPreviewList.value)
    printPreviewVisible.value = false
    ElMessage.success('派工单RAW打印任务已发送')
    await loadData()
  } catch (error: any) {
    console.error('打印发生错误:', error)
    ElMessage.error('RAW打印任务发送失败，请检查本地南天打印代理与打印机连接: ' + (error.message || '未知错误'))
  } finally {
    printPreviewLoading.value = false
  }
}

async function loadData() {
  loading.value = true
  try {
    const [taskRes, orderMetaMap] = await Promise.all([
      processTaskList({
        date: selectedDate.value,
        status: activeTab.value
      }),
      loadOrderMetaMap()
    ])

    if (taskRes.code !== 200 || !Array.isArray(taskRes.data)) {
      throw new Error(taskRes.message || '获取今日任务失败')
    }

    const rows: TodayRow[] = taskRes.data.map((task: any) => mapTaskToTodayRow(task, orderMetaMap.get(String(task?.production_order_no || ''))))
    rows.forEach(row => {
      const stage = getTaskStage(row)
      row.stageText = stage.stageText
      row.stageType = stage.stageType
    })

    const groupMap: Record<string, TodayRow[]> = {}
    rows.forEach(row => {
      const orderNo = row.productionOrderNo || '未关联生产单'
      if (!groupMap[orderNo]) {
        groupMap[orderNo] = []
      }
      groupMap[orderNo].push(row)
    })

    Object.keys(groupedData).forEach(key => {
      delete groupedData[key]
    })

    Object.entries(groupMap).forEach(([key, value]) => {
      groupedData[key] = value.sort(compareTodayRows)
    })

    orderGroups.value = Object.keys(groupMap).sort((a, b) => a.localeCompare(b, 'zh-CN'))

    pendingCount.value = rows.filter(row => row.dispatchStatus === 'pending').length
    materialMissingCount.value = rows.filter(row => row.dispatchStatus === 'material_missing').length
    inProgressCount.value = rows.filter(row => row.dispatchStatus === 'in_progress' || row.dispatchStatus === 'partial').length
    stats.total = rows.reduce((sum, row) => sum + Number(row.planQuantity || 0), 0)
    stats.completed = rows.reduce((sum, row) => sum + Number(row.inboundQty || 0), 0)
    stats.remaining = rows.reduce((sum, row) => sum + Math.max(Number(row.planQuantity || 0) - Number(row.inboundQty || 0), 0), 0)
  } catch (error: any) {
    ElMessage.error(error.message || '加载今日任务失败')
  } finally {
    loading.value = false
  }
}

function refresh() {
  loadData()
}

watch(
  () => route.query.taskId,
  value => {
    highlightedTaskId.value = value ? Number(value) : null
  }
)

onMounted(async () => {
  await Promise.all([
    loadEquipmentCatalog(),
    loadData()
  ])
})
</script>

<style scoped>
.today-dispatch-container {
  padding: 20px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.page-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
}

.page-title-tag {
  font-size: 12px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.metric-card {
  height: 100%;
  padding: 18px 20px;
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 10px;
}

.metric-content {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.metric-label {
  font-size: 14px;
  color: #606266;
}

.metric-value {
  font-size: 30px;
  line-height: 1;
  font-weight: 700;
  color: #303133;
}

.metric-value.success {
  color: #67c23a;
}

.metric-value.warning {
  color: #e6a23c;
}

.metric-value.danger {
  color: #f56c6c;
}

.metric-sub-label {
  font-size: 12px;
  color: #909399;
}

.filter-tabs {
  background: #fff;
  border-radius: 10px;
  padding: 0 12px;
  border: 1px solid #ebeef5;
}

.section-spacer {
  height: 16px;
  width: 100%;
}

.dispatch-hint {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: #f4f8fb;
  border: 1px solid #d9ecff;
  color: #606266;
}

.hint-text {
  line-height: 1.6;
}

.flow-tip-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 12px 14px;
  border-radius: 10px;
  background: #fff7e6;
  border: 1px solid #f7d9a7;
}

.flow-step {
  font-size: 13px;
  color: #8c5a11;
}

.flow-step.is-active {
  font-weight: 700;
}

.flow-step.is-warning {
  color: #e6a23c;
  font-weight: 700;
}

.flow-arrow {
  color: #c08a3f;
}

.group-section {
  margin-bottom: 20px;
  border: 1px solid #ebeef5;
  border-radius: 10px;
  overflow: hidden;
  background: #fff;
}

.group-section.is-highlighted {
  border-color: #f56c6c;
  box-shadow: 0 0 0 2px rgba(245, 108, 108, 0.08);
}

.group-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  background: #f8fafc;
  border-bottom: 1px solid #ebeef5;
  cursor: pointer;
}

.group-header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
}

.group-name {
  font-weight: 700;
  color: #303133;
}

.product-info {
  color: #606266;
  font-size: 13px;
}

.toggle-icon {
  transition: transform 0.2s ease;
}

.toggle-icon.is-collapsed {
  transform: rotate(-90deg);
}

.ml-20 {
  margin-left: 20px;
}

.material-progress-cell {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.next-step-cell {
  text-align: left;
}

.next-step-text {
  color: #606266;
  line-height: 1.6;
}

.wait-record-card {
  margin-top: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: #fafafa;
  border: 1px dashed #dcdfe6;
}

.wait-record-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 700;
  color: #303133;
}

.wait-record-line {
  line-height: 1.6;
  color: #606266;
  font-size: 12px;
}

.wait-record-line.is-success {
  color: #67c23a;
}

.shortage-list {
  margin-top: 8px;
  padding: 10px 12px;
  border-radius: 8px;
  background: #fff7f7;
  border: 1px solid #fde2e2;
}

.shortage-title {
  margin-bottom: 6px;
  font-size: 13px;
  font-weight: 700;
  color: #303133;
}

.shortage-item + .shortage-item {
  margin-top: 8px;
}

.shortage-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.shortage-name {
  font-weight: 600;
  color: #303133;
}

.shortage-detail {
  display: inline-block;
  margin-top: 4px;
  color: #909399;
  font-size: 12px;
}

.table-actions.compact {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.redispatch-tip {
  padding: 10px 12px;
  border-radius: 8px;
  background: #f4f8fb;
  border: 1px solid #d9ecff;
  color: #606266;
}

.redispatch-empty {
  padding: 20px 0;
}

.dialog-actions {
  display: flex;
  align-items: center;
  margin-top: 12px;
}

.dialog-spacer {
  flex: 1;
}

.empty-state {
  padding: 30px 0;
}

.muted-text {
  color: #c0c4cc;
}

.mb-10 {
  margin-bottom: 10px;
}

.mb-20 {
  margin-bottom: 20px;
}

:deep(.dispatch-table .material-missing-row) {
  --el-table-tr-bg-color: #fff7f7;
}

:deep(.dispatch-table .highlighted-task-row) {
  --el-table-tr-bg-color: #fff4e8;
}
</style>
