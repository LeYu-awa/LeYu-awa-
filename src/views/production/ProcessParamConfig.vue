<template>
  <div class="process-param-config">
    <el-card>
      <div class="page-title-container process-param-header">
        <div class="page-title">工艺参数配置</div>
        <div class="header-actions process-param-actions">
          <QuickCreateSelect
            v-model="selectedCode"
            :options="codeSelectOptions"
            placeholder="选择或输入工艺编码"
            add-dialog-title="新增工艺编码"
            add-dialog-message="请输入新的工艺编码"
            class="process-code-select"
          />
          <div class="action-buttons">
            <el-button type="primary" @click="handleLoad">加载</el-button>
            <el-button type="success" @click="handleSave">保存</el-button>
          </div>
        </div>
      </div>
      <el-divider />
      <div v-for="group in groupedTemplatesKeys" :key="group" style="margin-bottom: 16px;">
        <div class="group-title">{{ group }}</div>
        <el-form :model="paramValues[group] || {}" label-width="120px">
          <el-row :gutter="12">
            <el-col v-for="tpl in groupedTemplates[group] || []" :key="tpl.param_field" :span="12" style="margin-bottom: 8px;">
              <el-form-item :label="tpl.param_name">
                <el-input
                  v-if="tpl.param_type === 'text'"
                  :model-value="paramValues[group]?.[tpl.param_field] || ''"
                  :placeholder="tpl.param_unit || ''"
                  @update:model-value="setParamValue(group, tpl.param_field, String($event || ''))"
                />
                <el-input
                  v-else-if="tpl.param_type === 'number'"
                  :model-value="paramValues[group]?.[tpl.param_field] || ''"
                  type="number"
                  :placeholder="tpl.param_unit || ''"
                  @update:model-value="setParamValue(group, tpl.param_field, String($event || ''))"
                />
                <el-select
                  v-else-if="tpl.param_type === 'select'"
                  :model-value="paramValues[group]?.[tpl.param_field] || ''"
                  filterable
                  @update:model-value="setParamValue(group, tpl.param_field, String($event || ''))"
                >
                  <el-option v-for="opt in parseOptions(tpl.options)" :key="opt" :label="opt" :value="opt" />
                </el-select>
                <el-input
                  v-else
                  :model-value="paramValues[group]?.[tpl.param_field] || ''"
                  @update:model-value="setParamValue(group, tpl.param_field, String($event || ''))"
                />
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { paramTemplateList, paramValuesList, paramValuesSave } from '@/api/processParams'
import QuickCreateSelect from '@/components/QuickCreateSelect.vue'

const codeSelectOptions = computed(() => codeOptions.value.map(opt => ({ label: opt, value: opt })))

type StepRow = { stepNo: number; stepName: string; stepGroup: string }
type TemplateRow = { step_name: string; param_name: string; param_field: string; param_type: string; param_unit?: string; sort_order?: number; default_value?: string; options?: string }

const selectedCode = ref('')
const codeOptions = ref<string[]>([])
const templates = ref<TemplateRow[]>([])
const groupedTemplates = reactive<Record<string, TemplateRow[]>>({})
const groupedTemplatesKeys = ref<string[]>([])
const paramValues = reactive<Record<string, Record<string, string>>>({})

const mockRoutes: Record<string, StepRow[]> = {
  'GY-001': [
    { stepNo: 1, stepName: '开料', stepGroup: '开料组' },
    { stepNo: 2, stepName: '研磨', stepGroup: '研磨组' },
    { stepNo: 3, stepName: '抛光', stepGroup: '抛光组' },
    { stepNo: 4, stepName: '清洗', stepGroup: '清洗组' }
  ]
}

const loadRouteSteps = (code: string): StepRow[] => {
  const key = `route_config:${code}`
  const local = localStorage.getItem(key)
  if (local) {
    try {
      const arr = JSON.parse(local) as Array<{ stepNo: number; stepName: string; stepGroup: string } | { sequence: number; step_name: string; step_group: string }>
      if (Array.isArray(arr)) {
        return arr.map((it: any) => ({
          stepNo: it.stepNo ?? it.sequence ?? 0,
          stepName: it.stepName ?? it.step_name ?? '',
          stepGroup: it.stepGroup ?? it.step_group ?? ''
        }))
      }
    } catch (_) {}
  }
  return mockRoutes[code] || []
}

const handleLoad = () => {
  if (!selectedCode.value) {
    ElMessage.warning('请选择工艺编码')
    return
  }
  const steps = loadRouteSteps(selectedCode.value).map(s => s.stepName)
  if (steps.length === 0) {
    ElMessage.info('未找到工序清单，请先在工艺路线配置中添加')
    return
  }
  fetchTemplatesAndValues(steps)
}

const handleSave = () => {
  if (!selectedCode.value) {
    ElMessage.warning('请选择工艺编码')
    return
  }
  const values: Array<{ step_name: string; param_field: string; param_value: string; param_unit?: string }> = []
  groupedTemplatesKeys.value.forEach(step => {
    (groupedTemplates[step] || []).forEach(t => {
      const v = (paramValues[step] || {})[t.param_field] ?? ''
      values.push({ step_name: step, param_field: t.param_field, param_value: String(v || ''), param_unit: t.param_unit || '' })
    })
  })
  paramValuesSave({ process_code: selectedCode.value, values }).then((res: any) => {
    if (res.code === 200) {
      ElMessage.success('保存成功')
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  }).catch((e: any) => {
    ElMessage.error(e.message || '保存报错')
  })
}

onMounted(() => {
  const keys = Object.keys(localStorage).filter(k => k.startsWith('route_config:'))
  const codes = keys.map(k => k.replace('route_config:', ''))
  const set = new Set<string>(codes)
  Object.keys(mockRoutes).forEach(c => set.add(c))
  codeOptions.value = Array.from(set)
})

const parseOptions = (s?: string): string[] => {
  if (!s) return []
  try {
    const arr = JSON.parse(s)
    if (Array.isArray(arr)) return arr.map(x => String(x))
  } catch (_) {}
  return s.split(',').map(x => x.trim()).filter(Boolean)
}

const defaultTemplatesForStep = (step: string): TemplateRow[] => {
  const s = step || ''
  if (s.includes('研磨')) {
    return [
      { step_name: step, param_name: '研磨规格', param_field: 'grinding_spec', param_type: 'text', param_unit: 'mm' },
      { step_name: step, param_name: '中心厚度', param_field: 'grinding_center_thickness', param_type: 'number', param_unit: 'mm' },
      { step_name: step, param_name: '研磨公差', param_field: 'grinding_tolerance', param_type: 'text', param_unit: 'mm' }
    ]
  }
  if (s.includes('抛光')) {
    return [
      { step_name: step, param_name: '粗抛规格', param_field: 'rough_polish_spec', param_type: 'text', param_unit: 'mm' },
      { step_name: step, param_name: '精抛规格', param_field: 'fine_polish_spec', param_type: 'text', param_unit: 'mm' },
      { step_name: step, param_name: '精抛中心厚度', param_field: 'fine_polish_center_thickness', param_type: 'number', param_unit: 'mm' },
      { step_name: step, param_name: '精抛公差', param_field: 'fine_polish_tolerance', param_type: 'text', param_unit: 'mm' }
    ]
  }
  if (s.includes('清洗')) {
    return [
      { step_name: step, param_name: '清洗时间', param_field: 'cleaning_time', param_type: 'number', param_unit: '分钟' },
      { step_name: step, param_name: '清洗温度', param_field: 'cleaning_temperature', param_type: 'number', param_unit: '°C' }
    ]
  }
  return [
    { step_name: step, param_name: '规格', param_field: 'spec', param_type: 'text', param_unit: 'mm' }
  ]
}

const setParamValue = (group: string, field: string, value: string) => {
  if (!paramValues[group]) {
    paramValues[group] = {}
  }
  paramValues[group][field] = value
}

const fetchTemplatesAndValues = async (steps: string[]) => {
  try {
    const tplRes: any = await paramTemplateList({ process_code: selectedCode.value })
    if (tplRes.code === 200) {
      templates.value = (tplRes.data || []) as TemplateRow[]
    } else {
      templates.value = []
    }
  } catch (_) {
    templates.value = []
  }
  groupedTemplatesKeys.value = steps
  groupedTemplatesKeys.value.forEach(step => {
    const list = templates.value.filter(t => t.step_name === step).sort((a, b) => (a.sort_order || 0) - (b.sort_order || 0))
    groupedTemplates[step] = list.length > 0 ? list : defaultTemplatesForStep(step)
    const init: Record<string, string> = {}
    ;(groupedTemplates[step] || []).forEach(t => {
      init[t.param_field] = t.default_value || ''
    })
    paramValues[step] = init
  })
  try {
    const valRes: any = await paramValuesList({ process_code: selectedCode.value })
    if (valRes.code === 200) {
      const list: Array<{ step_name: string; param_field: string; param_value: string }> = valRes.data || []
      list.forEach(v => {
        const stepValues = paramValues[v.step_name] || (paramValues[v.step_name] = {})
        stepValues[v.param_field] = v.param_value
      })
    }
  } catch (_) {}
  ElMessage.success('工序与参数模板已加载')
}
</script>

<style scoped>
.process-param-config {
  padding: 20px;
}

.process-param-header {
  align-items: flex-start;
  gap: 16px;
}

.process-param-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 12px;
}

.process-code-select {
  width: 260px;
  flex: 0 0 260px;
}

.action-buttons {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: nowrap;
}

.action-buttons :deep(.el-button + .el-button) {
  margin-left: 0;
}

.ml-10 {
  margin-left: 10px;
}

.group-title {
  font-size: 16px;
  font-weight: bold;
  margin-bottom: 8px;
}

@media (max-width: 768px) {
  .process-param-header {
    flex-direction: column;
  }

  .process-param-actions {
    width: 100%;
    justify-content: flex-start;
  }

  .process-code-select {
    width: 100%;
    flex: 1 1 100%;
  }
}
</style>
