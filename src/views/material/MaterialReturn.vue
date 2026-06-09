<template>
  <div class="material-return-container">
    <el-card class="styled-card">
      <div class="page-title-container">
        <div class="page-title-block">
          <div class="page-title">材料退库</div>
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
              <el-form-item label="生产单号">
                <el-input
                  v-model="searchForm.productionOrderNo"
                  placeholder="请输入生产单号"
                  clearable
                  @keyup.enter="handleSearch"
                />
              </el-form-item>
            </el-col>
            <el-col :xs="24" :sm="12" :md="6">
              <el-form-item label="领料类型">
                <el-select v-model="searchForm.outboundType" placeholder="请选择" clearable style="width: 100%">
                  <el-option label="生产领料" value="production" />
                  <el-option label="普通领用" value="receive_use" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row class="mt-20 flex-end">
            <el-button type="primary" class="mobile-full-width" @click="handleSearch">查询</el-button>
            <el-button class="mobile-full-width" @click="resetSearch">重置</el-button>
          </el-row>
        </el-form>
      </div>

      <div class="table-section">
        <div class="material-toolbar">
          <div class="material-toolbar-info">
            当前可退库记录 {{ tableData.length }} 条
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
          <el-table-column prop="outboundNo" label="领料单号" width="150" fixed="left" />
          <el-table-column prop="productionOrderNo" label="生产单号" width="140" />
          <el-table-column prop="materialCode" label="物料编码" width="150" />
          <el-table-column prop="materialName" label="材料名称" width="140" />
          <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
          <el-table-column prop="productType" label="产品类型" width="110" />
          <el-table-column prop="spec" label="规格(mm)" width="140" />
          <el-table-column prop="unit" label="单位" width="80" />
          <el-table-column prop="outboundTypeLabel" label="领料类型" width="110" />
          <el-table-column prop="outboundQty" label="领料数量" width="110" />
          <el-table-column prop="returnQty" label="已退数量" width="110" />
          <el-table-column prop="returnableQty" label="可退数量" width="110">
            <template #default="{ row }">
              <b :style="{ color: Number(row.returnableQty || 0) > 0 ? '#e6a23c' : 'inherit' }">{{ row.returnableQty }}</b>
            </template>
          </el-table-column>
          <el-table-column prop="receiverName" label="领料人" width="100" />
          <el-table-column prop="receiverDepartment" label="领用部门" width="120" />
          <el-table-column prop="outboundBy" label="出库人" width="100" />
          <el-table-column prop="outboundDate" label="出库日期" width="120" />
          <el-table-column prop="returnBy" label="最近退库人" width="110" />
          <el-table-column prop="returnDate" label="最近退库日期" width="120" />
          <el-table-column prop="remark" label="备注" min-width="180" />
          <el-table-column label="操作" width="120" fixed="right">
            <template #default="{ row }">
              <el-button type="danger" size="small" :disabled="Number(row.returnableQty || 0) <= 0" @click="openReturnDialog(row)">
                退库
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
    </el-card>

    <el-dialog
      v-model="returnDialogVisible"
      title="材料退库录入"
      width="520px"
      append-to-body
      destroy-on-close
      class="styled-dialog"
    >
      <el-form :model="returnForm" label-width="110px" label-position="right">
        <el-form-item label="领料单号">
          <el-input :model-value="currentRow?.outboundNo" disabled />
        </el-form-item>
        <el-form-item label="生产单号">
          <el-input :model-value="currentRow?.productionOrderNo || '-'" disabled />
        </el-form-item>
        <el-form-item label="材料名称">
          <el-input :model-value="currentRow?.materialName" disabled />
        </el-form-item>
        <el-form-item label="可退数量">
          <el-input :model-value="currentRow?.returnableQty || 0" disabled>
            <template #append>{{ currentRow?.unit || '' }}</template>
          </el-input>
        </el-form-item>
        <el-form-item label="本次退库数量">
          <el-input-number
            v-model="returnForm.returnQty"
            :min="0"
            :max="Number(currentRow?.returnableQty || 999999)"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="本次留线数量">
          <el-input-number
            v-model="returnForm.lineSideQty"
            :min="0"
            :max="Number(currentRow?.returnableQty || 999999)"
            :precision="2"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item>
          <div class="return-tip">
            未回仓但继续留在线边待下次生产的数量，请填“本次留线数量”；回仓数量填“本次退库数量”。两者合计不能超过可退数量。
          </div>
        </el-form-item>
        <el-form-item label="退库人">
          <el-input v-model="returnForm.returnBy" placeholder="请输入退库人" />
        </el-form-item>
        <el-form-item label="备注说明">
          <el-input v-model="returnForm.remark" type="textarea" placeholder="例如：完好未使用材料退回仓库" />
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
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useRoute } from 'vue-router'
import { materialOutList, materialReturn } from '@/api/material'

interface SelectOption {
  label: string
  value: string
}

interface MaterialReturnRow {
  id: number
  outboundId: number
  materialCode: string
  materialCategoryLabel: string
  productType: string
  materialName: string
  spec: string
  unit: string
  outboundNo: string
  outboundType: string
  outboundTypeLabel: string
  productionOrderNo: string
  outboundQty: number
  returnQty: number
  returnableQty: number
  receiverName: string
  receiverDepartment: string
  outboundBy: string
  outboundDate: string
  returnBy: string
  returnDate: string
  remark: string
}

const route = useRoute()

const searchForm = reactive({
  materialName: '',
  spec: '',
  productionOrderNo: '',
  outboundType: 'production'
})

const loading = ref(false)
const submitting = ref(false)
const tableData = ref<MaterialReturnRow[]>([])
const returnDialogVisible = ref(false)
const currentRow = ref<MaterialReturnRow | null>(null)

const returnForm = reactive({
  returnQty: 0,
  lineSideQty: 0,
  returnBy: '',
  remark: ''
})

const materialNameOptions = computed(() => buildOptions(tableData.value.map(item => item.materialName)))
const specOptions = computed(() => buildOptions(tableData.value.map(item => item.spec)))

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

const normalizeDate = (value: unknown) => {
  if (!value) return ''
  const date = new Date(value as string)
  return Number.isNaN(date.getTime()) ? '' : date.toISOString().slice(0, 10)
}

const getOutboundTypeLabel = (value: string) => {
  if (value === 'production') return '生产领料'
  if (value === 'receive_use') return '普通领用'
  return value || ''
}

const parseProductionOrderNo = (remark: string) => {
  const match = String(remark || '').match(/生产单号[:：]\s*([^\s,，]+)/)
  return match?.[1] || ''
}

const mapOutboundRow = (row: any): MaterialReturnRow => {
  const outboundQty = Number(row.outboundQty || 0)
  const returnQty = Number(row.returnQty || 0)
  return {
    id: Number(row.id || 0),
    outboundId: Number(row.id || row.outboundId || 0),
    materialCode: row.materialCode || '',
    materialCategoryLabel: row.materialCategoryLabel || row.materialType || '',
    productType: row.productType || '',
    materialName: row.materialName || '',
    spec: row.spec || row.specification || '',
    unit: row.unit || '',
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
    remark: row.remark || ''
  }
}

const resetReturnForm = () => {
  returnForm.returnQty = 0
  returnForm.lineSideQty = 0
  returnForm.returnBy = ''
  returnForm.remark = ''
}

const syncSearchFromRoute = () => {
  const routeProductionOrderNo = String(route.query.productionOrderNo || '').trim()
  const routeOutboundType = String(route.query.outboundType || '').trim()
  if (routeProductionOrderNo) {
    searchForm.productionOrderNo = routeProductionOrderNo
  }
  if (routeOutboundType) {
    searchForm.outboundType = routeOutboundType
  }
}

const autoOpenReturnFromRoute = () => {
  const routeOutboundNo = String(route.query.outboundNo || '').trim()
  if (!routeOutboundNo) {
    return
  }
  const matchedRow = tableData.value.find(item => item.outboundNo === routeOutboundNo)
  if (matchedRow) {
    openReturnDialog(matchedRow)
  }
}

const openReturnDialog = (row: MaterialReturnRow) => {
  currentRow.value = row
  resetReturnForm()
  returnForm.returnQty = Number(row.returnableQty || 0)
  returnForm.lineSideQty = 0
  returnDialogVisible.value = true
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialOutList({
      materialName: searchForm.materialName,
      spec: searchForm.spec,
      productionOrderNo: searchForm.productionOrderNo,
      outboundType: searchForm.outboundType
    })

    if (res.code !== 200) {
      ElMessage.error(res.message || '获取材料退库列表失败')
      tableData.value = []
      return
    }

    tableData.value = (res.data || [])
      .map(mapOutboundRow)
      .filter((row: MaterialReturnRow) => Number(row.returnableQty || 0) > 0)
    autoOpenReturnFromRoute()
  } catch (error: any) {
    ElMessage.error(error.message || '获取材料退库数据报错')
  } finally {
    loading.value = false
  }
}

const submitReturn = async () => {
  if (!currentRow.value?.outboundId) {
    ElMessage.warning('当前记录缺少领料单，无法退库')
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
      lineSideQty: returnForm.lineSideQty,
      returnBy: returnForm.returnBy,
      returnOperator: returnForm.returnBy,
      remark: returnForm.remark
    } as any)
    if (res.code === 200) {
      ElMessage.success('材料退库成功')
      returnDialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '材料退库失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '材料退库报错')
  } finally {
    submitting.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const resetSearch = () => {
  searchForm.materialName = ''
  searchForm.spec = ''
  searchForm.productionOrderNo = ''
  searchForm.outboundType = 'production'
  fetchList()
}

onMounted(() => {
  syncSearchFromRoute()
  fetchList()
})
</script>

<style scoped>
.material-return-container {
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

.page-title-block {
  display: flex;
  align-items: center;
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