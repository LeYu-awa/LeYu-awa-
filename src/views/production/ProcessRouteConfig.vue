<template>
  <div class="process-route-config">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">工艺路线配置</div>
        <div class="header-actions">
          <el-input v-model="currentProcessCode" placeholder="输入工艺编码" style="width: 220px; margin-right: 10px;" />
          <el-button type="primary" @click="handleLoad">加载</el-button>
          <el-button type="warning" plain class="ml-10" @click="openCopyDialog">引用另存</el-button>
          <el-button type="success" class="ml-10" @click="handleSave">保存</el-button>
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
import { ElMessage, ElMessageBox } from 'element-plus'
import { processCatalogList, processCatalogCreate, processCatalogUpdate, processCatalogDelete } from '@/api/processCatalog'
import { processStepsList, processStepsSave, processStepsCopy } from '@/api/processRoute'

const currentProcessCode = ref('')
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
.ml-10 {
  margin-left: 10px;
}
</style>
