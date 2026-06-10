﻿﻿﻿﻿﻿<template>
  <div class="material-out-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div>
          <div class="page-title">生产领料</div>
          <div class="page-subtitle">这里负责生产领料；完好未用材料请到材料退库回仓，不良品/损耗不要在这里登记，客户退货也不要走这里。</div>
        </div>
      </div>

      <div v-if="routeTaskContext" class="task-context-card">
        <div class="task-context-header">
          <span class="task-context-title">当前领料上下文</span>
          <el-tag size="small" type="warning" effect="plain">从今日任务带入</el-tag>
        </div>
        <div class="task-context-grid">
          <div class="task-context-item">
            <span class="task-context-label">生产单号</span>
            <span class="task-context-value">{{ routeTaskContext.productionOrderNo || '-' }}</span>
          </div>
          <div class="task-context-item">
            <span class="task-context-label">工序任务</span>
            <span class="task-context-value">{{ routeTaskContext.processName || `任务ID ${routeTaskContext.taskId || '-'}` }}</span>
          </div>
          <div class="task-context-item">
            <span class="task-context-label">关联材料</span>
            <span class="task-context-value">{{ routeTaskContext.materialName || '-' }}</span>
          </div>
          <div class="task-context-item">
            <span class="task-context-label">建议/缺口</span>
            <span class="task-context-value">{{ routeTaskContext.shortageText }}</span>
          </div>
        </div>
      </div>

      <div class="query-section">
        <el-form :model="searchForm" label-width="90px" label-position="right">
          <el-row :gutter="20">
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="规格(mm)">
                <el-select
                  v-model="searchForm.spec"
                  placeholder="请选择或输入规格"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in specOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="材料名称">
                <el-select
                  v-model="searchForm.materialName"
                  placeholder="请选择或输入材料名称"
                  clearable
                  filterable
                  allow-create
                  default-first-option
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in materialNameOptions"
                    :key="item.value"
                    :label="item.label"
                    :value="item.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="材料类型">
                <el-select
                  v-model="searchForm.materialType"
                  placeholder="请选择材料类型"
                  clearable
                  filterable
                  style="width: 100%"
                >
                  <el-option label="原材料" value="raw_material" />
                  <el-option label="主辅材料" value="main_aux_material" />
                  <el-option label="其他" value="other" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="生产单号">
                <el-input
                  v-model="searchForm.productionOrderNo"
                  placeholder="请输入生产单号"
                  clearable
                  @keyup.enter="handleSearch"
                />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row class="mt-20 flex-end">
            <el-button type="primary" class="mobile-full-width" @click="handleSearch">
              查询
            </el-button>
            <el-button class="mobile-full-width" @click="resetSearch">
              重置
            </el-button>
          </el-row>
        </el-form>
      </div>

      <div class="table-section">
        <div class="material-toolbar">
          <div class="material-toolbar-info">
            当前可领用材料 {{ availableRows.length }} 条，已领用记录 {{ outboundRows.length }} 条
          </div>
          <div class="material-toolbar-actions">
            <el-button type="success" @click="openManualOutboundDialog">
              <el-icon><Plus /></el-icon>
              生产领料
            </el-button>
          </div>
        </div>

        <el-table
          v-loading="loading"
          :data="tableData"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center', fontWeight: 'bold' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="materialCode" label="物料编码" width="150" fixed="left" />
          <el-table-column prop="materialName" label="材料名称" width="140" fixed="left" />
          <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
          <el-table-column prop="productType" label="产品类型" width="110" />
          <el-table-column prop="spec" label="规格(mm)" width="140" />
          <el-table-column prop="unit" label="单位" width="80" />
          <el-table-column prop="stockQty" label="当前库存" width="110">
            <template #default="{ row }">
              <b :style="{ color: Number(row.stockQty || 0) <= 0 ? '#f56c6c' : 'inherit' }">{{ row.stockQty }}</b>
            </template>
          </el-table-column>
          <el-table-column label="关联工序/任务" min-width="180">
            <template #default="{ row }">
              <div v-if="row.processName || row.taskId" class="task-link-cell">
                <div>{{ row.processName || '-' }}</div>
                <div class="task-link-subtext">任务ID：{{ row.taskId || '-' }}</div>
              </div>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column label="缺料/建议" min-width="140">
            <template #default="{ row }">
              <span>{{ formatShortageHint(row) }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="sourceInboundNo" label="来源入库单号" width="150" />
          <el-table-column prop="sourceInboundDate" label="来源入库日期" width="120" />
          <el-table-column label="操作" width="170" fixed="right">
            <template #default="{ row }">
              <div class="operation-actions">
                <el-button
                  type="primary"
                  size="small"
                  :disabled="row.rowType !== 'stock' || Number(row.stockQty || 0) <= 0"
                  @click="openOutboundDialog(row)"
                >
                  领用
                </el-button>
                <el-dropdown trigger="click" @command="command => handleRowCommand(command, row)">
                  <el-button size="small" plain>
                    更多<el-icon class="el-icon--right"><ArrowDown /></el-icon>
                  </el-button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item command="return" :disabled="!canReturn(row)">退库</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="outboundNo" label="出库单号" width="150" />
          <el-table-column prop="productionOrderNo" label="生产单号" width="140" />
          <el-table-column prop="outboundQty" label="领用数量" width="100" />
          <el-table-column prop="returnQty" label="退库数量" width="100" />
          <el-table-column prop="returnableQty" label="可退数量" width="100" />
          <el-table-column prop="receiverName" label="领用人" width="100" />
          <el-table-column prop="receiverDepartment" label="领用部门" width="120" />
          <el-table-column prop="outboundBy" label="出库人" width="100" />
          <el-table-column prop="outboundDate" label="出库日期" width="120" />
          <el-table-column prop="returnBy" label="退库人" width="100" />
          <el-table-column prop="returnDate" label="退库日期" width="120" />
          <el-table-column prop="remark" label="备注" min-width="220" />
        </el-table>
      </div>
    </el-card>

    <el-dialog
      v-model="outboundDialogVisible"
      title="材料领用录入"
      width="520px"
      append-to-body
      destroy-on-close
      class="styled-dialog"
    >
      <el-form
        ref="outboundFormRef"
        :model="outboundForm"
        :rules="outboundRules"
        label-width="100px"
        label-position="right"
      >
        <el-form-item label="领用用途" prop="outboundType">
          <el-radio-group v-model="outboundForm.outboundType">
            <el-radio-button
              v-for="item in outboundTypeOptions"
              :key="item.value"
              :label="item.value"
            >
              {{ item.label }}
            </el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="生产单号" prop="productionOrderNo">
          <el-input
            v-model="outboundForm.productionOrderNo"
            :disabled="!isProductionOutbound"
            :placeholder="isProductionOutbound ? '请输入关联的生产单号' : '非生产领用无需填写生产单号'"
          />
        </el-form-item>
        <el-form-item v-if="isProductionOutbound" label="工序任务">
          <el-select
            v-model="outboundForm.taskId"
            clearable
            filterable
            placeholder="可按工序任务带出建议领料量"
            style="width: 100%"
            @change="handleRequirementChange"
          >
            <el-option
              v-for="item in requirementOptions"
              :key="`${item.taskId}-${item.materialId || 0}`"
              :label="item.materialId > 0 ? `${item.processName} / ${item.materialName} / 建议 ${item.requiredQty}${item.unit}` : `${item.processName}${buildNoRequirementSuffix(item)}`"
              :value="item.taskId"
            />
          </el-select>
        </el-form-item>
        <el-form-item v-if="isProductionOutbound && selectedRequirementSummary" label="任务说明">
          <div class="requirement-summary-card">
            <div class="requirement-summary-line">工序：{{ selectedRequirementSummary.processName || '-' }}</div>
            <div class="requirement-summary-line">材料：{{ selectedRequirementSummary.materialName || '-' }}</div>
            <div class="requirement-summary-line">建议领料：{{ selectedRequirementSummary.requiredQty }}{{ selectedRequirementSummary.unit }}</div>
            <div v-if="selectedRequirementSummary.shortageQty > 0" class="requirement-summary-line is-warning">当前缺口：{{ selectedRequirementSummary.shortageQty }}{{ selectedRequirementSummary.unit }}</div>
          </div>
        </el-form-item>
        <el-form-item label="领用材料" prop="materialId">
          <el-select
            v-model="outboundForm.materialId"
            filterable
            placeholder="请选择库存材料"
            style="width: 100%"
            :disabled="Boolean(currentRow)"
            @change="handleMaterialChange"
          >
            <el-option
              v-for="item in stockOptions"
              :key="item.id"
              :label="`${item.materialName} (${item.spec || '无规格'}) - 库存: ${item.currentStock ?? item.stockQty ?? 0}`"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="当前库存">
          <el-input :model-value="selectedMaterialStock" disabled>
            <template #append>{{ selectedMaterialUnit }}</template>
          </el-input>
        </el-form-item>
        <el-form-item label="领料数量" prop="outboundQty">
          <el-input-number
            v-model="outboundForm.outboundQty"
            :min="0.01"
            :max="selectedMaterialStock > 0 ? selectedMaterialStock : 999999"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-alert
          v-if="isProductionOutbound && insufficientContext"
          type="warning"
          show-icon
          :closable="false"
          class="mb-12"
          :title="insufficientContext"
        />
        <el-form-item label="领料人" prop="receiverName">
          <el-input
            v-if="isProductionOutbound"
            v-model="outboundForm.receiverName"
            disabled
            placeholder="生产领料默认登记"
          />
          <el-select
            v-else
            v-model="outboundForm.receiverName"
            filterable
            allow-create
            clearable
            default-first-option
            placeholder="请输入或选择领料人"
            style="width: 100%"
          >
            <el-option
              v-for="item in filteredReceiverOptions"
              :key="item.id"
              :label="item.teamName ? `${item.name} (${item.teamName})` : item.name"
              :value="item.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="领用部门" prop="receiverDepartment">
          <el-select
            v-model="outboundForm.receiverDepartment"
            filterable
            allow-create
            clearable
            default-first-option
            placeholder="请输入或选择领用部门"
            style="width: 100%"
          >
            <el-option
              v-for="item in departmentOptions"
              :key="item"
              :label="item"
              :value="item"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="outboundDialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitting" @click="submitOutbound">确认领用</el-button>
        </div>
      </template>
    </el-dialog>

    <el-dialog
      v-model="returnDialogVisible"
      title="材料退库录入"
      width="460px"
      append-to-body
      destroy-on-close
      class="styled-dialog"
    >
      <el-form :model="returnForm" label-width="100px" label-position="right">
        <el-form-item label="材料名称">
          <el-input :model-value="currentRow?.materialName" disabled />
        </el-form-item>
        <el-form-item label="出库单号">
          <el-input :model-value="currentRow?.outboundNo" disabled />
        </el-form-item>
        <el-form-item label="可退数量">
          <el-input :model-value="currentRow?.returnableQty || 0" disabled>
            <template #append>{{ currentRow?.unit || '' }}</template>
          </el-input>
        </el-form-item>
        <el-form-item label="退库数量" required>
          <el-input-number
            v-model="returnForm.returnQty"
            :min="0.01"
            :max="Number(currentRow?.returnableQty || 999999)"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="退库人">
          <el-input v-model="returnForm.returnBy" placeholder="请输入退库人" />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="returnDialogVisible = false">取消</el-button>
          <el-button type="danger" :loading="submitting" @click="submitReturn">确认退库</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowDown, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import { getEmployeeList } from '@/api/employee'
import { materialOutList, materialReturn, materialStockList, materialUse } from '@/api/material'
import { processTaskList } from '@/api/processTask'
import { getTeamList } from '@/api/team'
import { normalizeAssignedEmployees } from '@/utils/employee'

const DEFAULT_RECEIVER_DEPARTMENT = '生产部'
const DEFAULT_OUTBOUND_TYPE = 'production'
const DEFAULT_PRODUCTION_RECEIVER_NAME = '生产领料'

const route = useRoute()
const router = useRouter()

const outboundTypeOptions = [
  { label: '生产领料', value: 'production' },
  { label: '普通领用', value: 'receive_use' }
]

interface TeamOption {
  team_id: number
  team_name: string
}

interface EmployeeOption {
  id: number
  name: string
  teamId?: number
  teamName?: string
}

interface SelectOption {
  label: string
  value: string
}

interface MaterialRow {
  id: number
  materialId: number
  outboundId?: number
  materialCode: string
  materialCategory: string
  materialCategoryLabel: string
  productType: string
  materialName: string
  spec: string
  unit: string
  stockQty: number
  sourceInboundNo: string
  sourceInboundDate: string
  sourceInboundId?: number
  outboundNo: string
  outboundType?: string
  outboundTypeLabel?: string
  productionOrderNo: string
  taskId?: number
  processName?: string
  requiredQty?: number
  shortageQty?: number
  outboundQty: number | string
  returnQty: number | string
  returnableQty: number
  receiverName: string
  receiverDepartment: string
  outboundBy: string
  outboundDate: string
  returnBy: string
  returnDate: string
  remark: string
  rowType: 'stock' | 'outbound'
}

interface MaterialRequirementItem {
  taskId: number
  processName: string
  materialId: number
  materialCode: string
  materialName: string
  specification: string
  unit: string
  requiredQty: number
  sequence: number
  machineName: string
}

interface RouteShortagePrefill {
  materialId?: number
  shortageQty?: number
}

const searchForm = reactive({
  materialName: '',
  materialType: '',
  spec: '',
  productionOrderNo: ''
})

const tableData = ref<MaterialRow[]>([])
const stockOptions = ref<any[]>([])
const availableRows = ref<MaterialRow[]>([])
const outboundRows = ref<MaterialRow[]>([])
const requirementOptions = ref<MaterialRequirementItem[]>([])
const routeShortagePrefill = ref<RouteShortagePrefill | null>(null)
const loading = ref(false)
const outboundDialogVisible = ref(false)
const returnDialogVisible = ref(false)
const submitting = ref(false)
const outboundFormRef = ref<FormInstance>()
const teamOptions = ref<TeamOption[]>([])
const employeeOptions = ref<EmployeeOption[]>([])
const currentRow = ref<MaterialRow | null>(null)

const outboundForm = reactive({
  outboundType: DEFAULT_OUTBOUND_TYPE,
  productionOrderNo: '',
  taskId: undefined as number | undefined,
  materialId: undefined as number | undefined,
  outboundQty: 0,
  receiverName: '',
  receiverDepartment: DEFAULT_RECEIVER_DEPARTMENT
})

const returnForm = reactive({
  returnQty: 0,
  returnBy: ''
})

const validateProductionOrderNo = (_rule: any, value: string, callback: (error?: Error) => void) => {
  if (isProductionOutbound.value && !String(value || '').trim()) {
    callback(new Error('请输入生产单号'))
    return
  }
  callback()
}

const outboundRules = reactive<FormRules>({
  productionOrderNo: [{ validator: validateProductionOrderNo, trigger: 'blur' }],
  materialId: [{ required: true, message: '请选择领用材料', trigger: 'change' }],
  outboundQty: [{ required: true, message: '请输入领料数量', trigger: 'blur' }],
  receiverName: [{ required: true, message: '请选择或输入领料人', trigger: 'change' }],
  receiverDepartment: [{ required: true, message: '请选择或输入领用部门', trigger: 'change' }]
})

const selectedMaterialStock = computed(() => {
  const target = stockOptions.value.find(item => Number(item.id) === outboundForm.materialId)
  return Number(target?.currentStock ?? target?.stockQty ?? 0)
})

const selectedMaterialUnit = computed(() => {
  const target = stockOptions.value.find(item => Number(item.id) === outboundForm.materialId)
  return target?.unit || ''
})

const materialNameOptions = computed(() => buildOptions(stockOptions.value.map(item => item.materialName)))
const specOptions = computed(() => buildOptions(stockOptions.value.map(item => item.spec || item.specification)))
const isProductionOutbound = computed(() => outboundForm.outboundType === 'production')
const selectedRequirement = computed(() => getSelectedRequirement())
const selectedRequirementSummary = computed(() => {
  const requirement = selectedRequirement.value
  if (!requirement) {
    return null
  }
  return {
    ...requirement,
    shortageQty: Number(routeShortagePrefill.value?.shortageQty || 0)
  }
})
const routeTaskContext = computed(() => {
  const productionOrderNo = String(route.query.productionOrderNo || '').trim()
  const taskId = Number(route.query.taskId || outboundForm.taskId || 0)
  const materialId = Number(route.query.materialId || outboundForm.materialId || 0)
  const shortageQty = Number(route.query.shortageQty || routeShortagePrefill.value?.shortageQty || 0)
  const matched = requirementOptions.value.find(item => {
    if (taskId > 0 && item.taskId !== taskId) {
      return false
    }
    if (materialId > 0 && item.materialId !== materialId) {
      return false
    }
    return true
  }) || null
  if (!productionOrderNo && !matched && taskId <= 0 && materialId <= 0) {
    return null
  }
  return {
    productionOrderNo,
    taskId: matched?.taskId || (taskId > 0 ? taskId : undefined),
    processName: matched?.processName || '',
    materialName: matched ? `${matched.materialName}${matched.specification ? ` / ${matched.specification}` : ''}` : '',
    shortageText: shortageQty > 0
      ? `缺 ${shortageQty}${matched?.unit || selectedMaterialUnit.value || ''}`
      : matched
        ? `建议 ${matched.requiredQty}${matched.unit}`
        : '-'
  }
})
const insufficientContext = computed(() => {
  if (!isProductionOutbound.value) {
    return ''
  }
  if (!String(outboundForm.productionOrderNo || '').trim()) {
    return '生产领料必须先关联生产单号。'
  }
  if (!outboundForm.taskId) {
    return '当前领料未关联到具体工序任务，库存不足时系统只能提示失败，建议先从“今日任务 → 物料检查”进入。'
  }
  if (selectedMaterialStock.value < Number(outboundForm.outboundQty || 0)) {
    return `当前库存仅 ${selectedMaterialStock.value}${selectedMaterialUnit.value || ''}，本次领料将自动转为待料并保留缺口。`
  }
  return ''
})

const departmentOptions = computed(() => {
  const options = new Set<string>()
  options.add(DEFAULT_RECEIVER_DEPARTMENT)
  for (const item of teamOptions.value) {
    const teamName = String(item.team_name || '').trim()
    if (teamName) {
      options.add(teamName)
    }
  }
  return Array.from(options)
})

const normalizeDepartmentName = (value: string) =>
  String(value || '')
    .trim()
    .replace(/\s+/g, '')
    .replace(/(部门|班组|组)$/u, '')

const getDepartmentMatchScore = (department: string, teamName: string) => {
  const normalizedDepartment = normalizeDepartmentName(department)
  const normalizedTeamName = normalizeDepartmentName(teamName)

  if (!normalizedDepartment || !normalizedTeamName) {
    return -1
  }
  if (normalizedDepartment === normalizedTeamName) {
    return 1000
  }
  if (normalizedTeamName.startsWith(normalizedDepartment)) {
    return 800 - (normalizedTeamName.length - normalizedDepartment.length)
  }
  if (normalizedDepartment.startsWith(normalizedTeamName)) {
    return 600 - (normalizedDepartment.length - normalizedTeamName.length)
  }
  if (normalizedTeamName.includes(normalizedDepartment) || normalizedDepartment.includes(normalizedTeamName)) {
    return 400
  }
  return -1
}

const getMatchedReceiverOptions = (department: string) => {
  const matches = employeeOptions.value
    .map(item => ({
      item,
      score: getDepartmentMatchScore(department, item.teamName || '')
    }))
    .filter(item => item.score >= 0)

  if (matches.length === 0) {
    return [] as EmployeeOption[]
  }

  const bestScore = Math.max(...matches.map(item => item.score))
  return matches.filter(item => item.score === bestScore).map(item => item.item)
}

const filteredReceiverOptions = computed(() => {
  const matches = getMatchedReceiverOptions(outboundForm.receiverDepartment)
  return matches.length > 0 ? matches : employeeOptions.value
})

const getOutboundTypeLabel = (value: string) =>
  outboundTypeOptions.find(item => item.value === value)?.label || value || ''

const normalizeDate = (value: unknown) => {
  if (!value) return ''
  const date = new Date(value as string)
  return Number.isNaN(date.getTime()) ? '' : date.toISOString().slice(0, 10)
}

const buildOptions = (values: unknown[]): SelectOption[] => {
  const options = new Set<string>()
  values.forEach(value => {
    const text = String(value || '').trim()
    if (text) {
      options.add(text)
    }
  })
  return Array.from(options).map(value => ({ label: value, value }))
}

const parseTaskId = (remark: string) => {
  const match = String(remark || '').match(/任务ID[:：]\s*(\d+)/)
  return match ? Number(match[1]) : undefined
}

const parseProcessName = (remark: string) => {
  const match = String(remark || '').match(/工序[:：]\s*([^；;,，]+)/)
  return match?.[1]?.trim() || ''
}

const parseRequiredQty = (remark: string) => {
  const match = String(remark || '').match(/建议领料[:：]\s*(\d+(?:\.\d+)?)/)
  return match ? Number(match[1]) : undefined
}

const mapStockRow = (row: any): MaterialRow => ({
  id: Number(row.id || 0),
  materialId: Number(row.id || row.materialId || 0),
  materialCode: row.materialCode || '',
  materialCategory: row.materialCategory || '',
  materialCategoryLabel: row.materialCategoryLabel || row.materialType || '',
  productType: row.productType || '',
  materialName: row.materialName || '',
  spec: row.spec || row.specification || '',
  unit: row.unit || '',
  stockQty: Number(row.currentStock ?? row.stockQty ?? 0),
  sourceInboundNo: row.inboundNo || '',
  sourceInboundDate: normalizeDate(row.inboundDate || row.date),
  outboundNo: '',
  outboundType: '',
  outboundTypeLabel: '',
  productionOrderNo: '',
  taskId: undefined,
  processName: '',
  requiredQty: undefined,
  shortageQty: undefined,
  outboundQty: '',
  returnQty: '',
  returnableQty: 0,
  receiverName: '',
  receiverDepartment: '',
  outboundBy: '',
  outboundDate: '',
  returnBy: '',
  returnDate: '',
  remark: row.remark || '',
  rowType: 'stock'
})

const mapOutboundRow = (row: any): MaterialRow => {
  const outboundQty = Number(row.outboundQty || 0)
  const returnQty = Number(row.returnQty || 0)
  const requirement = requirementOptions.value.find(item => {
    if (Number(item.taskId) > 0 && Number(item.taskId) === Number(row.taskId || parseTaskId(row.remark))) {
      return Number(item.materialId) === Number(row.materialId || 0)
    }
    return false
  }) || null

  return {
    id: Number(row.id || 0),
    materialId: Number(row.materialId || 0),
    outboundId: Number(row.id || row.outboundId || 0),
    materialCode: row.materialCode || '',
    materialCategory: row.materialCategory || '',
    materialCategoryLabel: row.materialCategoryLabel || row.materialType || '',
    productType: row.productType || '',
    materialName: row.materialName || '',
    spec: row.spec || row.specification || '',
    unit: row.unit || '',
    stockQty: Number(row.stockQty ?? row.afterStockQty ?? 0),
    sourceInboundNo: row.sourceInboundNo || row.inboundNo || '',
    sourceInboundDate: normalizeDate(row.sourceInboundDate || row.inboundDate),
    sourceInboundId: row.sourceInboundId,
    outboundNo: row.outboundNo || '',
    outboundType: row.outboundType || '',
    outboundTypeLabel: row.outboundTypeLabel || getOutboundTypeLabel(row.outboundType || ''),
    productionOrderNo: row.productionOrderNo || parseProductionOrderNo(row.remark),
    taskId: Number(row.taskId || parseTaskId(row.remark) || 0) || undefined,
    processName: row.processName || parseProcessName(row.remark) || requirement?.processName || '',
    requiredQty: Number(row.requiredQty || parseRequiredQty(row.remark) || requirement?.requiredQty || 0) || undefined,
    shortageQty: Number(row.shortageQty || 0) || undefined,
    outboundQty,
    returnQty,
    returnableQty: Math.max(outboundQty - returnQty, 0),
    receiverName: row.receiverName || row.receiver || '',
    receiverDepartment: row.receiverDepartment || '',
    outboundBy: row.outboundBy || row.operator || row.outboundPerson || '',
    outboundDate: normalizeDate(row.outboundDate),
    returnBy: row.returnBy || row.returnOperator || '',
    returnDate: normalizeDate(row.returnDate),
    remark: row.remark || '',
    rowType: 'outbound'
  }
}

const parseProductionOrderNo = (remark: string) => {
  const match = String(remark || '').match(/生产单号[:：]\s*([^\s,，]+)/)
  return match?.[1] || ''
}

const syncReceiverName = (force = false) => {
  if (outboundForm.outboundType === 'production') {
    outboundForm.receiverName = DEFAULT_PRODUCTION_RECEIVER_NAME
    return
  }

  const matches = getMatchedReceiverOptions(outboundForm.receiverDepartment)

  if (matches.length === 0) {
    if (force) {
      outboundForm.receiverName = ''
    }
    return
  }

  const firstMatch = matches[0]
  if (firstMatch && (force || !matches.some(item => item.name === outboundForm.receiverName))) {
    outboundForm.receiverName = firstMatch.name
  }
}

const resetOutboundForm = () => {
  outboundForm.outboundType = DEFAULT_OUTBOUND_TYPE
  outboundForm.productionOrderNo = searchForm.productionOrderNo
  outboundForm.taskId = undefined
  outboundForm.materialId = undefined
  outboundForm.outboundQty = 0
  outboundForm.receiverName = DEFAULT_PRODUCTION_RECEIVER_NAME
  outboundForm.receiverDepartment = DEFAULT_RECEIVER_DEPARTMENT
}

const resetReturnForm = () => {
  returnForm.returnQty = 0
  returnForm.returnBy = ''
}

const loadBasicOptions = async () => {
  const [teamResult, employeeResult] = await Promise.allSettled([
    getTeamList(),
    getEmployeeList()
  ])

  if (teamResult.status === 'fulfilled' && teamResult.value.code === 200) {
    teamOptions.value = teamResult.value.data || []
  } else {
    teamOptions.value = []
  }

  if (employeeResult.status === 'fulfilled' && employeeResult.value.code === 200) {
    employeeOptions.value = normalizeAssignedEmployees(employeeResult.value.data || []) as EmployeeOption[]
  } else {
    employeeOptions.value = []
  }

  syncReceiverName(true)
}

const buildNoRequirementSuffix = (item: MaterialRequirementItem) => {
  const parts: string[] = []
  if (item.sequence > 0) parts.push(`工序序号${item.sequence}`)
  if (item.machineName) parts.push(`机台${item.machineName}`)
  return parts.length > 0 ? `（${parts.join('，')}；需先维护物料需求）` : '（需先维护物料需求）'
}

const buildRequirementOptions = (tasks: any[]) => {
  const result: MaterialRequirementItem[] = []
  tasks.forEach(task => {
    const taskId = Number(task?.taskId || task?.task_id || 0)
    if (!taskId) return
    const processName = String(task?.stepName || task?.step_name || task?.processName || task?.process_name || `工序${taskId}`)
    const sequence = Number(task?.sequence || 0)
    const machineName = String(task?.machineName || task?.machine_name || '')
    const requirements = Array.isArray(task?.materialRequirements)
      ? task.materialRequirements
      : Array.isArray(task?.material_requirements)
        ? task.material_requirements
        : []
    // 即使没有物料需求记录，也至少展示一条任务选项（用于关联工序）
    if (requirements.length === 0) {
      result.push({
        taskId,
        processName,
        materialId: 0,
        materialCode: '',
        materialName: '(无物料需求记录)',
        specification: '',
        unit: '',
        requiredQty: 0,
        sequence,
        machineName
      })
      return
    }
    requirements.forEach((item: any) => {
      result.push({
        taskId,
        processName,
        materialId: Number(item?.materialId || item?.material_id || 0),
        materialCode: String(item?.materialCode || item?.material_code || ''),
        materialName: String(item?.materialName || item?.material_name || ''),
        specification: String(item?.specification || ''),
        unit: String(item?.unit || ''),
        requiredQty: Number(item?.requiredQty || item?.required_qty || 0),
        sequence,
        machineName
      })
    })
  })
  return result.filter(item => item.taskId > 0)
}

const loadRequirementOptions = async () => {
  const productionOrderNo = String(outboundForm.productionOrderNo || '').trim()
  if (!productionOrderNo) {
    requirementOptions.value = []
    return
  }
  try {
    const res = await processTaskList({ production_order_no: productionOrderNo, date: new Date().toISOString().slice(0, 10) })
    if (res.code === 200 && Array.isArray(res.data)) {
      requirementOptions.value = buildRequirementOptions(res.data)
      return
    }
  } catch (_) {}
  requirementOptions.value = []
}

const syncOutboundFormFromRoute = () => {
  const routeOrderNo = String(route.query.productionOrderNo || '').trim()
  const routeTaskId = Number(route.query.taskId || 0)
  const routeMaterialId = Number(route.query.materialId || 0)
  const routeShortageQty = Number(route.query.shortageQty || 0)
  if (routeOrderNo) {
    searchForm.productionOrderNo = routeOrderNo
    outboundForm.productionOrderNo = routeOrderNo
  }
  if (routeTaskId > 0) {
    outboundForm.taskId = routeTaskId
  }
  if (routeMaterialId > 0) {
    outboundForm.materialId = routeMaterialId
  }
  routeShortagePrefill.value = routeMaterialId > 0 || routeShortageQty > 0
    ? {
      materialId: routeMaterialId > 0 ? routeMaterialId : undefined,
      shortageQty: routeShortageQty > 0 ? routeShortageQty : undefined
    }
    : null
}

const openManualOutboundDialog = async () => {
  currentRow.value = null
  resetOutboundForm()
  syncOutboundFormFromRoute()
  await Promise.all([loadBasicOptions(), loadRequirementOptions()])
  if (outboundForm.taskId) {
    handleRequirementChange()
  }
  outboundDialogVisible.value = true
}

const openOutboundDialog = async (row: MaterialRow) => {
  currentRow.value = row
  resetOutboundForm()
  outboundForm.materialId = row.materialId
  if (row.productionOrderNo) {
    outboundForm.productionOrderNo = row.productionOrderNo
  }
  if (row.taskId) {
    outboundForm.taskId = row.taskId
  }
  outboundForm.outboundQty = 0
  await Promise.all([loadBasicOptions(), loadRequirementOptions()])
  if (outboundForm.taskId) {
    handleRequirementChange()
  }
  outboundDialogVisible.value = true
}

const openReturnDialog = (row: MaterialRow) => {
  currentRow.value = row
  resetReturnForm()
  returnForm.returnQty = Number(row.returnableQty || 0)
  returnDialogVisible.value = true
}

const canReturn = (row: MaterialRow) => Boolean(row.outboundId) && Number(row.returnableQty || 0) > 0

const handleRowCommand = (command: string, row: MaterialRow) => {
  if (command === 'return' && canReturn(row)) {
    openReturnDialog(row)
  }
}

const getSelectedRequirement = () => {
  if (!outboundForm.taskId || !outboundForm.materialId) {
    return null
  }
  return requirementOptions.value.find(item => item.taskId === outboundForm.taskId && item.materialId === outboundForm.materialId) || null
}

const applyRequirementSuggestion = () => {
  const requirement = getSelectedRequirement()
  if (!requirement) {
    return
  }
  const shortageQty = Number(routeShortagePrefill.value?.shortageQty || 0)
  outboundForm.outboundQty = shortageQty > 0 ? shortageQty : Number(requirement.requiredQty || 0)
}

const handleRequirementChange = () => {
  const requirement = requirementOptions.value.find(item => {
    if (outboundForm.taskId && item.taskId !== outboundForm.taskId) {
      return false
    }
    if (outboundForm.materialId && item.materialId > 0 && item.materialId !== outboundForm.materialId) {
      return false
    }
    return true
  }) || null
  if (!requirement) {
    return
  }
  outboundForm.taskId = requirement.taskId
  if (requirement.materialId > 0) {
    outboundForm.materialId = requirement.materialId
  }
  applyRequirementSuggestion()
}

const handleMaterialChange = () => {
  if (isProductionOutbound.value && outboundForm.taskId) {
    applyRequirementSuggestion()
    return
  }
  outboundForm.outboundQty = 0
}

const formatShortageHint = (row: MaterialRow) => {
  if (Number(row.shortageQty || 0) > 0) {
    return `缺 ${row.shortageQty}${row.unit || ''}`
  }
  if (Number(row.requiredQty || 0) > 0) {
    return `建议 ${row.requiredQty}${row.unit || ''}`
  }
  return '-'
}

const submitOutbound = async () => {
  if (!outboundFormRef.value) return

  await outboundFormRef.value.validate(async valid => {
    if (!valid) return

    submitting.value = true
    try {
      const productionOrderNo = outboundForm.productionOrderNo.trim()
      const selectedRequirementValue = getSelectedRequirement()
      const payload = {
        taskId: isProductionOutbound.value ? Number(outboundForm.taskId || route.query.taskId || 0) : 0,
        materialId: outboundForm.materialId!,
        sourceInboundId: currentRow.value?.sourceInboundId,
        productionOrderNo: isProductionOutbound.value ? productionOrderNo : '',
        shortageQty: Number(route.query.shortageQty || 0),
        outboundQty: outboundForm.outboundQty,
        receiverName: outboundForm.receiverName,
        receiverDepartment: outboundForm.receiverDepartment,
        remark: isProductionOutbound.value
          ? `生产领料；生产单号: ${productionOrderNo}${selectedRequirementValue ? `；任务ID: ${selectedRequirementValue.taskId}；工序: ${selectedRequirementValue.processName}；建议领料: ${selectedRequirementValue.requiredQty}${selectedRequirementValue.unit}` : ''}`
          : `普通领用；领用部门: ${outboundForm.receiverDepartment}`,
        outboundType: outboundForm.outboundType
      }
      const res = await materialUse(payload)
      if (res.code === 200) {
        const createdOutboundNo = String(res.data?.outboundNo || res.data?.outbound_no || '')
        ElMessage.success('领料出库成功')
        outboundDialogVisible.value = false
        await fetchList()
        if (isProductionOutbound.value && createdOutboundNo) {
          router.push({
            name: 'MaterialReturn',
            query: {
              productionOrderNo,
              outboundType: 'production',
              outboundNo: createdOutboundNo
            }
          })
          return
        }
      } else {
        ElMessage.error(res.message || '领料出库失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '系统错误')
    } finally {
      submitting.value = false
    }
  })
}

const submitReturn = async () => {
  if (!currentRow.value?.outboundId) {
    ElMessage.warning('当前记录缺少出库单，无法退库')
    return
  }
  if (!returnForm.returnQty) {
    ElMessage.warning('请填写退库数量')
    return
  }

  submitting.value = true
  try {
    const res = await materialReturn({
      outboundId: currentRow.value.outboundId,
      returnQty: returnForm.returnQty,
      returnBy: returnForm.returnBy
    })
    if (res.code === 200) {
      ElMessage.success('退库成功')
      returnDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '退库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '退库报错')
  } finally {
    submitting.value = false
  }
}

const fetchList = async () => {
  loading.value = true
  try {
    const stockParams = {
      materialName: searchForm.materialName,
      materialType: searchForm.materialType,
      spec: searchForm.spec
    }
    const outboundParams = {
      ...stockParams,
      productionOrderNo: searchForm.productionOrderNo
    }

    if (searchForm.productionOrderNo) {
      await loadRequirementOptions()
    }

    const [stockRes, outboundRes] = await Promise.all([
      materialStockList(stockParams),
      materialOutList(outboundParams)
    ])

    if (stockRes.code !== 200) {
      ElMessage.error(stockRes.message || '获取库存列表失败')
      stockOptions.value = []
      availableRows.value = []
    } else {
      stockOptions.value = stockRes.data || []
      availableRows.value = (stockRes.data || [])
        .map(mapStockRow)
        .filter((row: MaterialRow) => Number(row.stockQty || 0) > 0)
        .map((row: MaterialRow) => {
          const matched = routeTaskContext.value && Number(routeTaskContext.value.taskId || 0) > 0 && Number(route.query.materialId || 0) === Number(row.materialId)
            ? requirementOptions.value.find(item => Number(item.taskId) === Number(routeTaskContext.value?.taskId || 0) && Number(item.materialId) === Number(row.materialId))
            : null
          if (matched) {
            row.productionOrderNo = routeTaskContext.value?.productionOrderNo || ''
            row.taskId = matched.taskId
            row.processName = matched.processName
            row.requiredQty = matched.requiredQty
            row.shortageQty = Number(route.query.shortageQty || 0) || undefined
          }
          return row
        })
    }

    if (outboundRes.code !== 200) {
      ElMessage.error(outboundRes.message || '获取领用记录失败')
      outboundRows.value = []
    } else {
      outboundRows.value = (outboundRes.data || []).map(mapOutboundRow)
    }

    tableData.value = [...availableRows.value, ...outboundRows.value]
  } catch (error: any) {
    ElMessage.error(error.message || '获取材料领用数据报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const resetSearch = () => {
  searchForm.materialName = ''
  searchForm.materialType = ''
  searchForm.spec = ''
  searchForm.productionOrderNo = ''
  fetchList()
}

watch(
  () => outboundForm.receiverDepartment,
  () => {
    syncReceiverName()
  }
)

watch(
  () => outboundForm.productionOrderNo,
  () => {
    if (isProductionOutbound.value) {
      loadRequirementOptions()
    }
  }
)

watch(
  () => outboundForm.outboundType,
  value => {
    if (value === 'production') {
      outboundForm.receiverDepartment = DEFAULT_RECEIVER_DEPARTMENT
      outboundForm.receiverName = DEFAULT_PRODUCTION_RECEIVER_NAME
      loadRequirementOptions()
    } else {
      outboundForm.productionOrderNo = ''
      outboundForm.taskId = undefined
      requirementOptions.value = []
      syncReceiverName(true)
    }
    outboundFormRef.value?.clearValidate('productionOrderNo')
  }
)

onMounted(() => {
  syncOutboundFormFromRoute()
  fetchList()
  if (route.query.productionOrderNo) {
    openManualOutboundDialog()
  }
})
</script>

<style scoped>
.material-out-container {
  padding: 20px;
  background-color: var(--page-bg);
  min-height: calc(100vh - 64px);
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22px;
}

.page-title {
  padding-left: 14px;
  font-size: 22px;
  font-weight: 700;
  line-height: 1.2;
  color: #1f2d3d;
  border-left: 4px solid #4f7da5;
}

.query-section {
  margin-bottom: 24px;
  padding: 20px 24px;
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  border-radius: 10px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.table-section {
  margin-top: 20px;
}

.task-context-card {
  margin-bottom: 16px;
  padding: 14px 16px;
  border: 1px solid #f3d19e;
  border-radius: 8px;
  background: #fff9eb;
}

.task-context-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.task-context-title {
  font-weight: 600;
  color: #8a5a00;
}

.task-context-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 10px 16px;
}

.task-context-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.task-context-label {
  font-size: 12px;
  color: #909399;
}

.task-context-value {
  color: #303133;
  font-weight: 500;
}

.material-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 15px;
  padding: 12px 16px;
  background: #f8fafc;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
}

.material-toolbar-info {
  color: #606266;
  font-size: 14px;
}

.task-link-cell {
  line-height: 1.5;
}

.task-link-subtext {
  font-size: 12px;
  color: #909399;
}

.requirement-summary-card {
  width: 100%;
  padding: 10px 12px;
  border-radius: 6px;
  background: #f8fafc;
  border: 1px solid #e5e7eb;
}

.requirement-summary-line {
  line-height: 1.8;
  color: #303133;
}

.requirement-summary-line.is-warning {
  color: #e6a23c;
  font-weight: 600;
}

.mb-12 {
  margin-bottom: 12px;
}
</style>
