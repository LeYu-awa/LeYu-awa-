<template>
  <div class="material-stock-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">材料库存量</div>
        <div class="action-buttons">
          <el-upload accept=".xlsx,.xls" :show-file-list="false" :before-upload="handleExcelImport">
            <el-button type="success" :loading="importing">Excel 批量导入</el-button>
          </el-upload>
          <el-button type="danger" plain :disabled="!selectedRows.length" @click="handleDeleteSelected">
            删除选中
          </el-button>
          <el-button plain type="info" @click="guideVisible = true">使用说明</el-button>
          <el-button type="primary" @click="handleAddInbound">材料入库</el-button>
        </div>
      </div>

      <el-table
        ref="tableRef"
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="48" />
        <el-table-column prop="supplierName" label="厂家" width="140" />
        <el-table-column prop="supplierCode" label="供应商编码" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="currentStock" label="当前库存" width="110" />
        <el-table-column prop="minStock" label="最低库存量" width="110" />
        <el-table-column prop="unitPrice" label="单价" width="100" />
        <el-table-column prop="alarm" label="预警状态" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
            <el-tag v-else-if="row.warningStatus === 'low_stock'" type="warning">{{ row.alarm }}</el-tag>
            <el-tag v-else type="success">{{ row.alarm }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" />
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="{ row }">
            <el-popover placement="left" :width="240" trigger="click">
              <template #reference>
                <el-button type="primary" link>库存设置</el-button>
              </template>
              <div class="popover-content">
                <div class="popover-title">最低库存预警</div>
                <div class="popover-item">
                  <span>启用预警</span>
                  <el-switch
                    v-model="row.isMinStockEnabled"
                    @change="(val: string | number | boolean) => handleToggleMinStock(row, Boolean(val))"
                  />
                </div>
                <div v-if="row.isMinStockEnabled" class="popover-item">
                  <span>最低数量</span>
                  <el-input-number
                    v-model="row.tempMinStock"
                    :min="0"
                    size="small"
                    style="width: 120px"
                  />
                </div>
                <div class="popover-actions">
                  <el-button size="small" type="primary" @click="saveStockConfig(row)">保存</el-button>
                </div>
              </div>
            </el-popover>
          </template>
        </el-table-column>
      </el-table>

      <div class="footer-tip">
        <el-alert title="物料编码示例：G01.BF33.280.254" type="info" :closable="false" show-icon>
          <template #default>
            <p>可按“供应商编码.材料牌号.长度/宽度.厚度”维护编码，数据库中仍只保存完整物料编码。</p>
          </template>
        </el-alert>
      </div>
    </el-card>

    <el-dialog v-model="guideVisible" title="材料库存 Excel 批量导入说明" width="760px" top="12vh">
      <div class="guide-content">
        <p>Excel 第一行必须是表头，从第二行开始每一行代表一条材料入库记录。</p>
        <el-table :data="materialGuideRows" border size="small" style="width: 100%">
          <el-table-column prop="name" label="表头名称" width="140" />
          <el-table-column prop="required" label="是否必填" width="100" />
          <el-table-column prop="example" label="示例" width="150" />
          <el-table-column prop="desc" label="说明" />
        </el-table>
        <div class="guide-tips">
          <p>推荐表头顺序：厂家、供应商编码、物料编码、材料类型、产品类型、材料名称、规格(mm)、单位、入库数量、最低库存量、单价、备注。</p>
          <p>材料类型可填写“原材料 / raw_material”或“主辅材料 / main_aux_material”。</p>
          <p>入库数量必须大于 0；最低库存量和单价可为空，空值按 0 处理。</p>
        </div>
      </div>
      <template #footer>
        <el-button type="primary" @click="guideVisible = false">我知道了</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="dialogVisible" title="材料库存录入" width="800px" top="8vh" :fullscreen="isMobile">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-row :gutter="20">
          <el-col :xs="24" :sm="12">
            <el-form-item label="厂家" prop="supplierName">
              <el-input v-model="form.supplierName" placeholder="请输入厂家名称" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="供应商编码" prop="supplierCode">
              <el-input v-model="form.supplierCode" placeholder="请输入供应商编码" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="物料编码" prop="materialCode">
              <el-input v-model="form.materialCode" placeholder="请输入物料编码" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="材料类型" prop="materialCategory">
              <el-select v-model="form.materialCategory" style="width: 100%">
                <el-option label="原材料" value="raw_material" />
                <el-option label="主辅材料" value="main_aux_material" />
                <el-option label="其他" value="other" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="产品类型" prop="productType">
              <el-input v-model="form.productType" placeholder="请输入产品类型" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="材料名称" prop="materialName">
              <el-input v-model="form.materialName" placeholder="请输入材料名称" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="规格(mm)" prop="spec">
              <el-input v-model="form.spec" placeholder="请输入规格" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="单位" prop="unit">
              <el-input v-model="form.unit" placeholder="请输入单位" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="入库数量" prop="inboundQty">
              <el-input-number v-model="form.inboundQty" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="最低库存量" prop="minStock">
              <el-input-number v-model="form.minStock" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="单价" prop="unitPrice">
              <el-input-number v-model="form.unitPrice" :min="0" :precision="4" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :xs="24" :sm="12">
            <el-form-item label="金额">
              <el-input :model-value="displayAmount" disabled />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="form.remark" type="textarea" :rows="3" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm(formRef)">确认录入</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules, UploadProps } from 'element-plus'
import * as XLSX from 'xlsx'
import dayjs from 'dayjs'

import {
  materialInCreate,
  materialStockDelete,
  materialStockList,
  materialStockUpdate,
  type MaterialInboundPayload
} from '@/api/material'

type MaterialStockRow = {
  id: number
  supplierName?: string
  supplierCode?: string
  materialCode?: string
  materialName?: string
  minStock?: number
  tempMinStock?: number
  isMinStockEnabled?: boolean
  warningStatus?: string
  alarm?: string
  remark?: string
}

const loading = ref(false)
const tableData = ref<MaterialStockRow[]>([])
const tableRef = ref<any>()
const selectedRows = ref<MaterialStockRow[]>([])
const isMobile = ref(false)
const importing = ref(false)
const guideVisible = ref(false)

const materialGuideRows = [
  { name: '厂家', required: '必填', example: '宝钢', desc: '厂家或供应商名称' },
  { name: '供应商编码', required: '可选', example: 'G01', desc: '供应商编码' },
  { name: '物料编码', required: '必填', example: 'G01.BF33.280.254', desc: '完整物料编码' },
  { name: '材料类型', required: '必填', example: '原材料', desc: '原材料或主辅材料' },
  { name: '产品类型', required: '必填', example: '玻璃', desc: '对应产品类型' },
  { name: '材料名称', required: '必填', example: '白玻', desc: '材料名称' },
  { name: '规格(mm)', required: '必填', example: '280*254*1.1', desc: '材料规格' },
  { name: '单位', required: '必填', example: 'PCS', desc: '为空时默认 PCS' },
  { name: '入库数量', required: '必填', example: '100', desc: '必须大于 0' },
  { name: '最低库存量', required: '可选', example: '20', desc: '为空时按 0 处理' },
  { name: '单价', required: '可选', example: '2.5', desc: '为空时按 0 处理' },
  { name: '备注', required: '可选', example: '批量入库', desc: '补充说明' }
]

const checkMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

const clearSelection = () => {
  selectedRows.value = []
  tableRef.value?.clearSelection?.()
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialStockList()
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        ...item,
        isMinStockEnabled: Number(item.minStock || 0) > 0,
        tempMinStock: Number(item.minStock || 0)
      }))
      clearSelection()
    } else {
      ElMessage.error(res.message || '获取库存列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存列表报错')
  } finally {
    loading.value = false
  }
}

const handleSelectionChange = (rows: MaterialStockRow[]) => {
  selectedRows.value = rows
}

const handleToggleMinStock = (row: MaterialStockRow, val: boolean) => {
  if (!val) {
    row.tempMinStock = 0
  } else if (row.tempMinStock === 0) {
    row.tempMinStock = 10
  }
}

const saveStockConfig = async (row: MaterialStockRow) => {
  try {
    const minStock = row.isMinStockEnabled ? Number(row.tempMinStock || 0) : 0
    const res = await materialStockUpdate(row.id, { minStock })
    if (res.code === 200) {
      ElMessage.success('设置成功')
      row.minStock = minStock
      await fetchList()
    } else {
      ElMessage.error(res.message || '设置失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '设置报错')
  }
}

const handleDeleteSelected = async () => {
  if (!selectedRows.value.length) return

  await ElMessageBox.confirm(
    `确定删除选中的 ${selectedRows.value.length} 条库存记录吗？仅支持删除没有出库历史、且未被工艺用料规则引用的材料。`,
    '删除确认',
    {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    }
  )

  loading.value = true
  try {
    const rows = [...selectedRows.value]
    const results = await Promise.allSettled(rows.map(row => materialStockDelete(row.id)))
    const failedMessages: string[] = []
    let successCount = 0

    results.forEach((result, index) => {
      const row = rows[index]
      const rowLabel = row.materialCode || row.materialName || `ID ${row.id}`
      if (result.status === 'fulfilled' && result.value.code === 200) {
        successCount += 1
        return
      }

      if (result.status === 'fulfilled') {
        failedMessages.push(`${rowLabel}: ${result.value.message || '删除失败'}`)
        return
      }

      const backendMessage = result.reason?.response?.data?.message
      failedMessages.push(`${rowLabel}: ${backendMessage || result.reason?.message || '删除失败'}`)
    })

    if (successCount > 0) {
      ElMessage.success(`成功删除 ${successCount} 条库存记录`)
    }
    if (failedMessages.length > 0) {
      ElMessage.warning(failedMessages.slice(0, 3).join('；'))
    }

    await fetchList()
  } catch (error: any) {
    if (error !== 'cancel') {
      ElMessage.error(error.message || '删除报错')
    }
  } finally {
    loading.value = false
  }
}

const createDefaultForm = (): MaterialInboundPayload => ({
  inboundNo: '',
  inboundType: 'purchase',
  inboundDate: dayjs().format('YYYY-MM-DD'),
  inboundBy: '',
  supplierCode: '',
  supplierName: '',
  materialCode: '',
  materialCategory: 'raw_material',
  productType: '',
  materialName: '',
  spec: '',
  unit: 'PCS',
  inboundQty: 0,
  receivedQty: 0,
  unitPrice: 0,
  amount: 0,
  warehouseLocation: '',
  minStock: 0,
  description: '',
  remark: ''
})

const submitting = ref(false)
const dialogVisible = ref(false)
const formRef = ref<FormInstance>()
const form = reactive<MaterialInboundPayload>(createDefaultForm())

const rules = reactive<FormRules>({
  supplierName: [{ required: true, message: '请输入厂家名称', trigger: 'blur' }],
  materialCode: [{ required: true, message: '请输入物料编码', trigger: 'blur' }],
  materialCategory: [{ required: true, message: '请选择材料类型', trigger: 'change' }],
  productType: [{ required: true, message: '请输入产品类型', trigger: 'blur' }],
  materialName: [{ required: true, message: '请输入材料名称', trigger: 'blur' }],
  spec: [{ required: true, message: '请输入规格', trigger: 'blur' }],
  unit: [{ required: true, message: '请输入单位', trigger: 'blur' }],
  inboundQty: [{ required: true, message: '请输入入库数量', trigger: 'change' }],
  minStock: [{ required: true, message: '请输入最低库存量', trigger: 'change' }]
})

const displayAmount = computed(() => ((Number(form.inboundQty) || 0) * (Number(form.unitPrice) || 0)).toFixed(2))

const handleAddInbound = () => {
  Object.assign(form, createDefaultForm())
  dialogVisible.value = true
}

const normalizeMaterialCategory = (value: string) => {
  const text = value.trim().toLowerCase()
  if (text === '主辅材料' || text === 'main_aux_material') return 'main_aux_material'
  if (text === '其他' || text === 'other') return 'other'
  return 'raw_material'
}

const getCellValue = (row: Record<string, any>, keys: string[]) => {
  for (const key of keys) {
    const value = row[key]
    if (value !== undefined && value !== null && String(value).trim() !== '') return String(value).trim()
  }
  return ''
}

const getNumberValue = (row: Record<string, any>, keys: string[]) => {
  const value = getCellValue(row, keys)
  if (!value) return 0
  const numberValue = Number(value)
  return Number.isFinite(numberValue) ? numberValue : Number.NaN
}

const buildPayload = (source: MaterialInboundPayload): MaterialInboundPayload => ({
  ...source,
  inboundNo: (source.inboundNo || '').trim(),
  supplierCode: (source.supplierCode || '').trim(),
  supplierName: (source.supplierName || '').trim(),
  materialCode: (source.materialCode || '').trim(),
  productType: (source.productType || '').trim(),
  materialName: (source.materialName || '').trim(),
  spec: (source.spec || '').trim(),
  unit: (source.unit || '').trim(),
  warehouseLocation: (source.warehouseLocation || '').trim(),
  description: (source.description || '').trim(),
  remark: (source.remark || '').trim(),
  receivedQty: Number(source.inboundQty) || 0,
  amount: (Number(source.inboundQty) || 0) * (Number(source.unitPrice) || 0)
})

const parseMaterialExcelRows = (rows: Record<string, any>[]) => {
  const payloadItems: MaterialInboundPayload[] = []
  const errors: string[] = []

  rows.forEach((row, index) => {
    const rowNo = index + 2
    const item = buildPayload({
      ...createDefaultForm(),
      supplierName: getCellValue(row, ['厂家', '供应商名称']),
      supplierCode: getCellValue(row, ['供应商编码']),
      materialCode: getCellValue(row, ['物料编码', '材料编码']),
      materialCategory: normalizeMaterialCategory(getCellValue(row, ['材料类型', '物料类型'])),
      productType: getCellValue(row, ['产品类型']),
      materialName: getCellValue(row, ['材料名称', '物料名称']),
      spec: getCellValue(row, ['规格(mm)', '规格', '规格型号']),
      unit: getCellValue(row, ['单位']) || 'PCS',
      inboundQty: getNumberValue(row, ['入库数量', '数量']),
      minStock: getNumberValue(row, ['最低库存量', '最低库存']),
      unitPrice: getNumberValue(row, ['单价', '价格']),
      remark: getCellValue(row, ['备注'])
    })

    if (!item.supplierName) errors.push(`第 ${rowNo} 行：厂家不能为空`)
    if (!item.materialCode) errors.push(`第 ${rowNo} 行：物料编码不能为空`)
    if (!item.productType) errors.push(`第 ${rowNo} 行：产品类型不能为空`)
    if (!item.materialName) errors.push(`第 ${rowNo} 行：材料名称不能为空`)
    if (!item.spec) errors.push(`第 ${rowNo} 行：规格不能为空`)
    if (!item.unit) errors.push(`第 ${rowNo} 行：单位不能为空`)
    if (!Number.isFinite(item.inboundQty) || Number(item.inboundQty) <= 0) errors.push(`第 ${rowNo} 行：入库数量必须大于 0`)
    if (!Number.isFinite(item.minStock) || Number(item.minStock) < 0) errors.push(`第 ${rowNo} 行：最低库存量必须大于等于 0`)
    if (!Number.isFinite(item.unitPrice) || Number(item.unitPrice) < 0) errors.push(`第 ${rowNo} 行：单价必须大于等于 0`)

    payloadItems.push(item)
  })

  return { payloadItems, errors }
}

const handleExcelImport: UploadProps['beforeUpload'] = async (file) => {
  if (importing.value) return false

  importing.value = true
  try {
    const workbook = XLSX.read(await file.arrayBuffer(), { type: 'array' })
    const firstSheetName = workbook.SheetNames[0]
    const firstSheet = firstSheetName ? workbook.Sheets[firstSheetName] : undefined
    if (!firstSheetName || !firstSheet) {
      ElMessage.error('Excel 文件没有工作表')
      return false
    }

    const rows = XLSX.utils.sheet_to_json<Record<string, any>>(firstSheet as XLSX.WorkSheet, { defval: '' })
    if (!rows.length) {
      ElMessage.error('Excel 表格没有可导入的数据')
      return false
    }

    const { payloadItems, errors } = parseMaterialExcelRows(rows)
    if (errors.length) {
      ElMessage.error(errors.slice(0, 5).join('；'))
      return false
    }

    for (const item of payloadItems) {
      const res = await materialInCreate(item)
      if (res.code !== 200) throw new Error(res.message || '批量导入失败')
    }

    ElMessage.success(`成功导入 ${payloadItems.length} 条材料入库记录`)
    await fetchList()
  } catch (error: any) {
    ElMessage.error(error.message || '解析或导入 Excel 失败')
  } finally {
    importing.value = false
  }

  return false
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return

  await formEl.validate(async valid => {
    if (!valid) return

    submitting.value = true
    try {
      const res = await materialInCreate(buildPayload(form))
      if (res.code === 200) {
        ElMessage.success('新增成功')
        dialogVisible.value = false
        await fetchList()
      } else {
        ElMessage.error(res.message || '保存失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '保存报错')
    } finally {
      submitting.value = false
    }
  })
}

onMounted(() => {
  checkMobile()
  window.addEventListener('resize', checkMobile)
  fetchList()
})

onUnmounted(() => {
  window.removeEventListener('resize', checkMobile)
})
</script>

<style scoped>
.material-stock-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1f2d3d;
}

.action-buttons {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.guide-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.guide-content p {
  margin: 0;
  color: #606266;
  line-height: 1.6;
}

.guide-tips {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 12px 14px;
  background: #f5f7fa;
  border-radius: 8px;
}

.footer-tip {
  margin-top: 20px;
}

.popover-content {
  padding: 4px;
}

.popover-title {
  font-weight: 700;
  margin-bottom: 12px;
  color: #303133;
  border-bottom: 1px solid #ebeef5;
  padding-bottom: 8px;
}

.popover-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
  font-size: 13px;
  color: #606266;
}

.popover-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 12px;
  border-top: 1px solid #ebeef5;
  padding-top: 8px;
}
</style>
