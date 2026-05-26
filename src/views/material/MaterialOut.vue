<template>
  <div class="material-out-container">
    <el-card>
      <div class="page-title">材料领用</div>

      <div class="search-area">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="材料名称">
            <el-input
              v-model="searchForm.materialName"
              placeholder="请输入材料名称、编码关键词"
              clearable
            />
          </el-form-item>
          <el-form-item label="材料类型">
            <el-select v-model="searchForm.materialType" placeholder="请选择" clearable style="width: 140px">
              <el-option label="原材料" value="raw_material" />
              <el-option label="主辅材料" value="main_aux_material" />
              <el-option label="其他" value="other" />
            </el-select>
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="searchForm.spec" placeholder="请输入规格" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
            <el-button type="success" @click="handleAddOutbound">
              <el-icon><Plus /></el-icon>
              生产领料
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="sourceInboundDate" label="来源入库日期" width="120" />
        <el-table-column prop="sourceInboundNo" label="来源入库单号" width="160" />
        <el-table-column prop="outboundNo" label="出库单号" width="160" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="beforeStockQty" label="出库前库存" width="110" />
        <el-table-column prop="stockQty" label="当前库存" width="100" />
        <el-table-column prop="outboundQty" label="领用数量" width="100" />
        <el-table-column prop="receiverName" label="领用人" width="100" />
        <el-table-column prop="receiverDepartment" label="领用部门" width="120" />
        <el-table-column prop="outboundBy" label="出库人" width="100" />
        <el-table-column prop="outboundDate" label="出库日期" width="120" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnBy" label="退库人" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="120" />
        <el-table-column prop="remark" label="备注" min-width="140" />
      </el-table>
    </el-card>

    <el-dialog v-model="outboundDialogVisible" title="生产领料出库" width="550px" destroy-on-close>
      <el-form ref="outboundFormRef" :model="outboundForm" :rules="outboundRules" label-width="100px">
        <el-form-item label="生产单号" prop="productionOrderNo">
          <el-input v-model="outboundForm.productionOrderNo" placeholder="请输入关联的生产订单号（必填）" />
        </el-form-item>
        <el-form-item label="领用材料" prop="materialId">
          <el-select
            v-model="outboundForm.materialId"
            filterable
            placeholder="请搜索并选择库存材料"
            style="width: 100%"
            @change="handleMaterialChange"
          >
            <el-option
              v-for="item in stockOptions"
              :key="item.id"
              :label="`${item.materialName} (${item.spec || '无规格'}) - 库存: ${item.currentStock}`"
              :value="item.id"
            >
              <span style="float: left">{{ item.materialName }} ({{ item.spec || '无规格' }})</span>
              <span style="float: right; color: #8492a6; font-size: 13px">库存: {{ item.currentStock }}</span>
            </el-option>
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
            clearable
            placeholder="请选择或筛选领用人"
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
        <el-button @click="outboundDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitOutbound">确认领料</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { Search, Plus } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import { getEmployeeList } from '@/api/employee'
import { materialInList, materialOutList, materialStockList, materialUse } from '@/api/material'
import { getTeamList } from '@/api/team'

const DEFAULT_RECEIVER_DEPARTMENT = '生产部'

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

const searchForm = reactive({
  materialName: '',
  materialType: '',
  spec: ''
})

const tableData = ref<any[]>([])
const loading = ref(false)

const outboundDialogVisible = ref(false)
const submitting = ref(false)
const outboundFormRef = ref<FormInstance>()
const stockOptions = ref<any[]>([])
const teamOptions = ref<TeamOption[]>([])
const employeeOptions = ref<EmployeeOption[]>([])

const outboundForm = reactive({
  productionOrderNo: '',
  materialId: undefined as number | undefined,
  outboundQty: 0,
  receiverName: '',
  receiverDepartment: DEFAULT_RECEIVER_DEPARTMENT
})

const outboundRules = reactive<FormRules>({
  productionOrderNo: [{ required: true, message: '请输入生产单号', trigger: 'blur' }],
  materialId: [{ required: true, message: '请选择领用材料', trigger: 'change' }],
  outboundQty: [{ required: true, message: '请输入领料数量', trigger: 'blur' }]
})

const selectedMaterialStock = computed(() => {
  const target = stockOptions.value.find(item => item.id === outboundForm.materialId)
  return target ? target.currentStock : 0
})

const selectedMaterialUnit = computed(() => {
  const target = stockOptions.value.find(item => item.id === outboundForm.materialId)
  return target ? target.unit : ''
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
    .replace(/(部门|班组|部|组)$/u, '')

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

const hasSearchFilters = () =>
  Boolean(searchForm.materialName.trim() || searchForm.materialType.trim() || searchForm.spec.trim())

const mapInboundFallbackRows = (rows: any[]) =>
  rows.map((row: any) => ({
    sourceInboundDate: row.inboundDate || row.date || '',
    sourceInboundNo: row.inboundNo || '',
    outboundNo: '未领用',
    materialCode: row.materialCode || '',
    materialCategoryLabel: row.materialCategoryLabel || row.materialType || '',
    productType: row.productType || '',
    materialName: row.materialName || '',
    spec: row.spec || '',
    unit: row.unit || '',
    beforeStockQty: row.currentStock ?? row.stockQty ?? 0,
    stockQty: row.currentStock ?? row.stockQty ?? 0,
    outboundQty: '',
    receiverName: '',
    receiverDepartment: '',
    outboundBy: '',
    outboundDate: '',
    returnQty: '',
    returnBy: '',
    returnDate: '',
    remark: row.remark || ''
  }))

const handleMaterialChange = () => {
  outboundForm.outboundQty = 0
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
  outboundForm.productionOrderNo = ''
  outboundForm.materialId = undefined
  outboundForm.outboundQty = 0
  outboundForm.receiverName = ''
  outboundForm.receiverDepartment = DEFAULT_RECEIVER_DEPARTMENT
}

const handleAddOutbound = async () => {
  resetOutboundForm()

  const [stockResult, teamResult, employeeResult] = await Promise.allSettled([
    materialStockList({}),
    getTeamList(),
    getEmployeeList()
  ])

  if (stockResult.status === 'fulfilled' && stockResult.value.code === 200) {
    stockOptions.value = (stockResult.value.data || []).filter((item: any) => item.currentStock > 0)
  } else if (stockResult.status === 'rejected') {
    console.error('获取库存失败', stockResult.reason)
  }

  if (teamResult.status === 'fulfilled' && teamResult.value.code === 200) {
    teamOptions.value = teamResult.value.data || []
  } else if (teamResult.status === 'rejected') {
    console.error('获取部门列表失败', teamResult.reason)
  }

  if (employeeResult.status === 'fulfilled' && employeeResult.value.code === 200) {
    employeeOptions.value = employeeResult.value.data || []
  } else if (employeeResult.status === 'rejected') {
    console.error('获取领料人列表失败', employeeResult.reason)
  }

  syncReceiverName(true)
  outboundDialogVisible.value = true
}

const submitOutbound = async () => {
  if (!outboundFormRef.value) return

  await outboundFormRef.value.validate(async valid => {
    if (!valid) return

    submitting.value = true
    try {
      const payload = {
        materialId: outboundForm.materialId!,
        outboundQty: outboundForm.outboundQty,
        receiverName: outboundForm.receiverName,
        receiverDepartment: outboundForm.receiverDepartment,
        remark: `生产单号: ${outboundForm.productionOrderNo}`,
        outboundType: 'production'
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

const fetchList = async () => {
  loading.value = true
  try {
    const params = {
      materialName: searchForm.materialName,
      materialType: searchForm.materialType,
      spec: searchForm.spec
    }

    const res = await materialOutList(params)
    if (res.code !== 200) {
      ElMessage.error(res.message || '获取领用列表失败')
      tableData.value = []
      return
    }

    const outboundRows = res.data || []
    if (outboundRows.length > 0 || !hasSearchFilters()) {
      tableData.value = outboundRows
      return
    }

    const inboundRes = await materialInList(params)
    if (inboundRes.code !== 200) {
      ElMessage.error(inboundRes.message || '获取来源入库列表失败')
      tableData.value = []
      return
    }

    tableData.value = mapInboundFallbackRows(inboundRes.data || [])
  } catch (error: any) {
    ElMessage.error(error.message || '获取领用列表报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

watch(
  () => outboundForm.receiverDepartment,
  () => {
    syncReceiverName()
  }
)

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-out-container {
  padding: 20px;
}

.search-area {
  margin-bottom: 20px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
  margin-bottom: 18px;
}
</style>
