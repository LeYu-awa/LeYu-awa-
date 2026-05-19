<template>
  <div class="process-material-rule-container">
    <el-card shadow="never">
      <div class="page-header">
        <div>
          <div class="page-title">任务/工序用料维护</div>
          <div class="page-subtitle">按工艺编码和工序维护标准单耗，排产任务会按计划数量自动生成物料需求。</div>
        </div>
        <el-button type="primary" :loading="saving" @click="saveRules">保存用料规则</el-button>
      </div>

      <el-alert
        type="info"
        show-icon
        :closable="false"
        class="mb-16"
        title="维护说明：选择工艺编码和工序后，添加该工序需要的材料，并填写单耗。系统计算缺料时会使用：排产数量 × 单耗。"
      />

      <el-form :model="queryForm" class="filter-form" label-width="90px">
        <el-row :gutter="16">
          <el-col :span="7">
            <el-form-item label="工艺编码">
              <el-select v-model="queryForm.processCode" filterable clearable placeholder="请选择工艺编码" style="width: 100%" @change="handleProcessChange">
                <el-option v-for="item in processOptions" :key="item.processCode" :label="`${item.processCode} / ${item.productName || item.productType || '-'}`" :value="item.processCode" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="7">
            <el-form-item label="工序">
              <el-select v-model="queryForm.stepName" filterable clearable placeholder="请选择工序" style="width: 100%" @change="loadRules">
                <el-option v-for="item in stepOptions" :key="item.step_name" :label="item.step_name" :value="item.step_name" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="7">
            <el-form-item label="物料搜索">
              <el-input v-model="materialKeyword" clearable placeholder="编码/名称/规格" @keyup.enter="loadMaterials" />
            </el-form-item>
          </el-col>
          <el-col :span="3">
            <el-button type="primary" plain @click="loadMaterials">查物料</el-button>
          </el-col>
        </el-row>
      </el-form>

      <el-row :gutter="16">
        <el-col :span="10">
          <div class="panel-title">材料库存</div>
          <el-table v-loading="materialLoading" :data="materialOptions" border height="520" :header-cell-style="tableHeaderStyle" :cell-style="tableCellStyle">
            <el-table-column prop="materialCode" label="物料编码" min-width="150" show-overflow-tooltip />
            <el-table-column prop="materialName" label="材料名称" width="110" show-overflow-tooltip />
            <el-table-column prop="spec" label="规格" width="110" show-overflow-tooltip />
            <el-table-column prop="unit" label="单位" width="70" />
            <el-table-column prop="currentStock" label="库存" width="80" />
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ row }">
                <el-button type="primary" link @click="addMaterial(row)">加入</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-col>

        <el-col :span="14">
          <div class="panel-title">当前工序标准用料</div>
          <el-table :data="ruleRows" border height="520" :header-cell-style="tableHeaderStyle" :cell-style="tableCellStyle">
            <el-table-column prop="material_code" label="物料编码" min-width="150" show-overflow-tooltip />
            <el-table-column prop="material_name" label="材料名称" width="120" show-overflow-tooltip />
            <el-table-column prop="specification" label="规格" width="120" show-overflow-tooltip />
            <el-table-column prop="unit" label="单位" width="70" />
            <el-table-column label="单耗" width="150">
              <template #default="{ row }">
                <el-input-number v-model="row.unit_usage" :min="0" :precision="6" :step="0.01" style="width: 120px" />
              </template>
            </el-table-column>
            <el-table-column label="备注" min-width="150">
              <template #default="{ row }">
                <el-input v-model="row.remark" placeholder="选填" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="80" fixed="right">
              <template #default="{ $index }">
                <el-button type="danger" link @click="removeRule($index)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import type { CSSProperties } from 'vue'
import { ElMessage } from 'element-plus'
import { processList } from '@/api/process'
import { processStepsList } from '@/api/processRoute'
import { materialStockList } from '@/api/material'
import { processMaterialRuleList, processMaterialRuleSave } from '@/api/processMaterialRule'

type RuleRow = {
  process_name?: string
  material_id: number
  material_code: string
  material_name: string
  specification?: string
  unit?: string
  unit_usage: number
  remark?: string
}

const loading = ref(false)
const saving = ref(false)
const materialLoading = ref(false)
const processOptions = ref<any[]>([])
const stepOptions = ref<any[]>([])
const materialOptions = ref<any[]>([])
const ruleRows = ref<RuleRow[]>([])
const materialKeyword = ref('')
const queryForm = reactive({ processCode: '', stepName: '' })

const currentProcess = computed(() => processOptions.value.find(item => item.processCode === queryForm.processCode))
const tableHeaderStyle: CSSProperties = { background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }
const tableCellStyle: CSSProperties = { textAlign: 'center' }

function normalizeProcess(item: any) {
  return {
    processCode: item.process_code || '',
    productName: item.product_name || '',
    productType: item.product_type || ''
  }
}

async function loadProcesses() {
  loading.value = true
  try {
    const res = await processList({})
    if (res.code === 200) {
      processOptions.value = (res.data || []).map(normalizeProcess)
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取工艺列表失败')
  } finally {
    loading.value = false
  }
}

async function handleProcessChange() {
  queryForm.stepName = ''
  ruleRows.value = []
  stepOptions.value = []
  if (!queryForm.processCode) return
  try {
    const res = await processStepsList(queryForm.processCode)
    if (res.code === 200) {
      stepOptions.value = res.data || []
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取工序失败')
  }
}

async function loadRules() {
  if (!queryForm.processCode || !queryForm.stepName) return
  try {
    const res = await processMaterialRuleList({ process_code: queryForm.processCode, step_name: queryForm.stepName })
    if (res.code === 200) {
      ruleRows.value = (res.data || []).map((item: any) => ({
        process_name: item.process_name || '',
        material_id: item.material_id,
        material_code: item.material_code,
        material_name: item.material_name,
        specification: item.specification,
        unit: item.unit,
        unit_usage: Number(item.unit_usage || 0),
        remark: item.remark || ''
      }))
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取用料规则失败')
  }
}

async function loadMaterials() {
  materialLoading.value = true
  try {
    const keyword = materialKeyword.value.trim()
    const params = keyword ? { materialCode: keyword } : {}
    const res = await materialStockList(params)
    if (res.code === 200) {
      materialOptions.value = res.data || []
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取物料失败')
  } finally {
    materialLoading.value = false
  }
}

function addMaterial(row: any) {
  if (!queryForm.processCode || !queryForm.stepName) {
    ElMessage.warning('请先选择工艺编码和工序')
    return
  }
  if (ruleRows.value.some(item => item.material_id === row.id)) {
    ElMessage.warning('该材料已在当前工序用料中')
    return
  }
  ruleRows.value.push({
    process_name: currentProcess.value?.productName || currentProcess.value?.productType || '',
    material_id: row.id,
    material_code: row.materialCode,
    material_name: row.materialName,
    specification: row.spec,
    unit: row.unit,
    unit_usage: 1,
    remark: ''
  })
}

function removeRule(index: number) {
  ruleRows.value.splice(index, 1)
}

async function saveRules() {
  if (!queryForm.processCode || !queryForm.stepName) {
    ElMessage.warning('请先选择工艺编码和工序')
    return
  }
  if (ruleRows.value.some(item => !item.material_id || item.unit_usage <= 0)) {
    ElMessage.warning('用料规则中的材料和单耗必须有效')
    return
  }
  saving.value = true
  try {
    const res = await processMaterialRuleSave({
      process_code: queryForm.processCode,
      step_name: queryForm.stepName,
      rules: ruleRows.value
    })
    if (res.code === 200) {
      ElMessage.success('工序用料已保存')
      await loadRules()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  loadProcesses()
  loadMaterials()
})
</script>

<style scoped>
.process-material-rule-container {
  padding: 20px;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 16px;
}
.page-title {
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
}
.page-subtitle {
  margin-top: 6px;
  color: #606266;
  font-size: 13px;
}
.mb-16 {
  margin-bottom: 16px;
}
.filter-form {
  margin-bottom: 10px;
}
.panel-title {
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 10px;
}
</style>
