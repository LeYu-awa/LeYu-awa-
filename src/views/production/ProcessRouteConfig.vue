<template>
  <div class="process-route-config">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">工艺路线配置</div>
        <div class="header-actions">
          <div class="route-actions-main">
            <el-input v-model="currentProcessCode" placeholder="输入工艺编码" class="process-code-input" />
            <el-button type="primary" @click="handleLoad">加载</el-button>
            <el-button type="warning" plain @click="openCopyDialog">引用另存</el-button>
            <el-button type="success" @click="handleSave">保存</el-button>
          </div>
          <div class="route-actions-import">
            <el-upload
              ref="importUploadRef"
              class="excel-import-upload"
              accept=".xlsx,.xls"
              :auto-upload="false"
              :show-file-list="false"
              :on-change="handleImportFileChange"
            >
              <el-button type="primary" plain :loading="importing">Excel批量导入</el-button>
            </el-upload>
            <el-button plain @click="importGuideVisible = true">使用说明</el-button>
            <el-button plain @click="downloadImportTemplate">下载模板</el-button>
          </div>
        </div>
      </div>
      <el-divider />
      <el-table :data="stepList" border style="width: 100%">
        <el-table-column label="工序序号" width="120">
          <template #default="scope">
            <el-input v-model.number="scope.row.stepNo" type="number" />
          </template>
        </el-table-column>
        <el-table-column label="工序名称" min-width="200">
          <template #default="scope">
            <el-input v-model="scope.row.stepName" />
          </template>
        </el-table-column>
        <el-table-column label="工序组" min-width="200">
          <template #default="scope">
            <el-select v-model="scope.row.stepGroup" filterable allow-create default-first-option>
              <el-option v-for="g in stepGroupOptions" :key="g" :label="g" :value="g" />
            </el-select>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="scope">
            <el-button type="danger" link @click="handleDelete(scope.row, scope.$index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="margin-top: 12px;">
        <el-button type="primary" plain @click="openAddDialog">添加工序</el-button>
      </div>
    </el-card>

    <el-dialog v-model="addDialogVisible" title="添加工序" width="420px">
      <el-form :model="addForm" label-width="100px">
        <el-form-item label="工序序号">
          <el-input v-model.number="addForm.stepNo" type="number" />
        </el-form-item>
        <el-form-item label="工序名称">
          <el-input v-model="addForm.stepName" />
        </el-form-item>
        <el-form-item label="工序组">
          <el-select v-model="addForm.stepGroup" placeholder="请选择" filterable allow-create default-first-option>
            <el-option v-for="g in stepGroupOptions" :key="g" :label="g" :value="g" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="addDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmAdd">确认</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="copyDialogVisible" title="引用工艺路线另存" width="520px">
      <el-form :model="copyForm" label-width="130px">
        <el-form-item label="源工艺编码">
          <el-input v-model="copyForm.sourceProcessCode" placeholder="要引用的原工艺编码" />
        </el-form-item>
        <el-form-item label="新工艺编码">
          <el-input v-model="copyForm.targetProcessCode" placeholder="另存为新的工艺编码" />
        </el-form-item>
        <el-form-item label="复制参数模板">
          <el-switch v-model="copyForm.copyParams" active-text="复制" inactive-text="不复制" />
        </el-form-item>
        <el-form-item label="已存在时覆盖">
          <el-switch v-model="copyForm.overwrite" active-text="覆盖" inactive-text="不覆盖" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="copyDialogVisible = false">取消</el-button>
        <el-button @click="handlePreviewCopy">仅引用加载</el-button>
        <el-button type="primary" @click="confirmCopy">确认另存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importGuideVisible" title="工艺路线Excel导入说明" width="720px" top="8vh" class="import-guide-dialog">
      <div class="import-guide-panel">
        <div class="import-guide-intro">用于一次性导入多个工艺编码下的工序路线。适合把标准工艺目录从 Excel 批量整理进系统，导入时同一工艺编码会覆盖原路线，请导入前先核对。</div>
        <div class="import-guide-section">
          <div class="import-guide-title">支持格式</div>
          <div class="import-guide-item"><span>1</span>支持 .xlsx 和 .xls 文件，推荐先下载系统模板再填写。</div>
          <div class="import-guide-item"><span>2</span>第一行必须是表头，数据从第二行开始。</div>
          <div class="import-guide-item"><span>3</span>只读取第一个工作表，表头名称要和模板一致。</div>
        </div>
        <div class="import-guide-section">
          <div class="import-guide-title">必填列</div>
          <div class="import-guide-text">工艺编码、工序序号、工序名称、工序组。也兼容英文列名 process_code、sequence、step_name、step_group。</div>
        </div>
        <div class="import-guide-tip">导入成功后，系统会按工艺编码分组保存路线；同一工艺编码下的工序会按工序序号形成生产顺序。</div>
      </div>
    </el-dialog>

    <el-card style="margin-top: 16px;">
      <div class="page-title-container">
        <div class="page-title">工艺编码目录</div>
      </div>
      <div style="display: flex; gap: 10px; margin-bottom: 10px;">
        <el-input v-model="newCode" placeholder="工艺编码" style="width: 220px;" />
        <el-input v-model="newRemark" placeholder="注释" style="width: 300px;" />
        <el-button type="primary" @click="addCatalog">新增</el-button>
      </div>
      <el-table :data="catalogList" border style="width: 100%">
        <el-table-column label="工艺编码" min-width="180">
          <template #default="scope">
            <el-input v-model="scope.row.process_code" />
          </template>
        </el-table-column>
        <el-table-column label="注释" min-width="300">
          <template #default="scope">
            <el-input v-model="scope.row.remark" />
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="scope">
            <el-button type="primary" link @click="updateCatalog(scope.row)">保存</el-button>
            <el-button type="danger" link @click="deleteCatalog(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import type { UploadInstance, UploadRawFile } from 'element-plus'
import { ElMessage, ElMessageBox } from 'element-plus'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'
import { processCatalogList, processCatalogCreate, processCatalogUpdate, processCatalogDelete } from '@/api/processCatalog'
import { processStepsBatchImport, processStepsList, processStepsSave, processStepsCopy } from '@/api/processRoute'

const currentProcessCode = ref('')
const importUploadRef = ref<UploadInstance>()
const importing = ref(false)
const importGuideVisible = ref(false)
const stepList = ref<Array<{ stepNo: number; stepName: string; stepGroup: string }>>([])
const addDialogVisible = ref(false)
const addForm = reactive<{ stepNo: number; stepName: string; stepGroup: string }>({
  stepNo: 1,
  stepName: '',
  stepGroup: ''
})
const stepGroupOptions = ref<string[]>([])
const copyDialogVisible = ref(false)
const copyForm = reactive({
  sourceProcessCode: '',
  targetProcessCode: '',
  copyParams: true,
  overwrite: false
})

const applyRoutes = (routes: any[]) => {
  stepList.value = routes.map((it: any) => ({
    stepNo: it.sequence,
    stepName: it.step_name,
    stepGroup: it.step_group
  }))
  const groups = Array.from(new Set(stepList.value.map(s => s.stepGroup).filter(Boolean)))
  groups.forEach(g => ensureGroupOption(g))
}

const handleLoad = async () => {
  if (!currentProcessCode.value) {
    ElMessage.warning('请输入工艺编码')
    return
  }
  
  try {
    const res = await processStepsList(currentProcessCode.value)
    if (res.code === 200 && res.data && res.data.length > 0) {
      applyRoutes(res.data)
      ElMessage.success('已从服务器加载工艺路线数据')
      return
    }
  } catch (error) {
    console.error('加载工艺路线失败:', error)
  }

  const key = `route_config:${currentProcessCode.value}`
  const local = localStorage.getItem(key)
  if (local) {
    try {
      const parsed = JSON.parse(local)
      stepList.value = Array.isArray(parsed) ? parsed : []
      ElMessage.success('已加载本地保存的工序数据')
      const groups = Array.from(new Set(stepList.value.map((s: any) => s.stepGroup).filter(Boolean)))
      groups.forEach(g => ensureGroupOption(g))
      return
    } catch (_) {}
  }
  
  stepList.value = []
  ElMessage.info('未找到工艺数据，请添加工序')
}

const handleSave = async () => {
  if (!currentProcessCode.value) {
    ElMessage.warning('请输入工艺编码')
    return
  }
  if (stepList.value.length === 0) {
    ElMessage.warning('请先添加工序')
    return
  }

  try {
    const routes = stepList.value.map(s => ({
      sequence: s.stepNo,
      step_name: s.stepName,
      step_group: s.stepGroup
    }))
    const res = await processStepsSave({ process_code: currentProcessCode.value, routes })
    if (res.code === 200) {
      localStorage.setItem(`route_config:${currentProcessCode.value}`, JSON.stringify(stepList.value))
      ElMessage.success('保存到服务器成功')
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  }
}

const downloadImportTemplate = async () => {
  const workbook = new ExcelJS.Workbook()
  const sheet = workbook.addWorksheet('工艺路线模板')
  sheet.columns = [
    { header: '工艺编码', key: 'process_code', width: 18 },
    { header: '工序序号', key: 'sequence', width: 12 },
    { header: '工序名称', key: 'step_name', width: 20 },
    { header: '工序组', key: 'step_group', width: 20 }
  ]
  sheet.addRows([
    { process_code: 'GY-001', sequence: 1, step_name: '开料', step_group: '开料组' },
    { process_code: 'GY-001', sequence: 2, step_name: '研磨', step_group: '研磨组' },
    { process_code: 'GY-001', sequence: 3, step_name: '抛光', step_group: '抛光组' }
  ])
  sheet.getRow(1).font = { bold: true }
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), '工艺路线导入模板.xlsx')
}

const normalizeImportedRows = (rows: Array<Record<string, any>>) => {
  return rows
    .map(row => ({
      process_code: String(row['工艺编码'] || row['process_code'] || '').trim(),
      sequence: Number(row['工序序号'] || row['sequence'] || 0),
      step_name: String(row['工序名称'] || row['step_name'] || '').trim(),
      step_group: String(row['工序组'] || row['step_group'] || '').trim()
    }))
    .filter(item => item.process_code && item.sequence > 0 && item.step_name && item.step_group)
}

const handleImportFileChange = async (uploadFile: any) => {
  const rawFile = uploadFile?.raw as UploadRawFile | undefined
  if (!rawFile) return

  importing.value = true
  try {
    const workbook = new ExcelJS.Workbook()
    await workbook.xlsx.load(await rawFile.arrayBuffer())
    const sheet = workbook.worksheets[0]
    if (!sheet) {
      ElMessage.warning('Excel 中未找到工作表')
      return
    }

    const headers = sheet.getRow(1).values as Array<string | undefined>
    const dataRows: Array<Record<string, any>> = []
    sheet.eachRow((row, rowNumber) => {
      if (rowNumber === 1) return
      const record: Record<string, any> = {}
      row.eachCell((cell, colNumber) => {
        const header = String(headers[colNumber] || '').trim()
        if (header) {
          record[header] = cell.text || cell.value || ''
        }
      })
      dataRows.push(record)
    })

    const payload = normalizeImportedRows(dataRows)
    if (!payload.length) {
      ElMessage.warning('未解析到有效的工艺路线数据')
      return
    }

    const processCount = new Set(payload.map(item => item.process_code)).size
    await ElMessageBox.confirm(`确认导入 ${processCount} 个工艺编码、${payload.length} 条工序吗？同一工艺编码将覆盖原路线。`, '批量导入', { type: 'warning' })
    const res = await processStepsBatchImport({ items: payload })
    if (res.code === 200) {
      ElMessage.success(`导入成功 ${res.data?.process_count || processCount} 个工艺编码、${res.data?.route_count || payload.length} 条工序`)
      await loadCatalog()
      if (currentProcessCode.value && payload.some(item => item.process_code === currentProcessCode.value)) {
        await handleLoad()
      }
    } else {
      ElMessage.error(res.message || '导入失败')
    }
  } catch (error: any) {
    if (error !== 'cancel' && error !== 'close') {
      ElMessage.error(error?.message || '导入失败')
    }
  } finally {
    importing.value = false
    importUploadRef.value?.clearFiles()
  }
}

const openCopyDialog = () => {
  copyForm.sourceProcessCode = currentProcessCode.value
  copyForm.targetProcessCode = ''
  copyForm.copyParams = true
  copyForm.overwrite = false
  copyDialogVisible.value = true
}

const handlePreviewCopy = async () => {
  if (!copyForm.sourceProcessCode) {
    ElMessage.warning('请输入源工艺编码')
    return
  }
  try {
    const res = await processStepsList(copyForm.sourceProcessCode)
    if (res.code === 200 && res.data && res.data.length > 0) {
      applyRoutes(res.data)
      currentProcessCode.value = copyForm.targetProcessCode || copyForm.sourceProcessCode
      copyDialogVisible.value = false
      ElMessage.success('已引用加载源工艺路线，可修改后保存为新编码')
    } else {
      ElMessage.warning('未找到源工艺路线')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '引用加载失败')
  }
}

const confirmCopy = async () => {
  if (!copyForm.sourceProcessCode || !copyForm.targetProcessCode) {
    ElMessage.warning('请填写源工艺编码和新工艺编码')
    return
  }
  try {
    const res = await processStepsCopy({
      source_process_code: copyForm.sourceProcessCode,
      target_process_code: copyForm.targetProcessCode,
      copy_params: copyForm.copyParams,
      overwrite: copyForm.overwrite
    })
    if (res.code === 200) {
      currentProcessCode.value = copyForm.targetProcessCode
      copyDialogVisible.value = false
      await handleLoad()
      ElMessage.success('另存为新工艺成功')
    } else {
      ElMessage.error(res.message || '另存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '另存报错')
  }
}

const openAddDialog = () => {
  addForm.stepNo = (stepList.value[stepList.value.length - 1]?.stepNo || 0) + 1
  addForm.stepName = ''
  addForm.stepGroup = ''
  addDialogVisible.value = true
}

const confirmAdd = () => {
  if (!addForm.stepNo || !addForm.stepName || !addForm.stepGroup) {
    ElMessage.warning('请完整填写工序序号/名称/组')
    return
  }
  if (stepList.value.some(s => s.stepNo === addForm.stepNo)) {
    ElMessage.error('工序序号已存在，请重新填写')
    return
  }
  stepList.value.push({ stepNo: addForm.stepNo, stepName: addForm.stepName, stepGroup: addForm.stepGroup })
  ensureGroupOption(addForm.stepGroup)
  addDialogVisible.value = false
}

const handleDelete = (row: { stepNo: number; stepName: string; stepGroup: string }, index: number) => {
  ElMessageBox.confirm(`确定删除工序【${row.stepName}】吗？`, '提示', { type: 'warning' })
    .then(() => {
      stepList.value.splice(index, 1)
    })
    .catch(() => {})
}

const catalogList = ref<Array<{ catalog_id: number; process_code: string; remark: string }>>([])
const newCode = ref('')
const newRemark = ref('')

const loadCatalog = async () => {
  try {
    const res = await processCatalogList()
    if (res.code === 200) {
      catalogList.value = res.data || []
    }
  } catch (_) {}
}

const addCatalog = async () => {
  if (!newCode.value) {
    ElMessage.warning('请输入工艺编码')
    return
  }
  try {
    const res = await processCatalogCreate({ process_code: newCode.value, remark: newRemark.value || '' })
    if (res.code === 200) {
      ElMessage.success('新增成功')
      newCode.value = ''
      newRemark.value = ''
      loadCatalog()
    } else {
      ElMessage.error(res.message || '新增失败')
    }
  } catch (e: any) {
    ElMessage.error(e.message || '新增报错')
  }
}

const updateCatalog = async (row: { catalog_id: number; process_code: string; remark: string }) => {
  try {
    const res = await processCatalogUpdate(row.catalog_id, { process_code: row.process_code, remark: row.remark })
    if (res.code === 200) {
      ElMessage.success('更新成功')
      loadCatalog()
    } else {
      ElMessage.error(res.message || '更新失败')
    }
  } catch (e: any) {
    ElMessage.error(e.message || '更新报错')
  }
}

const deleteCatalog = async (row: { catalog_id: number }) => {
  try {
    const res = await processCatalogDelete(row.catalog_id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      loadCatalog()
    } else {
      ElMessage.error(res.message || '删除失败')
    }
  } catch (e: any) {
    ElMessage.error(e.message || '删除报错')
  }
}

onMounted(() => {
  loadCatalog()
  const saved = localStorage.getItem('route_group_options')
  if (saved) {
    try {
      const arr = JSON.parse(saved)
      if (Array.isArray(arr)) stepGroupOptions.value = Array.from(new Set(arr))
    } catch (_) {}
  }
  ;['研磨组','抛光组','清洗组','检测组'].forEach(g => ensureGroupOption(g))
})

const ensureGroupOption = (g: string) => {
  if (!g) return
  const set = new Set(stepGroupOptions.value)
  set.add(g)
  stepGroupOptions.value = Array.from(set)
  localStorage.setItem('route_group_options', JSON.stringify(stepGroupOptions.value))
}
</script>

<style scoped>
.process-route-config {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}

.route-actions-main,
.route-actions-import {
  display: flex;
  align-items: center;
  gap: 10px;
}

.route-actions-main {
  padding-right: 16px;
  border-right: 1px solid var(--el-border-color-lighter);
}

.process-code-input {
  width: 220px;
}

.excel-import-upload {
  display: inline-flex;
}
.import-guide-panel {
  color: #111827;
}
.import-guide-intro,
.import-guide-section,
.import-guide-tip {
  padding: 16px 18px;
  border-radius: 14px;
  border: 1px solid #dbeafe;
}
.import-guide-intro {
  background: #f2f6fa;
  color: #4b5563;
  line-height: 1.8;
  font-weight: 700;
}
.import-guide-section {
  margin-top: 14px;
  background: #ffffff;
}
.import-guide-title {
  margin-bottom: 10px;
  font-size: 17px;
  font-weight: 800;
}
.import-guide-item {
  display: flex;
  gap: 10px;
  padding: 8px 0;
  line-height: 1.7;
  color: #4b5563;
  border-bottom: 1px dashed #dbeafe;
}
.import-guide-item:last-child {
  border-bottom: 0;
}
.import-guide-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  margin-top: 2px;
  flex-shrink: 0;
  border-radius: 999px;
  background: #648DB2;
  color: #ffffff;
  font-weight: 800;
}
.import-guide-text {
  color: #4b5563;
  line-height: 1.8;
}
.import-guide-tip {
  margin-top: 14px;
  background: #fffbeb;
  border-color: #fde68a;
  color: #92400e;
  line-height: 1.8;
  font-weight: 700;
}
:deep(.import-guide-dialog .el-dialog) {
  border-radius: 18px;
  overflow: hidden;
}

@media (max-width: 900px) {
  .page-title-container {
    align-items: flex-start;
  }

  .header-actions {
    width: 100%;
  }

  .route-actions-main {
    border-right: none;
    padding-right: 0;
  }
}
</style>
