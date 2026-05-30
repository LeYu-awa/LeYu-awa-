<template>
  <div class="production-cost-rate-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">成本费率配置</div>
        <el-button type="primary" @click="handleAdd">新增费率</el-button>
      </div>

      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-form-item label="产品类型">
            <el-input v-model="searchForm.productType" placeholder="请输入产品类型" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
            <el-button @click="handleReset">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-alert
        type="info"
        :closable="false"
        show-icon
        title="按产品类型维护单件人工费、单件设备费、单件制造费用；生产单成本核算页面会自动读取并参与完整成本粗算。"
        class="info-alert"
      />

      <el-table :data="tableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="product_type" label="产品类型" min-width="180">
          <template #default="{ row }">{{ getProductTypeName(row.product_type) }}</template>
        </el-table-column>
        <el-table-column prop="labor_cost_per_unit" label="单件人工费" min-width="120">
          <template #default="{ row }">{{ formatCurrency(row.labor_cost_per_unit) }}</template>
        </el-table-column>
        <el-table-column prop="equipment_cost_per_unit" label="单件设备费" min-width="120">
          <template #default="{ row }">{{ formatCurrency(row.equipment_cost_per_unit) }}</template>
        </el-table-column>
        <el-table-column prop="overhead_cost_per_unit" label="单件制造费" min-width="120">
          <template #default="{ row }">{{ formatCurrency(row.overhead_cost_per_unit) }}</template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="220" show-overflow-tooltip />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增成本费率' : '编辑成本费率'"
      width="680px"
      destroy-on-close
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="rules"
        label-width="120px"
      >
        <el-form-item label="产品类型" prop="product_type">
          <el-input v-model="formData.product_type" placeholder="请输入产品类型，如 砂轮、切割片、其他" />
        </el-form-item>
        <el-form-item label="单件人工费" prop="labor_cost_per_unit">
          <el-input-number v-model="formData.labor_cost_per_unit" :min="0" :precision="4" style="width: 100%" />
        </el-form-item>
        <el-form-item label="单件设备费" prop="equipment_cost_per_unit">
          <el-input-number v-model="formData.equipment_cost_per_unit" :min="0" :precision="4" style="width: 100%" />
        </el-form-item>
        <el-form-item label="单件制造费" prop="overhead_cost_per_unit">
          <el-input-number v-model="formData.overhead_cost_per_unit" :min="0" :precision="4" style="width: 100%" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="formData.remark" type="textarea" :rows="3" placeholder="可填写费率来源、适用说明等" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="submitForm">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import {
  createProductionCostRate,
  deleteProductionCostRate,
  getProductionCostRateList,
  updateProductionCostRate
} from '@/api/productionCostRate'
import { useDict } from '@/utils/dict'
import { getProductTypeLabel } from '@/utils/productType'

type CostRateForm = {
  id: number
  product_type: string
  labor_cost_per_unit: number
  equipment_cost_per_unit: number
  overhead_cost_per_unit: number
  remark: string
}

const searchForm = reactive({
  productType: ''
})

const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const tableData = ref<any[]>([])
const formRef = ref<FormInstance>()
const productTypeDict = useDict('product_type')

const getProductTypeName = (value: string) => getProductTypeLabel(productTypeDict.value, value, '-')

const formData = reactive<CostRateForm>({
  id: 0,
  product_type: '',
  labor_cost_per_unit: 0,
  equipment_cost_per_unit: 0,
  overhead_cost_per_unit: 0,
  remark: ''
})

const rules = reactive<FormRules<CostRateForm>>({
  product_type: [{ required: true, message: '请输入产品类型', trigger: 'blur' }]
})

const formatCurrency = (value: number) => Number(value || 0).toFixed(4)

const resetForm = () => {
  Object.assign(formData, {
    id: 0,
    product_type: '',
    labor_cost_per_unit: 0,
    equipment_cost_per_unit: 0,
    overhead_cost_per_unit: 0,
    remark: ''
  })
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await getProductionCostRateList({
      product_type: searchForm.productType.trim()
    })
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取成本费率配置失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取成本费率配置失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const handleReset = () => {
  searchForm.productType = ''
  fetchList()
}

const handleAdd = () => {
  dialogType.value = 'add'
  resetForm()
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogType.value = 'edit'
  Object.assign(formData, {
    id: Number(row.id || 0),
    product_type: row.product_type || '',
    labor_cost_per_unit: Number(row.labor_cost_per_unit) || 0,
    equipment_cost_per_unit: Number(row.equipment_cost_per_unit) || 0,
    overhead_cost_per_unit: Number(row.overhead_cost_per_unit) || 0,
    remark: row.remark || ''
  })
  dialogVisible.value = true
}

const submitForm = async () => {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitLoading.value = true
  try {
    const payload = {
      product_type: formData.product_type.trim(),
      labor_cost_per_unit: Number(formData.labor_cost_per_unit) || 0,
      equipment_cost_per_unit: Number(formData.equipment_cost_per_unit) || 0,
      overhead_cost_per_unit: Number(formData.overhead_cost_per_unit) || 0,
      remark: formData.remark.trim()
    }

    const res = dialogType.value === 'add'
      ? await createProductionCostRate(payload)
      : await updateProductionCostRate(formData.id, payload)

    if (res.code === 200) {
      ElMessage.success(dialogType.value === 'add' ? '新增成功' : '更新成功')
      dialogVisible.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存失败')
  } finally {
    submitLoading.value = false
  }
}

const handleDelete = async (row: any) => {
  try {
    await ElMessageBox.confirm(`确认删除产品类型“${row.product_type}”的成本费率配置吗？`, '提示', {
      type: 'warning'
    })
    const res = await deleteProductionCostRate(Number(row.id))
    if (res.code === 200) {
      ElMessage.success('删除成功')
      fetchList()
    } else {
      ElMessage.error(res.message || '删除失败')
    }
  } catch {
    // ignore
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.production-cost-rate-management-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #303133;
}

.search-bar {
  margin-bottom: 16px;
}

.info-alert {
  margin-bottom: 12px;
}

.dialog-footer {
  display: inline-flex;
  gap: 10px;
}
</style>
