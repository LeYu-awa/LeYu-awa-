﻿<template>
  <div class="material-out-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title">材料领用</div>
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
          <el-table-column prop="remark" label="备注" min-width="160" />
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
        <el-form-item label="领料人" prop="receiverName">
          <el-select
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
import { ArrowDown, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import { getEmployeeList } from '@/api/employee'
import { materialOutList, materialReturn, materialStockList, materialUse } from '@/api/material'
import { getTeamList } from '@/api/team'
import { normalizeAssignedEmployees } from '@/utils/employee'

const DEFAULT_RECEIVER_DEPARTMENT = '生产部'
const DEFAULT_OUTBOUND_TYPE = 'production'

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
  outboundForm.materialId = undefined
  outboundForm.outboundQty = 0
  outboundForm.receiverName = ''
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

const openManualOutboundDialog = async () => {
  currentRow.value = null
  resetOutboundForm()
  await loadBasicOptions()
  outboundDialogVisible.value = true
}

const openOutboundDialog = async (row: MaterialRow) => {
  currentRow.value = row
  resetOutboundForm()
  outboundForm.materialId = row.materialId
  outboundForm.outboundQty = 0
  await loadBasicOptions()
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

const handleMaterialChange = () => {
  outboundForm.outboundQty = 0
}

const submitOutbound = async () => {
  if (!outboundFormRef.value) return

  await outboundFormRef.value.validate(async valid => {
    if (!valid) return

    submitting.value = true
    try {
      const payload = {
        materialId: outboundForm.materialId!,
        sourceInboundId: currentRow.value?.sourceInboundId,
        productionOrderNo: isProductionOutbound.value ? outboundForm.productionOrderNo.trim() : '',
        outboundQty: outboundForm.outboundQty,
        receiverName: outboundForm.receiverName,
        receiverDepartment: outboundForm.receiverDepartment,
        remark: isProductionOutbound.value ? `生产单号: ${outboundForm.productionOrderNo.trim()}` : '',
        outboundType: outboundForm.outboundType
      }
      const res = await materialUse(payload)
      if (res.code === 200) {
        ElMessage.success('领料出库成功')
        outboundDialogVisible.value = false
        fetchList()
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
  () => outboundForm.outboundType,
  value => {
    if (value !== 'production') {
      outboundForm.productionOrderNo = ''
    }
    outboundFormRef.value?.clearValidate('productionOrderNo')
  }
)

onMounted(() => {
  fetchList()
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
  position: relative;
  padding-left: 18px;
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.page-title::before {
  content: '';
  position: absolute;
  left: 0;
  top: 4px;
  width: 4px;
  height: 24px;
  background: #4f7da5;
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

.material-toolbar-actions {
  display: flex;
  gap: 10px;
}

.operation-actions {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  white-space: nowrap;
}

.operation-actions :deep(.el-button + .el-button) {
  margin-left: 0;
}

.mt-20 {
  margin-top: 20px;
}

.flex-end {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  align-items: flex-end;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.styled-dialog :deep(.el-dialog__header) {
  margin-right: 0;
  padding-bottom: 20px;
  border-bottom: 1px solid #f0f0f0;
}

.styled-dialog :deep(.el-dialog__body) {
  padding: 30px 20px;
}

.styled-dialog :deep(.el-dialog__footer) {
  border-top: 1px solid #f0f0f0;
  padding-top: 15px;
}

:deep(.el-table__body-wrapper)::-webkit-scrollbar {
  display: none;
}

:deep(.el-table__body-wrapper) {
  -ms-overflow-style: none;
  scrollbar-width: none;
}

@media screen and (max-width: 768px) {
  .mobile-full-width {
    width: 100% !important;
    margin-left: 0 !important;
    margin-top: 10px;
  }

  .flex-end,
  .material-toolbar {
    flex-direction: column;
    align-items: stretch;
  }
}
</style>
