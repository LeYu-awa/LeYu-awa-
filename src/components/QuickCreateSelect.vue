<template>
  <div class="quick-create-select">
    <el-select
      :model-value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      :clearable="clearable"
      :filterable="filterable"
      :allow-create="allowCreate"
      :default-first-option="defaultFirstOption"
      :reserve-keyword="reserveKeyword"
      class="quick-create-select__control"
      @update:modelValue="handleUpdate"
      @change="handleChange"
      @blur="handleBlur"
      @keyup.enter="handleEnter"
    >
      <el-option
        v-for="item in mergedOptions"
        :key="String(item.value)"
        :label="item.label"
        :value="item.value"
        :disabled="item.disabled"
      />
    </el-select>
    <el-button v-if="showAddButton" type="primary" plain @click="handleQuickAdd">
      <el-icon><Plus /></el-icon>
    </el-button>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessageBox } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'

interface SelectOption {
  label: string
  value: string | number
  disabled?: boolean
}

const props = withDefaults(defineProps<{
  modelValue?: string | number | null
  options?: SelectOption[]
  placeholder?: string
  disabled?: boolean
  clearable?: boolean
  filterable?: boolean
  allowCreate?: boolean
  defaultFirstOption?: boolean
  reserveKeyword?: boolean
  showAddButton?: boolean
  addDialogTitle?: string
  addDialogMessage?: string
  addInputPlaceholder?: string
  addInputErrorMessage?: string
}>(), {
  modelValue: '',
  options: () => [],
  placeholder: '请选择或输入',
  disabled: false,
  clearable: true,
  filterable: true,
  allowCreate: true,
  defaultFirstOption: true,
  reserveKeyword: true,
  showAddButton: true,
  addDialogTitle: '新增选项',
  addDialogMessage: '请输入新的选项',
  addInputPlaceholder: '请输入内容',
  addInputErrorMessage: '内容不能为空'
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number): void
  (e: 'change', value: string | number): void
  (e: 'quick-add', option: SelectOption): void
}>()

const manualOptions = ref<SelectOption[]>([])

watch(
  () => props.options,
  (nextOptions) => {
    const existingValues = new Set((nextOptions || []).map(item => String(item.value)))
    manualOptions.value = manualOptions.value.filter(item => !existingValues.has(String(item.value)))
  },
  { deep: true }
)

const mergedOptions = computed(() => {
  const merged = [...(props.options || []), ...manualOptions.value]
  const seen = new Set<string>()
  return merged.filter(item => {
    const key = String(item.value)
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
})

const ensureManualOption = (rawValue: string | number) => {
  const normalized = String(rawValue).trim()
  if (!normalized) return null

  const existed = mergedOptions.value.find(item => String(item.value) === normalized)
  if (existed) return existed

  const option = { label: normalized, value: normalized }
  manualOptions.value = [option, ...manualOptions.value]
  return option
}

const handleUpdate = (value: any) => {
  if (props.allowCreate && value) {
    ensureManualOption(value)
  }
  emit('update:modelValue', value)
}

const handleChange = (value: any) => {
  if (props.allowCreate && value) {
    ensureManualOption(value)
  }
  emit('change', value)
}

const handleBlur = (event: any) => {
  if (props.allowCreate) {
    const value = event.target.value
    if (value) {
      const option = ensureManualOption(value)
      if (option) {
        emit('update:modelValue', option.value)
        emit('change', option.value)
      }
    }
  }
}

const handleEnter = (event: any) => {
  if (props.allowCreate) {
    const value = event.target.value
    if (value) {
      const option = ensureManualOption(value)
      if (option) {
        emit('update:modelValue', option.value)
        emit('change', option.value)
      }
    }
  }
}

const handleQuickAdd = async () => {
  try {
    const result = await ElMessageBox.prompt(props.addDialogMessage, props.addDialogTitle, {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      inputValue: typeof props.modelValue === 'string' || typeof props.modelValue === 'number' ? String(props.modelValue) : '',
      inputPlaceholder: props.addInputPlaceholder,
      inputPattern: /\S+/,
      inputErrorMessage: props.addInputErrorMessage
    }) as unknown as { value: string }

    const option = ensureManualOption(result.value)
    if (!option) return

    emit('quick-add', option)
    emit('update:modelValue', option.value)
    emit('change', option.value)
  } catch (_) {}
}
</script>

<style scoped>
.quick-create-select {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.quick-create-select__control {
  flex: 1;
}
</style>
