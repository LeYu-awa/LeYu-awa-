<template>
  <div class="production-plan-container">
    <el-card>
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">生产排程计划</div>
          <div class="plan-hint ml-20">
            <el-icon><InfoFilled /></el-icon>
            <span>今天要干的事请去 <el-button link type="primary" @click="$router.push({name: 'TodayTask'})">【今日任务】</el-button></span>
          </div>
        </div>
        <div class="header-right">
          <el-button @click="handleSave" :disabled="isSubmitting">
            <el-icon><Check /></el-icon>
            保存草稿
          </el-button>
          <el-button type="primary" style="margin-left: 10px" @click="handleConfirmSchedule" :loading="isSubmitting">
            <el-icon><Promotion /></el-icon>
            确认排产
          </el-button>
          <el-button type="success" style="margin-left: 10px" @click="generateTodayTasks" :disabled="isSubmitting">
            生成今日任务
          </el-button>
        </div>
      </div>

      <div class="section-container">
        <div class="scheduling-stats-bar">
          <div class="stats-item">
            <span class="label">排产进度：</span>
            <el-progress 
              :percentage="schedulingProgress.percent" 
              :status="schedulingProgress.percent >= 100 ? 'success' : ''"
              style="width: 200px"
            />
            <span class="value ml-10">
              已排产 {{ schedulingProgress.scheduled }} / 总投产 {{ schedulingProgress.total }}
            </span>
          </div>
          <div class="stats-actions">
            <span class="label">排产周期：</span>
            <el-date-picker
              v-model="planDateRange"
              type="daterange"
              range-separator="至"
              start-placeholder="开始日期"
              end-placeholder="结束日期"
              value-format="YYYY-MM-DD"
              size="small"
              @change="handleDateRangeChange"
            />
          </div>
        </div>
        <el-alert
          v-if="validationMessage"
          type="warning"
          show-icon
          :closable="false"
          style="margin-bottom: 20px"
        >
          <template #title>
            <div class="flex-between">
              <span>{{ validationMessage }}</span>
              <el-button
                v-if="validationMessage.includes('未绑定工艺流程')"
                type="primary"
                size="small"
                plain
                style="margin-left: 10px"
                @click="handleOpenBindProcess"
              >
                立即配置工艺
              </el-button>
            </div>
          </template>
        </el-alert>

        <el-form :model="orderForm" label-width="100px" class="order-form">
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="生产单号">
                <QuickCreateSelect
                  v-model="orderForm.productionOrderNo"
                  :options="orderSelectOptions"
                  placeholder="生产订单号"
                  @change="handleOrderChange"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="客户名称">
                <el-input v-model="orderForm.customerName" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="订单号">
                <el-input v-model="orderForm.purchaseOrderNo" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="订单日期">
                <el-input v-model="orderForm.orderDate" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="销售承诺日期">
                <el-input v-model="orderForm.deliveryDate" readonly class="sales-promise-input" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="生产计划日期">
                <div class="production-plan-date-field">
                  <el-date-picker
                    v-model="orderForm.productionPlanDate"
                    type="date"
                    value-format="YYYY-MM-DD"
                    placeholder="选择生产计划日期"
                    style="width: 100%"
                    @change="handleProductionPlanDateChange"
                  />
                  <div class="production-plan-date-tip">生产执行以此日期为准</div>
                </div>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="产品名称">
                <el-input v-model="orderForm.productName" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="产品类型">
                <el-tag>{{ getProductTypeName(orderForm.productType) }}</el-tag>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="规格">
                <el-input v-model="orderForm.productSpec" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="品质要求">
                <el-input v-model="orderForm.qualityRequirement" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="工艺编码">
                <el-input v-model="orderForm.processCode" readonly>
                  <template #append>
                    <el-button @click="handleOpenBindProcess">配置</el-button>
                  </template>
                </el-input>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="20">
            <el-col :span="5">
              <el-form-item label="订单数">
                <el-input v-model.number="orderForm.orderQuantity" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="5">
              <el-form-item label="预计良率">
                <el-input v-model.number="orderForm.yieldRate" type="number" @input="calculatePlanInput">
                  <template #append>%</template>
                </el-input>
              </el-form-item>
            </el-col>
            <el-col :span="5">
              <el-form-item label="预计投入数">
                <el-input v-model="orderForm.planInputQuantity" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="计划数">
                <el-input-number v-model="orderForm.planQuantity" :min="0" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="待排数">
                <el-input v-model.number="orderForm.pendingQuantity" readonly />
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item label="已排数">
                <el-input v-model.number="orderForm.scheduledQuantity" readonly />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-divider />

      <div class="section-container">
        <div class="plan-actions">
          <QuickCreateSelect
            v-model="currentOrderNo"
            :options="orderSelectOptions"
            placeholder="切换或输入生产订单"
            add-dialog-title="新增生产订单号"
            add-dialog-message="请输入生产订单号"
            style="width: 260px"
            @change="handleOrderChange"
          />
        </div>

        <div class="table-actions-bar">
          <el-button type="primary" size="small" @click="handleSave">
            <el-icon><Check /></el-icon>
            保存
          </el-button>
        </div>

        <div class="plan-table-shell">
        <el-table
          class="plan-table"
          :data="planTableData"
          border
          stripe
          style="width: 100%"
          :span-method="objectSpanMethod"
          :header-cell-style="{ background: '#eef4fb', color: '#223247', textAlign: 'center', fontWeight: '700', borderColor: '#d8e3f0' }"
          :cell-style="{ textAlign: 'center', color: '#24364d', borderColor: '#e7eef6' }"
          empty-text="当前订单暂无可排工序"
        >
          <el-table-column prop="productionOrderNo" label="生产订单号" width="140" fixed />

          <el-table-column prop="stepName" label="工序" width="180" fixed>
            <template #default="scope">
              <div class="process-cell">
                <div>
                  <div>{{ scope.row.stepName }}</div>
                  <div class="process-seq">序号 {{ scope.row.sequence }}</div>
                </div>
                <el-button
                  v-if="scope.row.isFirstInProcess"
                  type="primary"
                  link
                  size="small"
                  @click="openMachineConfig(scope.row)"
                >
                  <el-icon><Plus /></el-icon>
                  配置机台
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="stepGroup" label="所属组" width="120" fixed />

          <el-table-column label="机台" width="190" fixed>
            <template #default="scope">
              <div class="machine-cell">
                <span :class="{ 'machine-placeholder': scope.row.machineName === UNASSIGNED_MACHINE }">
                  {{ resolveMachineDisplay(scope.row.machineName) }}
                </span>
                <el-button
                  v-if="scope.row.isFirstInMachine && scope.row.machineName !== UNASSIGNED_MACHINE"
                  type="danger"
                  link
                  size="small"
                  @click="handleRemoveMachine(scope.row)"
                >
                  <el-icon><Minus /></el-icon>
                </el-button>
              </div>
            </template>
          </el-table-column>

          <el-table-column prop="shift" label="班次" width="90" fixed />

          <el-table-column v-for="date in dateColumns" :key="date.iso" :label="date.label" min-width="110">
            <template #default="scope">
              <div
                class="schedule-cell"
                :class="{
                  'is-active': Boolean(getCellValue(scope.row, date.iso)),
                  'is-draft': isDraftCell(scope.row, date.iso)
                }"
              >
                <el-input
                  :model-value="getCellValue(scope.row, date.iso)"
                  placeholder="0"
                  size="small"
                  class="cell-input"
                  @input="(val: string) => handleCellInputChange(scope.row, date.iso, val)"
                />
                
                <div class="cell-status-tag" v-if="getCellValue(scope.row, date.iso)">
                  <el-tag
                    :type="getCellStatusType(scope.row, date.iso)"
                    size="small"
                  >
                    {{ getCellStatusText(scope.row, date.iso) }}
                  </el-tag>
                </div>

                <div class="cell-actions-overlay" v-if="getCellValue(scope.row, date.iso)">
                  <el-tooltip content="调整日期" placement="top">
                    <el-icon class="action-icon" @click.stop="handleReschedule(scope.row, date.iso)"><Calendar /></el-icon>
                  </el-tooltip>
                  <el-tooltip content="任务日志" placement="top">
                    <el-icon class="action-icon" @click.stop="showTaskLog(scope.row, date.iso)"><Document /></el-icon>
                  </el-tooltip>
                </div>
              </div>
            </template>
          </el-table-column>
        </el-table>
        </div>

        <div class="bottom-actions-bar mt-20">
          <el-button type="primary" size="large" class="save-plan-btn" @click="handleSave" :disabled="isSubmitting">
            <el-icon><Check /></el-icon>
            保存排产计划
          </el-button>
          <el-button type="success" size="large" @click="handleConfirmSchedule" :loading="isSubmitting">
            确认排产并发布
          </el-button>
        </div>
      </div>

      <el-dialog v-model="statusDialogVisible" title="设置排班状态" width="450px" destroy-on-close>
        <!-- 方案C：弹窗顶部强化缺料提示与确认 -->
        <div v-if="dialogStatusChoice === 'material_missing'" class="material-alert-box">
          <el-alert
            title="⚠️ 当前任务物料未到齐"
            type="error"
            description="请确认生产现场物料是否已经准备就绪，否则将无法进行正常派工。"
            :closable="false"
            show-icon
          >
            <template #default>
              <div class="mt-10">
                <el-button type="success" size="small" @click="handleMaterialConfirmInDialog">
                  我已确认物料到齐
                </el-button>
              </div>
            </template>
          </el-alert>
        </div>

        <el-form label-width="90px" class="mt-20">
          <el-form-item label="工序">
            <div>{{ cellDialog.stepName }} / 序号 {{ cellDialog.sequence }}</div>
          </el-form-item>
          <el-form-item label="机台班次">
            <div>{{ resolveMachineDisplay(cellDialog.machineName) }} / {{ cellDialog.shift }}</div>
          </el-form-item>
          <el-form-item label="计划日期">
            <div>{{ cellDialog.dateISO }}</div>
          </el-form-item>
          <el-form-item label="状态设置">
            <el-radio-group v-model="dialogStatusChoice">
              <el-radio label="pending">待派工</el-radio>
              <el-radio label="material_missing">待料(缺料)</el-radio>
              <el-radio label="unplanned">不排班</el-radio>
            </el-radio-group>
          </el-form-item>
        </el-form>
        <template #footer>
          <el-button @click="statusDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmCellStatus">确认</el-button>
        </template>
      </el-dialog>

      <el-dialog v-model="bindProcessDialogVisible" title="绑定工艺流程" width="450px" destroy-on-close>
        <el-form :model="bindProcessForm" label-width="100px">
          <el-form-item label="生产单号">
            <el-input v-model="orderForm.productionOrderNo" readonly />
          </el-form-item>
          <el-form-item label="选择工艺">
            <el-select v-model="bindProcessForm.processCode" placeholder="请选择工艺流程" style="width: 100%" filterable>
              <el-option
                v-for="item in processCatalogOptions"
                :key="item.id"
                :label="item.process_code"
                :value="item.process_code"
              >
                <span style="float: left">{{ item.process_code }}</span>
                <span style="float: right; color: #8492a6; font-size: 13px">{{ item.remark }}</span>
              </el-option>
            </el-select>
          </el-form-item>
          <el-alert
            title="提示：绑定工艺后，系统将根据该工艺的工序自动生成排产任务表。"
            type="info"
            :closable="false"
            show-icon
            style="margin-top: 10px"
          />
        </el-form>
        <template #footer>
          <el-button @click="bindProcessDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleConfirmBindProcess">确认绑定</el-button>
        </template>
      </el-dialog>

      <!-- 调整日期弹窗 -->
      <el-dialog v-model="rescheduleDialogVisible" title="调整计划日期" width="400px" destroy-on-close>
        <el-form label-width="90px">
          <el-form-item label="当前工序">
            <div>{{ rescheduleForm.stepName }}</div>
          </el-form-item>
          <el-form-item label="当前日期">
            <el-tag type="info">{{ rescheduleForm.oldDate }}</el-tag>
          </el-form-item>
          <el-form-item label="目标日期">
            <el-date-picker
              v-model="rescheduleForm.newDate"
              type="date"
              placeholder="选择新日期"
              style="width: 100%"
              value-format="YYYY-MM-DD"
            />
          </el-form-item>
          <el-alert
            title="提示：调整日期将该任务从原日期挪动至新日期。"
            type="info"
            :closable="false"
            show-icon
          />
        </el-form>
        <template #footer>
          <el-button @click="rescheduleDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmReschedule">确认挪动</el-button>
        </template>
      </el-dialog>

      <!-- 任务日志弹窗 -->
      <el-dialog v-model="taskLogDialogVisible" title="任务执行日志" width="600px">
        <el-timeline>
          <el-timeline-item
            v-for="(activity, index) in taskLogs"
            :key="index"
            :timestamp="activity.timestamp"
            :type="activity.type"
            :color="activity.color"
          >
            <div class="log-content">
              <div class="log-title">{{ activity.content }}</div>
              <div class="log-operator" v-if="activity.operator">操作人：{{ activity.operator }}</div>
            </div>
          </el-timeline-item>
        </el-timeline>
        <div v-if="taskLogs.length === 0" class="empty-log">暂无执行记录</div>
      </el-dialog>

      <el-dialog
        v-model="machineDialogVisible"
        width="560px"
        destroy-on-close
        class="machine-config-dialog"
        :show-close="false"
      >
        <template #header>
          <div class="machine-dialog-header">
            <div class="machine-dialog-close-row">
              <button
                type="button"
                class="machine-dialog-close"
                aria-label="关闭"
                @click="machineDialogVisible = false"
              >
                <el-icon><Close /></el-icon>
              </button>
            </div>
            <div class="machine-dialog-toolbar">
              <div class="machine-dialog-title">配置工序机台</div>
              <div class="machine-dialog-actions">
                <el-button @click="machineDialogVisible = false">取消</el-button>
                <el-button type="primary" @click="confirmMachineConfig">确认</el-button>
              </div>
            </div>
          </div>
        </template>
        <el-form label-width="90px" class="machine-dialog-form">
          <el-form-item label="工序">
            <div>{{ machineDialog.stepName }} / {{ machineDialog.stepGroup || '未分组' }}</div>
          </el-form-item>
          <el-form-item label="可选机台">
            <el-select
              v-model="machineDialog.selectedMachines"
              multiple
              filterable
              collapse-tags
              collapse-tags-tooltip
              :placeholder="machineDialogPlaceholder"
              style="width: 100%"
            >
              <el-option
                v-for="item in machineDialogOptions"
                :key="item.value"
                :label="item.label"
                :value="item.value"
              >
                <div class="machine-option">
                  <span>{{ item.label }}</span>
                  <el-tag
                    v-if="item.equipment"
                    size="small"
                    :type="equipmentStatusTagType(item.equipment.status)"
                  >
                    {{ equipmentStatusLabel(item.equipment.status) }}
                  </el-tag>
                  <el-tag v-else size="small" type="info">历史</el-tag>
                </div>
              </el-option>
            </el-select>
          </el-form-item>
          <el-form-item v-if="machineDialogOptions.length === 0" label="提示">
            <el-alert
              :title="machineDialogEmptyTip"
              type="warning"
              :closable="false"
            />
          </el-form-item>
        </el-form>
      </el-dialog>
    </el-card>
  </div>
</template>

<style scoped>
.scheduling-stats-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background-color: #f0f7ff;
  border: 1px solid #d0e8ff;
  border-radius: 8px;
  margin-bottom: 20px;
}
.stats-item {
  display: flex;
  align-items: center;
}
.stats-item .label {
  font-weight: bold;
  margin-right: 10px;
  color: #303133;
}
.stats-item .value {
  font-weight: bold;
  color: #409eff;
}
.stats-actions {
  display: flex;
  align-items: center;
}
.stats-actions .label {
  font-weight: bold;
  margin-right: 10px;
}

.flex-between {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.production-plan-date-field {
  width: 100%;
  padding: 8px;
  border: 1px solid #67c23a;
  border-radius: 8px;
  background: #f0f9eb;
}

.production-plan-date-tip {
  margin-top: 6px;
  color: #3f8600;
  font-size: 12px;
  font-weight: 600;
}

.sales-promise-input :deep(.el-input__wrapper) {
  background: #fff7e6;
  box-shadow: 0 0 0 1px #f3d19e inset;
}

.sales-promise-input :deep(.el-input__inner) {
  color: #b26a00;
  font-weight: 600;
}

.schedule-cell {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 4px 0;
  position: relative;
}

.cell-input :deep(.el-input__inner) {
  text-align: center;
  font-weight: bold;
  color: #409eff;
}

.cell-status-tag {
  margin-top: 4px;
}

.bottom-actions-bar {
  display: flex;
  justify-content: center;
  gap: 20px;
  padding: 30px 0;
  border-top: 1px solid #ebeef5;
}
.save-plan-btn {
  width: 200px;
}

.status-tag-container {
  margin: 2px 0;
}

.machine-dialog-header {
  border-bottom: 1px solid #ebeef5;
  padding-bottom: 12px;
}

.machine-dialog-close-row {
  display: flex;
  justify-content: flex-end;
  margin-bottom: 8px;
}

.machine-dialog-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  padding: 0;
  border: 0;
  background: transparent;
  color: #909399;
  cursor: pointer;
  border-radius: 50%;
  transition: background-color 0.2s ease, color 0.2s ease;
}

.machine-dialog-close:hover {
  background: #f5f7fa;
  color: #606266;
}

.machine-dialog-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.machine-dialog-title {
  font-size: 18px;
  font-weight: 700;
  color: #303133;
}

.machine-dialog-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.machine-dialog-form {
  padding-top: 8px;
}
</style>

<script setup lang="ts">
import { Check, Close, InfoFilled, Minus, Plus, Calendar, Document, Promotion } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import QuickCreateSelect from '@/components/QuickCreateSelect.vue'
import { getEquipmentList } from '@/api/equipment'
import { getProductList } from '@/api/product'
import { processStepsList } from '@/api/processRoute'
import { processCatalogList } from '@/api/processCatalog'
import {
  processTaskGenerate,
  processTaskList,
  processTaskLogs,
  scheduleGenerateToday,
  scheduleMachineList,
  scheduleMachineSave,
  scheduleSave
} from '@/api/processTask'
import { productionOrderDetail, productionOrderList, productionOrderUncompleted, productionOrderUpdate, productionPlanDateUpdate } from '@/api/production'
import {
  buildEquipmentLookup,
  createEquipmentOptions,
  createLegacyEquipmentOption,
  equipmentStatusLabel,
  equipmentStatusTagType,
  isSchedulableEquipment,
  normalizeEquipmentList,
  resolveEquipmentDisplay as resolveEquipmentText,
  type EquipmentRecord
} from '@/utils/equipment'

type TagType = 'primary' | 'success' | 'warning' | 'info' | 'danger' | undefined

interface ProcessRouteItem {
  sequence: number
  step_name: string
  step_group: string
}

interface PlanRow {
  id: string
  productionOrderNo: string
  sequence: number
  stepName: string
  stepGroup: string
  machineName: string
  shift: string
  isFirstInOrder: boolean
  orderRowSpan: number
  isFirstInProcess: boolean
  processRowSpan: number
  isFirstInMachine: boolean
  machineRowSpan: number
}

interface ProcessTaskRecord {
  task_id: number
  production_order_no: string
  sequence: number
  step_name: string
  step_group: string
  plan_quantity?: number
  target_quantity?: number
  task_date?: string
  shift?: string
  machine_name?: string
  dispatch_shift?: string
  dispatch_status?: string
  taskDateISO: string
  displayShift: string
  displayMachine: string
}

interface AssignmentRecord {
  task_id: number
  sequence: number
  plan_date: string
  shift: string
  machine_name: string
  plan_quantity: number
  dispatch_status: string
}

interface DraftAssignment {
  key: string
  sequence: number
  plan_date: string
  shift: string
  machine_name: string
  plan_quantity: number
  dispatch_status: 'pending' | 'unplanned' | 'material_missing' | 'in_progress' | 'partial' | 'done'
}

const route = useRoute()
const router = useRouter()

const DATE_WINDOW_DAYS = 15
const SHIFTS = ['白班', '中班', '夜班']
const ORDER_STORAGE_KEY = 'production-plan:last-order'
const UNASSIGNED_MACHINE = '__UNASSIGNED__'

const orderForm = reactive({
  productionOrderNo: '',
  customerName: '',
  purchaseOrderNo: '',
  customerMaterialNo: '',
  productName: '',
  productSpec: '',
  productType: '',
  qualityRequirement: '',
  orderQuantity: 0,
  price: '',
  startDate: '',
  orderDate: '',
  deliveryDate: '',
  productionPlanDate: '',
  processCode: '',
  yieldRate: 85,
  planInputQuantity: 0,
  planQuantity: 0,
  scheduledQuantity: 0,
  pendingQuantity: 0
})

const currentOrderNo = ref('')
const orderOptions = ref<Array<{ label: string; value: string; raw: any }>>([])
const orderSelectOptions = computed(() => orderOptions.value.map(item => ({ label: item.label, value: item.value })))
const productList = ref<any[]>([])
const processRoutes = ref<ProcessRouteItem[]>([])
const displayTasks = ref<ProcessTaskRecord[]>([])
const planTableData = ref<PlanRow[]>([])
const dateWindowStart = ref(getTodayISO())
const dateWindowEnd = ref(addDays(getTodayISO(), DATE_WINDOW_DAYS - 1))
const validationErrors = ref<string[]>([])
const syncingOrderContext = ref(false)

const bindProcessDialogVisible = ref(false)
const processCatalogOptions = ref<any[]>([])
const bindProcessForm = reactive({
  processCode: ''
})

async function ensureProcessCatalogOptions() {
  if (processCatalogOptions.value.length > 0) {
    return
  }
  try {
    const res = await processCatalogList()
    if (res.code === 200) {
      processCatalogOptions.value = res.data || []
    }
  } catch (_) {}
}

const handleOpenBindProcess = async () => {
  if (!orderForm.productionOrderNo) {
    ElMessage.warning('请先选择生产订单')
    return
  }
  bindProcessForm.processCode = orderForm.processCode
  bindProcessDialogVisible.value = true
  try {
    await ensureProcessCatalogOptions()
  } catch (error) {
    ElMessage.error('获取工艺列表失败')
  }
}

const handleConfirmBindProcess = async () => {
  if (!bindProcessForm.processCode) {
    ElMessage.warning('请选择工艺流程')
    return
  }
  
  const target = orderOptions.value.find(item => item.value === orderForm.productionOrderNo)
  const orderId = target?.raw?.order_id || target?.raw?.id
  
  if (!orderId) {
    ElMessage.error('订单ID缺失，无法绑定')
    return
  }

  try {
    const res = await productionOrderUpdate(orderId, {
      process_code: bindProcessForm.processCode
    })
    if (res.code === 200) {
      ElMessage.success('工艺绑定成功')
      bindProcessDialogVisible.value = false
      // 重新加载订单详情
      const updatedOrderRes = await productionOrderList({ production_no: orderForm.productionOrderNo })
      if (updatedOrderRes.code === 200 && updatedOrderRes.data?.length > 0) {
        // 更新本地选项中的原始数据，防止切换回来时还是旧数据
        if (target) {
          target.raw = updatedOrderRes.data[0]
        }
        await loadOrderContext(updatedOrderRes.data[0])
      }
    } else {
      ElMessage.error(res.message || '绑定失败')
    }
  } catch (error) {
    ElMessage.error('绑定请求失败')
  }
}

async function handleProductionPlanDateChange(value: string) {
  const target = orderOptions.value.find(item => item.value === orderForm.productionOrderNo)
  const orderId = target?.raw?.order_id || target?.raw?.id
  if (!orderId) {
    ElMessage.error('订单ID缺失，无法修改生产计划日期')
    return
  }
  if (!value) {
    ElMessage.warning('请选择生产计划日期')
    return
  }
  try {
    const res = await productionPlanDateUpdate(orderId, value)
    if (res.code === 200) {
      ElMessage.success('生产计划日期已更新，后续排程按该日期执行')
      if (target) {
        target.raw = res.data
      }
      fillOrderForm(res.data)
      dateWindowStart.value = value
      dateWindowEnd.value = addDays(value, DATE_WINDOW_DAYS - 1)
      planDateRange.value = [dateWindowStart.value, dateWindowEnd.value]
      rebuildPlanTable()
    } else {
      ElMessage.error(res.message || '生产计划日期更新失败')
    }
  } catch (error) {
    ElMessage.error('生产计划日期更新请求失败')
  }
}

const totalScheduledQuantity = computed(() => {
  let total = 0
  
  const firstRoute = processRoutes.value[0]
  const firstSequence = firstRoute ? firstRoute.sequence : null

  if (firstSequence === null) return 0

  displayTaskMap.value.forEach((assignment) => {
    if (assignment.dispatch_status !== 'unplanned' && assignment.sequence === firstSequence) {
      total += Number(assignment.plan_quantity) || 0
    }
  })
  return total
})

const effectivePlanQuantity = computed(() => {
  const planQty = Number(orderForm.planQuantity) || 0
  const inputQty = Number(orderForm.planInputQuantity) || 0
  return planQty > 0 ? planQty : inputQty
})

const schedulingProgress = computed(() => {
  const total = effectivePlanQuantity.value
  const scheduled = totalScheduledQuantity.value
  const percent = total > 0 ? Math.min(Math.round((scheduled / total) * 100), 100) : 0
  return { scheduled, total, percent }
})

function syncScheduleSummary() {
  const total = effectivePlanQuantity.value
  const scheduled = totalScheduledQuantity.value
  orderForm.scheduledQuantity = scheduled
  orderForm.pendingQuantity = Math.max(total - scheduled, 0)
}

const planDateRange = ref<[string, string]>([getTodayISO(), addDays(getTodayISO(), DATE_WINDOW_DAYS - 1)])

const handleDateRangeChange = (val: [string, string] | null) => {
  if (val) {
    dateWindowStart.value = val[0]
    dateWindowEnd.value = val[1]
    localStorage.setItem('production-plan:date-range', JSON.stringify(val))
  } else {
    const defaultRange = [getTodayISO(), addDays(getTodayISO(), DATE_WINDOW_DAYS - 1)] as [string, string]
    planDateRange.value = defaultRange
    dateWindowStart.value = defaultRange[0]
    dateWindowEnd.value = defaultRange[1]
    localStorage.removeItem('production-plan:date-range')
  }
}

const getCellValue = (row: PlanRow, dateISO: string) => {
  const draftKey = buildDraftCellKey(row.sequence, dateISO, row.shift, row.machineName)
  if (draftAssignments[draftKey] !== undefined) {
    return draftAssignments[draftKey].plan_quantity
  }
  const key = buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift)
  const assignment = displayTaskMap.value.get(key)
  return assignment ? (assignment.plan_quantity || '') : ''
}

const isDraftCell = (row: PlanRow, dateISO: string) => {
  const key = buildDraftCellKey(row.sequence, dateISO, row.shift, row.machineName)
  return draftCellMap.value.has(key)
}

const getCellStatusText = (row: PlanRow, dateISO: string) => {
  const key = buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift)
  const assignment = displayTaskMap.value.get(key)
  if (!assignment) return ''
  const statusMap: Record<string, string> = {
    done: '已完成',
    unplanned: '不派工',
    pending: '待派工',
    material_missing: '缺料',
    in_progress: '进行中',
    partial: '部分完成'
  }
  let text = statusMap[assignment.dispatch_status] || '待派工'
  if (isDraftCell(row, dateISO)) {
    text += '(草稿)'
  }
  return text
}

const getCellStatusType = (row: PlanRow, dateISO: string): TagType => {
  const key = buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift)
  const assignment = displayTaskMap.value.get(key)
  if (!assignment) return 'info'
  const statusMap: Record<string, TagType> = {
    done: 'success',
    unplanned: 'danger',
    pending: 'warning',
    material_missing: 'danger',
    in_progress: 'primary',
    partial: 'info'
  }
  return statusMap[assignment.dispatch_status] || 'warning'
}

const handleCellInputChange = (row: PlanRow, dateISO: string, val: string) => {
  const sequence = row.sequence
  const cellKey = buildDraftCellKey(sequence, dateISO, row.shift, row.machineName)
  
  // 过滤非数字字符，只允许正整数
  const qtyStr = val.replace(/[^\d]/g, '')
  let qty = Number(qtyStr)
  
  if (!qtyStr || qty <= 0) {
    delete draftAssignments[cellKey]
    return
  }

  // 业务逻辑：校验总排产数量不能超过计划总数
  const totalQty = effectivePlanQuantity.value || 0
  
  // 计算当前已排产总量（不含当前修改的这个单元格）
  let currentOtherTotal = 0
  
  displayTaskMap.value.forEach(assignment => {
    const isCurrentCell = assignment.sequence === row.sequence && 
                          assignment.plan_date === dateISO && 
                          assignment.shift === row.shift && 
                          assignment.machine_name === row.machineName
    
    if (assignment.sequence === row.sequence && !isCurrentCell && assignment.dispatch_status !== 'unplanned') {
      currentOtherTotal += Number(assignment.plan_quantity) || 0
    }
  })

  const remaining = totalQty - currentOtherTotal
  if (qty > remaining) {
    ElMessage.warning(`输入数量超出剩余可排产数 (${remaining})，已自动调整。`)
    qty = Math.max(0, remaining)
    if (qty === 0) {
      delete draftAssignments[cellKey]
      return
    }
  }

  draftAssignments[cellKey] = {
    key: cellKey,
    sequence,
    plan_date: dateISO,
    shift: row.shift,
    machine_name: row.machineName,
    dispatch_status: 'pending',
    plan_quantity: qty
  }
}

const draftAssignments = reactive<Record<string, any>>({})
const machineAllocations = reactive<Record<number, string[]>>({})
const machineDirty = ref(false)

const statusDialogVisible = ref(false)
const dialogStatusChoice = ref<'pending' | 'unplanned' | 'material_missing' | 'in_progress' | 'partial' | 'done'>('pending')
const cellDialog = reactive({
  sequence: 0,
  stepName: '',
  machineName: '',
  shift: '',
  dateISO: ''
})

const machineDialogVisible = ref(false)
const machineDialog = reactive({
  sequence: 0,
  stepName: '',
  stepGroup: '',
  selectedMachines: [] as string[]
})

// 调整日期逻辑
const rescheduleDialogVisible = ref(false)
const rescheduleForm = reactive({
  oldDate: '',
  newDate: '',
  stepName: '',
  row: null as any
})

const handleReschedule = (row: PlanRow, dateISO: string) => {
  rescheduleForm.oldDate = dateISO
  rescheduleForm.newDate = ''
  rescheduleForm.stepName = row.stepName
  rescheduleForm.row = row
  rescheduleDialogVisible.value = true
}

const confirmReschedule = () => {
  if (!rescheduleForm.newDate) {
    ElMessage.warning('请选择目标日期')
    return
  }
  
  const row = rescheduleForm.row
  const oldKey = buildDraftCellKey(row.sequence, rescheduleForm.oldDate, row.shift, row.machineName)
  const newKey = buildDraftCellKey(row.sequence, rescheduleForm.newDate, row.shift, row.machineName)
  
  // 模拟挪动：先取旧状态，再删旧设新
  const oldStatus = draftAssignments[oldKey]?.dispatch_status || 'pending'
  
  delete draftAssignments[oldKey]
  draftAssignments[newKey] = {
    key: newKey,
    sequence: row.sequence,
    plan_date: rescheduleForm.newDate,
    shift: row.shift,
    machine_name: row.machineName,
    dispatch_status: oldStatus as any
  }
  
  rescheduleDialogVisible.value = false
  ElMessage.success(`任务已成功挪动至 ${rescheduleForm.newDate}`)
}

// 任务日志逻辑
const taskLogDialogVisible = ref(false)
const taskLogs = ref<any[]>([])

const showTaskLog = async (row: PlanRow, dateISO: string) => {
  void dateISO
  const key = buildTaskCellKey(row.productionOrderNo, dateISO, row.sequence, row.machineName, row.shift)
  const assignment = displayTaskMap.value.get(key)
  const taskId = assignment ? assignment.task_id : null

  taskLogs.value = []
  if (taskId && taskId !== Number.MAX_SAFE_INTEGER) {
    try {
      const res = await processTaskLogs(taskId)
      if (res.code === 200) {
        taskLogs.value = res.data || []
      }
    } catch (e) {}
  }
  taskLogDialogVisible.value = true
}

const equipmentList = ref<EquipmentRecord[]>([])
const equipmentLookup = computed(() => buildEquipmentLookup(equipmentList.value))

function normalizeCategoryText(value: string) {
  return String(value || '').trim().toLowerCase()
}

function isGrindingStep(stepName: string, stepGroup: string) {
  const text = `${stepName} ${stepGroup}`
  return text.includes('研磨')
}

function isPolishingStep(stepName: string, stepGroup: string) {
  const text = `${stepName} ${stepGroup}`
  return text.includes('抛光')
}

function isGrindingEquipment(item: EquipmentRecord) {
  const category = normalizeCategoryText(item.category)
  return category.includes('研磨') || category.includes('磨床') || category.includes('grind')
}

function isPolishingEquipment(item: EquipmentRecord) {
  const category = normalizeCategoryText(item.category)
  return category.includes('抛光') || category.includes('polish')
}

function isEquipmentMatchedToCurrentStep(item: EquipmentRecord) {
  if (!isSchedulableEquipment(item)) {
    return false
  }
  if (isGrindingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return isGrindingEquipment(item)
  }
  if (isPolishingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return isPolishingEquipment(item)
  }
  return true
}

const matchedEquipmentOptions = computed(() =>
  createEquipmentOptions(equipmentList.value.filter(item => isEquipmentMatchedToCurrentStep(item)))
)
const machineDialogPlaceholder = computed(() => {
  if (isGrindingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return '请选择设备类别为研磨/磨床的机台'
  }
  if (isPolishingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return '请选择设备类别为抛光的机台'
  }
  return '从设备机台管理中选择设备'
})
const machineDialogEmptyTip = computed(() => {
  if (isGrindingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return '还没有可用于研磨组的机台，请先到“设备机台管理”新增类别为“研磨”或“磨床”、状态为“空闲/运行中”的机台。'
  }
  if (isPolishingStep(machineDialog.stepName, machineDialog.stepGroup)) {
    return '还没有可用于抛光的机台，请先到“设备机台管理”新增类别为“抛光”、状态为“空闲/运行中”的机台。'
  }
  return '还没有可用于排程的设备，请先到“设备机台管理”新增状态为“空闲/运行中”的机台。'
})
const machineDialogOptions = computed(() => {
  const options = [...matchedEquipmentOptions.value]
  const seen = new Set(options.map(item => item.value))
  machineDialog.selectedMachines.forEach(value => {
    if (seen.has(value)) {
      return
    }
    const legacyOption = createLegacyEquipmentOption(value, equipmentLookup.value)
    if (legacyOption) {
      options.push(legacyOption)
      seen.add(legacyOption.value)
    }
  })
  return options
})

function formatDateISO(value: Date | string | null | undefined): string {
  if (!value) return ''
  if (typeof value === 'string') {
    const matched = value.match(/^(\d{4}-\d{2}-\d{2})/)
    if (matched?.[1]) {
      return matched[1] === '0001-01-01' ? '' : matched[1]
    }
    const parsed = new Date(value)
    if (Number.isNaN(parsed.getTime())) {
      return ''
    }
    return formatDateISO(parsed)
  }

  const yyyy = value.getFullYear()
  const mm = String(value.getMonth() + 1).padStart(2, '0')
  const dd = String(value.getDate()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd}`
}

function parseISODate(value: string) {
  const [yearText = '1970', monthText = '1', dayText = '1'] = value.split('-')
  return new Date(Number(yearText), Number(monthText) - 1, Number(dayText))
}

function addDays(dateISO: string, offset: number) {
  const nextDate = parseISODate(dateISO)
  nextDate.setDate(nextDate.getDate() + offset)
  return formatDateISO(nextDate)
}

function buildDateRange(startISO: string, endISO: string) {
  if (!startISO || !endISO) {
    return []
  }

  const rangeStart = startISO <= endISO ? startISO : endISO
  const rangeEnd = startISO <= endISO ? endISO : startISO
  const result: Array<{ iso: string; label: string }> = []
  let cursor = rangeStart

  let safety = 0
  while (cursor <= rangeEnd && safety < 100) {
    result.push({ iso: cursor, label: formatDateLabel(cursor) })
    cursor = addDays(cursor, 1)
    safety++
  }

  if (cursor <= rangeEnd) {
    ElMessage.warning('排产周期不能超过100天，已自动截断')
  }

  return result
}

function formatDateLabel(dateISO: string) {
  const [, month, day] = dateISO.split('-')
  return `${Number(month)}月${Number(day)}日`
}

function getTodayISO() {
  return formatDateISO(new Date())
}

function uniqueStrings(values: string[]) {
  return Array.from(new Set(values.map(item => String(item || '').trim()).filter(Boolean)))
}

function taskStatusWeight(status: string) {
  if (status === 'done') return 5
  if (status === 'in_progress') return 4
  if (status === 'partial') return 3
  if (status === 'material_missing') return 2
  if (status === 'pending') return 1
  return 0
}

function shouldPreferTask(nextTask: { dispatch_status?: string; task_id?: number }, currentTask?: { dispatch_status?: string; task_id?: number }) {
  if (!currentTask) {
    return true
  }

  const nextWeight = taskStatusWeight(String(nextTask.dispatch_status || ''))
  const currentWeight = taskStatusWeight(String(currentTask.dispatch_status || ''))
  if (nextWeight !== currentWeight) {
    return nextWeight > currentWeight
  }

  return Number(nextTask.task_id || 0) >= Number(currentTask.task_id || 0)
}

function getRememberedOrderNo() {
  return localStorage.getItem(ORDER_STORAGE_KEY) || ''
}

function rememberOrderNo(orderNo: string) {
  if (orderNo) {
    localStorage.setItem(ORDER_STORAGE_KEY, orderNo)
  } else {
    localStorage.removeItem(ORDER_STORAGE_KEY)
  }
}

async function syncRouteOrderNo(orderNo: string) {
  const current = String(route.query.orderNo || '')
  if (!orderNo || current === orderNo) {
    return
  }
  await router.replace({
    path: route.path,
    query: {
      ...route.query,
      orderNo
    }
  })
}

function calculatePlanInput() {
  const qty = Number(orderForm.orderQuantity) || 0
  const rate = Number(orderForm.yieldRate) || 0
  orderForm.planInputQuantity = qty > 0 && rate > 0 ? Math.ceil(qty / (rate / 100)) : 0
  if (orderForm.planInputQuantity > 0) {
    orderForm.planQuantity = orderForm.planInputQuantity
  } else if (qty > 0) {
    orderForm.planQuantity = qty
  } else {
    orderForm.planQuantity = 0
  }
  syncScheduleSummary()
}

function buildRowID(orderNo: string, sequence: number, machineName: string, shift: string) {
  return `${orderNo}__${sequence}__${machineName || UNASSIGNED_MACHINE}__${shift}`
}

function buildTaskCellKey(orderNo: string, dateISO: string, sequence: number, machineName: string, shift: string) {
  return `${orderNo}__${dateISO}__${sequence}__${machineName || UNASSIGNED_MACHINE}__${shift}`
}

function getTaskPlanQuantity(task: { plan_quantity?: number; target_quantity?: number }) {
  return Number(task.plan_quantity ?? task.target_quantity ?? 0) || 0
}

function buildDraftCellKey(sequence: number, dateISO: string, shift: string, machineName: string) {
  return `pending|${sequence}|${dateISO}|${shift}|${machineName || UNASSIGNED_MACHINE}`
}

function clearDraftAssignments() {
  Object.keys(draftAssignments).forEach(key => {
    delete draftAssignments[key]
  })
}

function clearMachineAllocations() {
  Object.keys(machineAllocations).forEach(key => {
    delete machineAllocations[Number(key)]
  })
}

function resolveMachineDisplay(machineValue: string) {
  if (machineValue === UNASSIGNED_MACHINE) {
    return '未配置机台'
  }
  return resolveEquipmentText(machineValue, equipmentLookup.value)
}

import { useDict, getDictLabel } from '@/utils/dict'

const productTypeOptions = useDict('product_type')

function getProductTypeName(type: string) {
  return getDictLabel(productTypeOptions.value, type, type || '未知')
}

async function loadEquipmentCatalog() {
  try {
    const res = await getEquipmentList()
    if (res.code === 200) {
      equipmentList.value = normalizeEquipmentList(res.data)
      refreshValidationErrors()
      rebuildPlanTable()
      return
    }
  } catch (_) {}
  equipmentList.value = []
}

function getOrderProcessCode(order: any) {
  return String(
    order?.process_catalog?.process_code ||
    order?.process?.process_code ||
    order?.process_code ||
    order?.processCode ||
    ''
  ).trim()
}

function findProcessCodeByCatalogID(catalogID: number) {
  const match = processCatalogOptions.value.find(item => Number(item.catalog_id || item.id || 0) === catalogID)
  return String(match?.process_code || '').trim()
}

async function hydrateOrderDetail(order: any) {
  await ensureProcessCatalogOptions()
  const orderId = Number(order?.order_id || order?.id || 0)
  if (!orderId) {
    return order
  }
  if (getOrderProcessCode(order)) {
    return order
  }
  try {
    const res = await productionOrderDetail(orderId)
    if (res.code === 200 && res.data) {
      const detail = { ...order, ...res.data }
      const fallbackProcessCode = findProcessCodeByCatalogID(Number(detail?.process_id || 0))
      return fallbackProcessCode ? { ...detail, process_code: fallbackProcessCode } : detail
    }
  } catch (_) {}
  return order
}

function fillOrderForm(order: any) {
  orderForm.productionOrderNo = order?.production_no || ''
  orderForm.customerName = order?.customer_name || order?.customer?.customer_name || ''
  orderForm.purchaseOrderNo = order?.customer_order_no || order?.order_no || ''
  orderForm.customerMaterialNo = order?.customer_material_no || order?.customerMaterialNo || ''
  orderForm.productName = order?.product_name || ''
  orderForm.productSpec = order?.specification || ''
  orderForm.productType = order?.product_type || ''
  orderForm.qualityRequirement = order?.quality_requirement || order?.qualityRequirement || ''
  orderForm.orderQuantity = order?.quantity || 0
  orderForm.price = order?.price != null ? String(order.price) : ''
  orderForm.startDate = order?.start_date ? String(order.start_date).slice(0, 10) : ''
  orderForm.orderDate = order?.entry_time ? String(order.entry_time).slice(0, 10) : (order?.CreatedAt ? String(order.CreatedAt).slice(0, 10) : '')
  orderForm.deliveryDate = order?.delivery_date ? String(order.delivery_date).slice(0, 10) : ''
  orderForm.productionPlanDate = order?.production_plan_date ? String(order.production_plan_date).slice(0, 10) : orderForm.deliveryDate
  orderForm.processCode = getOrderProcessCode(order)
  orderForm.yieldRate = Number(order?.yield_rate || order?.yieldRate || 85)
  orderForm.planQuantity = 0
  orderForm.pendingQuantity = 0
  orderForm.scheduledQuantity = 0
  calculatePlanInput()
}

async function fetchProcessRoutes(processCode: string) {
  if (!processCode) {
    processRoutes.value = []
    return
  }
  try {
    const res = await processStepsList(processCode)
    if (res.code === 200 && Array.isArray(res.data)) {
      processRoutes.value = [...res.data].sort((a: ProcessRouteItem, b: ProcessRouteItem) => a.sequence - b.sequence)
      return
    }
  } catch (_) {}
  processRoutes.value = []
}

function normalizeTaskRecord(task: any): ProcessTaskRecord {
  const taskStatus = String(task?.dispatch_status || '')
  const rawShift = String(task?.shift || '').trim()
  const rawDispatchShift = String(task?.dispatch_shift || '').trim()
  const scheduleShift = taskStatus === 'done' ? rawDispatchShift || rawShift : rawShift
  const normalizedPlanQuantity = Number(task?.plan_quantity ?? task?.target_quantity ?? 0) || 0

  return {
    ...task,
    plan_quantity: normalizedPlanQuantity,
    target_quantity: Number(task?.target_quantity ?? normalizedPlanQuantity) || 0,
    taskDateISO: formatDateISO(task?.task_date),
    displayShift: scheduleShift,
    displayMachine: task?.machine_name || ''
  }
}

function updateDateWindowStart(taskList: ProcessTaskRecord[]) {
  const savedRange = localStorage.getItem('production-plan:date-range')
  if (savedRange) {
    try {
      const parsed = JSON.parse(savedRange)
      if (Array.isArray(parsed) && parsed.length === 2) {
        dateWindowStart.value = parsed[0]
        dateWindowEnd.value = parsed[1]
        planDateRange.value = parsed as [string, string]
        return
      }
    } catch (e) {}
  }

  const startDateISO = formatDateISO(orderForm.productionPlanDate as any) || formatDateISO(orderForm.startDate as any)
  if (startDateISO && startDateISO !== '1970-01-01' && startDateISO !== '0001-01-01') {
    dateWindowStart.value = startDateISO
    dateWindowEnd.value = addDays(startDateISO, DATE_WINDOW_DAYS - 1)
    planDateRange.value = [dateWindowStart.value, dateWindowEnd.value]
    return
  }
  const scheduledDates = taskList.map(task => task.taskDateISO).filter(Boolean).sort()
  const start = scheduledDates[0] || getTodayISO()
  dateWindowStart.value = start
  dateWindowEnd.value = addDays(start, DATE_WINDOW_DAYS - 1)
  planDateRange.value = [dateWindowStart.value, dateWindowEnd.value]
}

async function loadOrderScheduleData() {
  if (!orderForm.productionOrderNo) {
    displayTasks.value = []
    dateWindowStart.value = getTodayISO()
    return
  }
  const res = await processTaskList({ production_order_no: orderForm.productionOrderNo })
  const taskList = res.code === 200 && Array.isArray(res.data) ? res.data : []
  const normalized = taskList.map((task: any) => normalizeTaskRecord(task))
  displayTasks.value = normalized
  updateDateWindowStart(normalized)
}

async function fetchSavedMachines() {
  const map: Record<number, string[]> = {}
  if (!orderForm.productionOrderNo) {
    return map
  }
  try {
    const res = await scheduleMachineList({ production_order_no: orderForm.productionOrderNo })
    if (res.code !== 200 || !Array.isArray(res.data)) {
      return map
    }
    res.data.forEach((item: any) => {
      const sequence = Number(item?.sequence)
      if (!sequence) {
        return
      }
      const machineNames = uniqueStrings(Array.isArray(item?.machine_names) ? item.machine_names : [])
      if (machineNames.length > 0) {
        map[sequence] = machineNames
      }
    })
  } catch (_) {}
  return map
}

function initializeMachineAllocations(savedMachineMap: Record<number, string[]> = {}) {
  clearMachineAllocations()
  processRoutes.value.forEach(step => {
    const machinesFromSavedConfig = uniqueStrings(savedMachineMap[step.sequence] || [])
    const machinesFromTask = uniqueStrings(
      displayTasks.value
        .filter(task => task.sequence === step.sequence)
        .map(task => task.machine_name || '')
    )
    machineAllocations[step.sequence] = uniqueStrings([...machinesFromSavedConfig, ...machinesFromTask])
  })
  machineDirty.value = false
}

function buildMachinePayload() {
  const machines = processRoutes.value.map(step => {
    const machineNames = uniqueStrings((machineAllocations[step.sequence] || []).filter(item => item !== UNASSIGNED_MACHINE))
    return {
      sequence: step.sequence,
      machine_names: machineNames
    }
  })

  return {
    production_order_no: orderForm.productionOrderNo,
    machines
  }
}

async function saveMachineAllocationsIfNeeded(force = false) {
  if (!orderForm.productionOrderNo) {
    return true
  }
  if (!force && !machineDirty.value) {
    return true
  }

  const payload = buildMachinePayload()
  const res = await scheduleMachineSave(payload)
  if (res.code !== 200) {
    ElMessage.error(res.message || '机台配置保存失败')
    return false
  }
  machineDirty.value = false
  return true
}

function refreshValidationErrors() {
  const errors: string[] = []
  if (!orderForm.productionOrderNo) {
    errors.push('请先选择生产订单。')
  }
  if (!orderForm.processCode) {
    errors.push('当前订单未绑定工艺流程。')
  }
  if (processRoutes.value.length === 0 && orderForm.processCode) {
    errors.push('当前工艺流程没有配置工序。')
  }
  if (equipmentList.value.filter(item => isSchedulableEquipment(item)).length === 0) {
    errors.push('请先在设备机台管理中新增至少一台可排程的设备。')
  }
  processRoutes.value.forEach(step => {
    if (!step.step_group) {
      errors.push(`工序 ${step.step_name || step.sequence} 未配置所属组。`)
    }
    if ((machineAllocations[step.sequence] || []).length === 0) {
      errors.push(`工序 ${step.step_name || step.sequence} 还没有配置机台。`)
    }
  })
  validationErrors.value = uniqueStrings(errors)
}

function calculateSpans(rows: PlanRow[]) {
  rows.forEach(row => {
    row.isFirstInOrder = false
    row.orderRowSpan = 0
    row.isFirstInProcess = false
    row.processRowSpan = 0
    row.isFirstInMachine = false
    row.machineRowSpan = 0
  })

  const firstRow = rows[0]
  if (!firstRow) {
    return
  }

  firstRow.isFirstInOrder = true
  firstRow.orderRowSpan = rows.length

  let processStart = 0
  let currentSequence = firstRow.sequence
  for (let index = 1; index <= rows.length; index += 1) {
    const row = rows[index]
    if (!row || row.sequence !== currentSequence) {
      const startRow = rows[processStart]
      if (startRow) {
        startRow.isFirstInProcess = true
        startRow.processRowSpan = index - processStart
      }
      if (row) {
        processStart = index
        currentSequence = row.sequence
      }
    }
  }

  let machineStart = 0
  let currentMachineKey = `${firstRow.sequence}__${firstRow.machineName}`
  for (let index = 1; index <= rows.length; index += 1) {
    const row = rows[index]
    const nextKey = row ? `${row.sequence}__${row.machineName}` : ''
    if (!row || nextKey !== currentMachineKey) {
      const startRow = rows[machineStart]
      if (startRow) {
        startRow.isFirstInMachine = true
        startRow.machineRowSpan = index - machineStart
      }
      if (row) {
        machineStart = index
        currentMachineKey = nextKey
      }
    }
  }
}

function rebuildPlanTable() {
  const orderNo = orderForm.productionOrderNo
  const rows: PlanRow[] = []

  processRoutes.value.forEach(step => {
    const configuredMachines = uniqueStrings(machineAllocations[step.sequence] || [])
    const machines = configuredMachines.length > 0 ? configuredMachines : [UNASSIGNED_MACHINE]
    machines.forEach(machineName => {
      SHIFTS.forEach(shift => {
        rows.push({
          id: buildRowID(orderNo, step.sequence, machineName, shift),
          productionOrderNo: orderNo,
          sequence: step.sequence,
          stepName: step.step_name,
          stepGroup: step.step_group,
          machineName,
          shift,
          isFirstInOrder: false,
          orderRowSpan: 0,
          isFirstInProcess: false,
          processRowSpan: 0,
          isFirstInMachine: false,
          machineRowSpan: 0
        })
      })
    })
  })

  calculateSpans(rows)
  planTableData.value = rows
  syncScheduleSummary()
}

const dateColumns = computed(() => {
  const baseDate = orderForm.productionPlanDate || orderForm.startDate || getTodayISO()
  return buildDateRange(dateWindowStart.value || baseDate, dateWindowEnd.value || addDays(baseDate, DATE_WINDOW_DAYS - 1))
})

const validationMessage = computed(() => validationErrors.value.join('；'))

const draftCellMap = computed(() => {
  const result = new Map<string, DraftAssignment>()
  Object.values(draftAssignments).forEach(item => {
    result.set(item.key, item)
  })
  return result
})

const displayTaskMap = computed(() => {
  const result = new Map<string, AssignmentRecord>()
  displayTasks.value.forEach(task => {
    if (!task.taskDateISO || !task.displayShift || !task.displayMachine) {
      return
    }
    const assignment: AssignmentRecord = {
      task_id: task.task_id,
      sequence: task.sequence,
      plan_date: task.taskDateISO,
      shift: task.displayShift,
      machine_name: task.displayMachine,
      plan_quantity: getTaskPlanQuantity(task),
      dispatch_status: task.dispatch_status || 'pending'
    }
    const key = buildTaskCellKey(
      orderForm.productionOrderNo,
      assignment.plan_date,
      assignment.sequence,
      assignment.machine_name,
      assignment.shift
    )
    const existed = result.get(key)
    if (shouldPreferTask(assignment, existed)) {
      result.set(key, assignment)
    }
  })

  draftCellMap.value.forEach(item => {
    const assignment: AssignmentRecord = {
      task_id: Number.MAX_SAFE_INTEGER,
      sequence: item.sequence,
      plan_date: item.plan_date,
      shift: item.shift,
      machine_name: item.machine_name,
      plan_quantity: item.plan_quantity || 0,
      dispatch_status: item.dispatch_status
    }
    result.set(
      buildTaskCellKey(orderForm.productionOrderNo, item.plan_date, item.sequence, item.machine_name, item.shift),
      assignment
    )
  })
  return result
})

function validatePlanContext(showMessage = false) {
  refreshValidationErrors()
  if (validationErrors.value.length > 0) {
    if (showMessage) {
      ElMessage.warning(validationErrors.value[0] || '当前排班条件不完整')
    }
    return false
  }
  return true
}

function objectSpanMethod({ row, columnIndex }: { row: PlanRow; columnIndex: number }) {
  if (columnIndex === 0) {
    return row.isFirstInOrder ? { rowspan: row.orderRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  if (columnIndex === 1 || columnIndex === 2) {
    return row.isFirstInProcess ? { rowspan: row.processRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  if (columnIndex === 3) {
    return row.isFirstInMachine ? { rowspan: row.machineRowSpan, colspan: 1 } : { rowspan: 0, colspan: 0 }
  }
  return undefined
}

function handleMaterialConfirmInDialog() {
  dialogStatusChoice.value = 'pending'
  ElMessage.success('物料已确认到齐 -> 状态已切换为待派工')
}

function confirmCellStatus() {
  if (!cellDialog.sequence) {
    statusDialogVisible.value = false
    return
  }
  const sequence = cellDialog.sequence
  const cellKey = buildDraftCellKey(sequence, cellDialog.dateISO, cellDialog.shift, cellDialog.machineName)
  const existing = draftAssignments[cellKey]
  if (existing && existing.dispatch_status === dialogStatusChoice.value) {
    delete draftAssignments[cellKey]
  } else {
    draftAssignments[cellKey] = {
      key: cellKey,
      sequence,
      plan_date: cellDialog.dateISO,
      shift: cellDialog.shift,
      machine_name: cellDialog.machineName,
      plan_quantity: Number(orderForm.planQuantity) || 0,
      dispatch_status: dialogStatusChoice.value
    }
  }
  statusDialogVisible.value = false
}

function openMachineConfig(row: PlanRow) {
  machineDialog.sequence = row.sequence
  machineDialog.stepName = row.stepName
  machineDialog.stepGroup = row.stepGroup
  machineDialog.selectedMachines = [...(machineAllocations[row.sequence] || [])]
  machineDialogVisible.value = true
}

async function confirmMachineConfig() {
  if (machineDialog.selectedMachines.length === 0) {
    ElMessage.warning('请至少选择一台机台。')
    return
  }
  machineAllocations[machineDialog.sequence] = uniqueStrings(machineDialog.selectedMachines)
  machineDirty.value = true
  const saved = await saveMachineAllocationsIfNeeded(true)
  if (!saved) {
    return
  }
  machineDialogVisible.value = false
  refreshValidationErrors()
  rebuildPlanTable()
  ElMessage.success('机台配置已保存')
}

function handleRemoveMachine(row: PlanRow) {
  if (row.machineName === UNASSIGNED_MACHINE) {
    return
  }

  const currentMachines = machineAllocations[row.sequence] || []

  const hasSavedOnMachine = displayTasks.value.some(
    task => task.sequence === row.sequence && task.machine_name === row.machineName && task.dispatch_status !== 'unplanned'
  )
  const hasDraftOnMachine = Object.values(draftAssignments).some(
    draft => draft.sequence === row.sequence && draft.machine_name === row.machineName
  )
  if (hasSavedOnMachine || hasDraftOnMachine) {
    ElMessage.warning('当前排班已经落在这台机台上，请先切换到别的机台后再删除。')
    return
  }

  machineAllocations[row.sequence] = currentMachines.filter(machine => machine !== row.machineName)
  machineDirty.value = true
  refreshValidationErrors()
  rebuildPlanTable()
}

async function ensureProcessTasks() {
  await processTaskGenerate({
    production_order_no: orderForm.productionOrderNo,
    process_code: orderForm.processCode,
    plan_quantity: Number(orderForm.planQuantity) || 0
  })
  await loadOrderScheduleData()
}

function hasExistingProcessTasks() {
  return displayTasks.value.some(task => Number(task.sequence) > 0)
}

function buildSchedulePayload() {
  return Object.values(draftAssignments)
    .map(draft => {
      const matchedTask = displayTasks.value.find(
        task =>
          task.sequence === draft.sequence &&
          task.taskDateISO === draft.plan_date &&
          task.displayShift === draft.shift &&
          task.machine_name === draft.machine_name
      )
      // Look for a task to update/clone from. We prefer the matched task on the same machine/shift/date.
      // If none, we pick the first task of that sequence as a template.
      const task = matchedTask || displayTasks.value.find(t => t.sequence === draft.sequence)
      if (!task) {
        return null
      }
      return {
        task_id: task.task_id,
        sequence: draft.sequence,
        plan_date: draft.plan_date,
        plan_quantity: draft.plan_quantity,
        shift: draft.shift,
        machine_name: draft.machine_name,
        dispatch_status: draft.dispatch_status
      }
    })
    .filter(Boolean)
}

async function prepareSchedulePayload() {
  let payload = buildSchedulePayload()
  const draftCount = Object.keys(draftAssignments).length

  if (draftCount > 0 && payload.length === 0) {
    await ensureProcessTasks()
    payload = buildSchedulePayload()
  }

  if (draftCount > 0 && payload.length !== draftCount) {
    return {
      ok: false,
      payload,
      message: '排班草稿与可保存任务不一致，请刷新后重试。'
    }
  }

  if (draftCount > 0 && payload.length === 0) {
    return {
      ok: false,
      payload,
      message: '未找到可保存的排班任务，请先生成工序任务。'
    }
  }

  return {
    ok: true,
    payload
  }
}

async function handleSave() {
  const hasDraftChanges = Object.keys(draftAssignments).length > 0
  if (!hasDraftChanges && !machineDirty.value) {
    return true
  }

  try {
    if (!validatePlanContext(true)) {
      return false
    }

    const machineSaved = await saveMachineAllocationsIfNeeded()
    if (!machineSaved) {
      return false
    }

    if (hasDraftChanges) {
      const prepared = await prepareSchedulePayload()
      if (!prepared.ok) {
        ElMessage.warning(prepared.message)
        return false
      }
      const payload = prepared.payload
      const res = await scheduleSave(payload as any)
      if (res.code !== 200) {
        ElMessage.error(res.message || '保存失败')
        return false
      }
    }

    await loadOrderScheduleData()
    const savedMachineMap = await fetchSavedMachines()
    initializeMachineAllocations(savedMachineMap)
    rebuildPlanTable()
    clearDraftAssignments()
    ElMessage.success('保存成功')
    return true
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
    return false
  }
}

const isSubmitting = ref(false)

async function handleConfirmSchedule() {
  if (!orderForm.productionOrderNo) {
    ElMessage.warning('请先选择生产订单')
    return
  }

  if (isSubmitting.value) return
  isSubmitting.value = true

  try {
    const saved = await handleSave()
    if (!saved) return

    const targetDate = orderForm.productionPlanDate || getTodayISO()

    // 始终尝试将未计划的任务转为待派工
    try {
      const hasExistingTasks = hasExistingProcessTasks()
      if (!hasExistingTasks && orderForm.processCode) {
        await ensureProcessTasks()
      }
      await scheduleGenerateToday({ production_order_no: orderForm.productionOrderNo, date: targetDate })
    } catch (e) {
      console.warn('Auto-generate tasks failed:', e)
    }

    try {
      const target = orderOptions.value.find(item => item.value === orderForm.productionOrderNo)
      const orderId = target?.raw?.order_id || target?.raw?.id
      if (!orderId) {
        ElMessage.error('无法找到订单ID，请刷新重试')
        return
      }

      const res = await productionOrderUpdate(orderId, {
        order_status: 'in_production',
        yield_rate: orderForm.yieldRate,
        plan_quantity: orderForm.planQuantity,
        production_plan_date: orderForm.productionPlanDate
      })

      if (res.code === 200) {
        ElMessage.success('排产成功，订单已转入生产中')
        router.push({ name: 'TodayTask', query: { date: targetDate, orderNo: orderForm.productionOrderNo } })
      } else {
        ElMessage.error(res.message || '更新订单状态失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '确认排产报错')
    }
  } finally {
    isSubmitting.value = false
  }
}

async function generateTodayTasks() {
  const todayISO = getTodayISO()
  const hasExistingTasks = hasExistingProcessTasks()
  if (!orderForm.productionOrderNo || !orderForm.processCode) {
    ElMessage.warning('请先选择订单和工艺编码。')
    return
  }

  try {
    if (!validatePlanContext(true)) {
      return
    }

    const machineSaved = await saveMachineAllocationsIfNeeded()
    if (!machineSaved) {
      return
    }

    if (Object.keys(draftAssignments).length > 0) {
      const prepared = await prepareSchedulePayload()
      if (!prepared.ok) {
        ElMessage.warning(prepared.message)
        return
      }
      const payload = prepared.payload
      const res = await scheduleSave(payload as any)
      if (res.code !== 200) {
        ElMessage.error(res.message || '保存并生成任务失败')
        return
      }
      clearDraftAssignments()
    } else {
      if (!hasExistingTasks) {
        await ensureProcessTasks()
      }
    }

    const targetDate = orderForm.productionPlanDate || todayISO
    const res = await scheduleGenerateToday({
      production_order_no: orderForm.productionOrderNo,
      date: targetDate
    })
    if (res.code !== 200) {
      ElMessage.error((res as any).message || '生成今日任务失败')
      return
    }

    // 同时将订单状态更新为生产中
    const target = orderOptions.value.find(item => item.value === orderForm.productionOrderNo)
    const orderId = target?.raw?.order_id || target?.raw?.id
    if (orderId) {
      await productionOrderUpdate(orderId, {
        order_status: 'in_production',
        yield_rate: orderForm.yieldRate,
        plan_quantity: orderForm.planQuantity,
        production_plan_date: targetDate
      })
    }

    ElMessage.success('已生成任务并同步状态')
    router.push({ name: 'TodayTask', query: { date: targetDate, orderNo: orderForm.productionOrderNo } })
  } catch (error: any) {
    ElMessage.error(error.message || '生成今日任务报错')
  }
}

async function loadOrderContext(order: any) {
  syncingOrderContext.value = true
  try {
    const hydratedOrder = await hydrateOrderDetail(order)
    fillOrderForm(hydratedOrder)
    clearDraftAssignments()
    await Promise.allSettled([fetchProcessRoutes(orderForm.processCode), loadOrderScheduleData()])
    const savedMachineMap = await fetchSavedMachines()
    initializeMachineAllocations(savedMachineMap)
    refreshValidationErrors()
    rebuildPlanTable()
    syncScheduleSummary()
  } finally {
    syncingOrderContext.value = false
  }
}

async function selectOrder(
  target: { label: string; value: string; raw: any },
  options: { syncRoute?: boolean } = {}
) {
  const { syncRoute: shouldSyncRoute = true } = options
  currentOrderNo.value = target.value
  rememberOrderNo(target.value)
  if (shouldSyncRoute) {
    await syncRouteOrderNo(target.value)
  }
  await loadOrderContext(target.raw)
}

async function handleOrderChange(orderNo: string | number) {
  const normalizedOrderNo = String(orderNo)
  const target = orderOptions.value.find(item => item.value === normalizedOrderNo)
  if (!target) {
    currentOrderNo.value = normalizedOrderNo
    rememberOrderNo(normalizedOrderNo)
    fillOrderForm({ production_no: normalizedOrderNo })
    clearDraftAssignments()
    processRoutes.value = []
    displayTasks.value = []
    initializeMachineAllocations()
    refreshValidationErrors()
    rebuildPlanTable()
    return
  }
  await selectOrder(target)
}

async function loadOrders() {
  const [orderRes, productRes] = await Promise.all([
    productionOrderUncompleted(),
    getProductList()
  ])
  if (orderRes.code === 200) {
    orderOptions.value = (orderRes.data || []).map((item: any) => ({
      label: item.production_no,
      value: item.production_no,
      raw: item
    }))
  }
  if (productRes.code === 200) {
    productList.value = productRes.data || []
  }

  const queryOrderNo = String(route.query.orderNo || '')
  const rememberedOrderNo = getRememberedOrderNo()
  const targetOrder =
    orderOptions.value.find(item => item.value === queryOrderNo) ||
    orderOptions.value.find(item => item.value === rememberedOrderNo) ||
    orderOptions.value[0]
  if (!targetOrder) {
    return
  }

  await selectOrder(targetOrder)
}

watch(
  () => route.query.orderNo,
  async newOrderNo => {
    const orderNo = String(newOrderNo || '')
    if (!orderNo || orderNo === currentOrderNo.value) {
      return
    }
    const target = orderOptions.value.find(item => item.value === orderNo)
    if (target) {
      await selectOrder(target, { syncRoute: false })
    }
  }
)

watch(
  () => orderForm.processCode,
  async (newCode, oldCode) => {
    if (!newCode || newCode === oldCode || syncingOrderContext.value) {
      return
    }
    clearDraftAssignments()
    await fetchProcessRoutes(newCode)
    const savedMachineMap = await fetchSavedMachines()
    initializeMachineAllocations(savedMachineMap)
    refreshValidationErrors()
    rebuildPlanTable()
  }
)

onMounted(async () => {
  const savedRange = localStorage.getItem('production-plan:date-range')
  if (savedRange) {
    try {
      const parsed = JSON.parse(savedRange)
      if (Array.isArray(parsed) && parsed.length === 2) {
        dateWindowStart.value = parsed[0]
        dateWindowEnd.value = parsed[1]
        planDateRange.value = parsed as [string, string]
      }
    } catch (e) {}
  }
  await loadEquipmentCatalog()
  await loadOrders()
})
</script>

<style scoped>
.production-plan-container {
  min-height: calc(100vh - 64px);
  padding: 20px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}
.page-title-wrap {
  display: flex;
  align-items: center;
}
.page-title {
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
}
.plan-hint {
  display: flex;
  align-items: center;
  padding: 6px 14px;
  background-color: #fdf6ec;
  color: #e6a23c;
  border-radius: 8px;
  font-size: 14px;
}
.plan-hint .el-icon {
  margin-right: 4px;
}
.ml-20 {
  margin-left: 20px;
}
.header-right {
  display: flex;
  align-items: center;
}

.table-actions-bar {
  margin-bottom: 10px;
  display: flex;
  justify-content: flex-start;
}

.plan-table-shell {
  padding: 12px;
  border: 1px solid #dbe5f0;
  border-radius: 16px;
  background: linear-gradient(180deg, #f8fbff 0%, #f4f8fc 100%);
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.85);
}

.plan-actions {
  margin-bottom: 15px;
  display: flex;
  justify-content: flex-end;
}

.process-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 4px;
  text-align: left;
}

.process-seq {
  font-size: 12px;
  color: #7a8ca5;
  margin-top: 6px;
}

.machine-cell {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 0 6px;
  text-align: left;
}

.machine-placeholder {
  color: #8ea0b8;
}

.machine-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

:deep(.schedule-cell) {
  position: relative;
  min-height: 72px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  margin: 4px 2px;
  padding: 10px 8px;
  border-radius: 12px;
  border: 1px solid transparent;
  background: rgba(255, 255, 255, 0.9);
  cursor: pointer;
  transition: background-color 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease, transform 0.2s ease;
}

:deep(.schedule-cell:hover) {
  background: #f8fbff;
  border-color: #b8cbe0;
  box-shadow: 0 8px 18px rgba(80, 121, 158, 0.12);
  transform: translateY(-1px);
}

:deep(.schedule-cell.is-active) {
  background: linear-gradient(180deg, #f4faee 0%, #edf7e4 100%);
  border-color: #c8ddb2;
  box-shadow: 0 4px 12px rgba(129, 184, 84, 0.12);
}

:deep(.schedule-cell.is-draft) {
  background: linear-gradient(180deg, #eff6ff 0%, #e4f0ff 100%);
  border-color: #bfd5f6;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.12);
}

:deep(.schedule-cell.is-unscheduled) {
  background: linear-gradient(180deg, #fff5f5 0%, #fdeaea 100%);
  border-color: #f1c5c5;
  box-shadow: 0 4px 12px rgba(245, 108, 108, 0.1);
}

.task-text {
  font-size: 18px;
  line-height: 1;
  font-weight: 700;
  color: #1f3552;
  letter-spacing: 0.2px;
}

.task-hint {
  font-size: 12px;
  color: #6f85a1;
  line-height: 1.2;
}

.mt-5 { margin-top: 5px; }
.mt-10 { margin-top: 10px; }
.mt-20 { margin-top: 20px; }

.material-alert-box {
  border: 1px solid #fde2e2;
  border-radius: 4px;
  overflow: hidden;
}

.cell-actions-overlay {
  position: absolute;
  bottom: 2px;
  right: 4px;
  display: flex;
  gap: 6px;
  opacity: 0;
  transition: opacity 0.2s;
  background: rgba(255, 255, 255, 0.94);
  padding: 4px 6px;
  border: 1px solid rgba(190, 206, 224, 0.8);
  border-radius: 999px;
  box-shadow: 0 4px 12px rgba(44, 62, 80, 0.08);
  z-index: 10;
}

.schedule-cell:hover .cell-actions-overlay {
  opacity: 1;
}

.action-icon {
  font-size: 14px;
  color: #50799e;
  cursor: pointer;
}

.action-icon:hover {
  color: #2f5d88;
}

:deep(.plan-table) {
  border-radius: 12px;
  overflow: hidden;
}

:deep(.plan-table .el-table__inner-wrapper::before) {
  height: 0;
}

:deep(.plan-table th.el-table__cell) {
  height: 54px;
  padding: 0;
  font-size: 15px;
}

:deep(.plan-table td.el-table__cell) {
  padding: 0;
  background: #ffffff;
}

:deep(.plan-table .el-table__row:hover > td.el-table__cell) {
  background: #f7fbff;
}

:deep(.plan-table .el-table__row--striped td.el-table__cell) {
  background: #fbfdff;
}

:deep(.plan-table .el-table-fixed-column--left),
:deep(.plan-table .el-table-fixed-column--right) {
  background: #f9fbfe;
}

:deep(.plan-table .el-table-fixed-column--left.is-first-column) {
  box-shadow: 6px 0 12px rgba(80, 121, 158, 0.06);
}

:deep(.plan-table .el-tag) {
  border-radius: 999px;
  font-weight: 600;
  letter-spacing: 0.2px;
}

.log-content {
  padding-left: 10px;
}

.log-title {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 4px;
}

.log-operator {
  font-size: 12px;
  color: #909399;
}

.empty-log {
  text-align: center;
  color: #909399;
  padding: 20px 0;
}

:deep(.el-divider--horizontal) {
  margin: 30px 0;
}
</style>

