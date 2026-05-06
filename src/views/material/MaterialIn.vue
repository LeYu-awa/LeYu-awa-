<template>
  <div class="material-in-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">材料入库</div>
        <el-button type="primary" @click="handleAdd">新增入库</el-button>
      </div>

      <div class="search-area">
        <el-input
          v-model="searchKeyword"
          placeholder="请输入物料编码查询"
          clearable
          @clear="handleSearch"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button @click="handleSearch">
              <el-icon><Search /></el-icon>
            </el-button>
          </template>
        </el-input>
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
        <el-table-column prop="inboundNo" label="入库单号" width="170" />
        <el-table-column prop="inboundTypeLabel" label="入库类别" width="110" />
        <el-table-column prop="inboundDate" label="入库日期" width="120" />
        <el-table-column prop="inboundBy" label="入库人" width="100" />
        <el-table-column prop="supplierName" label="厂家" width="140" />
        <el-table-column prop="supplierCode" label="供应商编码" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="inboundQty" label="入库数量" width="100" />
        <el-table-column prop="receivedQty" label="来料数量" width="100" />
        <el-table-column prop="unitPrice" label="单价" width="90" />
        <el-table-column prop="amount" label="金额" width="100" />
        <el-table-column prop="warehouseLocation" label="仓库位置" width="120" />
        <el-table-column prop="currentStock" label="当前库存" width="100" />
        <el-table-column prop="description" label="说明" min-width="140" />
        <el-table-column prop="remark" label="备注" min-width="140" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增材料入库' : '编辑材料入库'"
      width="900px"
      top="6vh"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-row :gutter="18">
          <el-col :span="12">
            <el-form-item label="入库单号" prop="inboundNo">
              <el-input
                v-model="form.inboundNo"
                placeholder="留空自动生成，例如 RKZ20260306001"
              />
              <div class="form-tip">
                规则：RK + 供应商编码字母部分 + 年月日 + 当日批次，提取不到字母时默认使用 X。
              </div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="入库类别" prop="inboundType">
              <el-select v-model="form.inboundType" style="width: 100%">
                <el-option label="外购" value="purchase" />
                <el-option label="自制" value="self_made" />
                <el-option label="外协" value="outsource" />
              </el-select>
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="入库日期" prop="inboundDate">
              <el-date-picker
                v-model="form.inboundDate"
                type="date"
                value-format="YYYY-MM-DD"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="入库人" prop="inboundBy">
              <el-input v-model="form.inboundBy" placeholder="请输入入库人" />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="供应商编码" prop="supplierCode">
              <el-input v-model="form.supplierCode" placeholder="请输入供应商编码" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="厂家" prop="supplierName">
              <el-input v-model="form.supplierName" placeholder="请输入厂家名称" />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="物料编码" prop="materialCode">
              <el-input v-model="form.materialCode" placeholder="请输入物料编码" />
              <div class="form-tip">物料编码由人工维护，系统不自动生成。</div>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="材料类型" prop="materialCategory">
              <el-select v-model="form.materialCategory" style="width: 100%">
                <el-option label="原材料" value="raw_material" />
                <el-option label="主辅材料" value="main_aux_material" />
              </el-select>
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="产品类型" prop="productType">
              <el-input v-model="form.productType" placeholder="请输入产品类型" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="材料名称" prop="materialName">
              <el-input v-model="form.materialName" placeholder="请输入材料名称" />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="规格(mm)" prop="spec">
              <el-input v-model="form.spec" placeholder="请输入规格" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="单位" prop="unit">
              <el-input v-model="form.unit" placeholder="请输入单位" />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="入库数量" prop="inboundQty">
              <el-input-number v-model="form.inboundQty" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="来料数量" prop="receivedQty">
              <el-input-number v-model="form.receivedQty" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="单价" prop="unitPrice">
              <el-input-number v-model="form.unitPrice" :min="0" :precision="4" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="金额">
              <el-input :model-value="displayAmount" disabled />
            </el-form-item>
          </el-col>

          <el-col :span="12">
            <el-form-item label="仓库位置" prop="warehouseLocation">
              <el-input v-model="form.warehouseLocation" placeholder="请输入仓库位置" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最低库存" prop="minStock">
              <el-input-number v-model="form.minStock" :min="0" :precision="2" style="width: 100%" />
            </el-form-item>
          </el-col>

          <el-col :span="24">
            <el-form-item label="说明" prop="description">
              <el-input v-model="form.description" type="textarea" :rows="2" placeholder="请输入说明" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注" prop="remark">
              <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="submitForm(formRef)">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import dayjs from 'dayjs'

import {
  materialInCreate,
  materialInDelete,
  materialInList,
  materialInUpdate,
  type MaterialInboundPayload
} from '@/api/material'

interface MaterialInboundRecord extends MaterialInboundPayload {
  id: number
  inboundNo?: string
  inboundTypeLabel?: string
  inboundDate?: string
  inboundBy?: string
  supplierCode?: string
  supplierName?: string
  materialCode?: string
  materialCategory?: string
  materialCategoryLabel?: string
  productType?: string
  materialName?: string
  spec?: string
  unit?: string
  inboundQty?: number
  receivedQty?: number
  unitPrice?: number
  amount?: number
  warehouseLocation?: string
  currentStock?: number
  description?: string
  remark?: string
  minStock?: number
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

const searchKeyword = ref('')
const tableData = ref<MaterialInboundRecord[]>([])
const loading = ref(false)
const submitting = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const currentEditId = ref<number | null>(null)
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
  inboundQty: [{ required: true, message: '请输入入库数量', trigger: 'change' }]
})

const displayAmount = computed(() => {
  const amount = (Number(form.inboundQty) || 0) * (Number(form.unitPrice) || 0)
  return amount.toFixed(2)
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialInList({
      materialCode: searchKeyword.value
    })
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取入库列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取入库列表报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

const resetForm = () => {
  currentEditId.value = null
  Object.assign(form, createDefaultForm())
}

const handleAdd = () => {
  dialogType.value = 'add'
  resetForm()
  dialogVisible.value = true
}

const handleEdit = (row: MaterialInboundRecord) => {
  dialogType.value = 'edit'
  currentEditId.value = row.id
  Object.assign(form, createDefaultForm(), {
    ...row,
    inboundDate: normalizeDateValue(row.inboundDate),
    warehouseLocation: row.warehouseLocation || row.location || '',
    unitPrice: row.unitPrice ?? row.price ?? 0,
    amount: row.amount ?? 0
  })
  dialogVisible.value = true
}

const handleDelete = (row: MaterialInboundRecord) => {
  ElMessageBox.confirm(`确认删除入库记录 "${row.inboundNo}" 吗？`, '提示', {
    type: 'warning'
  })
    .then(async () => {
      const res = await materialInDelete(row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        await fetchList()
      } else {
        ElMessage.error(res.message || '删除失败')
      }
    })
    .catch(() => {})
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (!valid) return

    submitting.value = true
    try {
      const payload: MaterialInboundPayload = {
        ...form,
        inboundNo: (form.inboundNo || '').trim(),
        supplierCode: (form.supplierCode || '').trim(),
        supplierName: (form.supplierName || '').trim(),
        materialCode: (form.materialCode || '').trim(),
        productType: (form.productType || '').trim(),
        materialName: (form.materialName || '').trim(),
        spec: (form.spec || '').trim(),
        unit: (form.unit || '').trim(),
        warehouseLocation: (form.warehouseLocation || '').trim(),
        description: (form.description || '').trim(),
        remark: (form.remark || '').trim(),
        amount: Number(displayAmount.value)
      }

      const res =
        dialogType.value === 'add'
          ? await materialInCreate(payload)
          : await materialInUpdate(currentEditId.value as number, payload)

      if (res.code === 200) {
        ElMessage.success(dialogType.value === 'add' ? '新增成功' : '更新成功')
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

const normalizeDateValue = (value?: string) => {
  if (!value) return dayjs().format('YYYY-MM-DD')
  return value.includes('/') ? dayjs(value, 'YYYY/MM/DD').format('YYYY-MM-DD') : value
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-in-container {
  padding: 20px;
}

.page-title-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 20px;
}

.search-area {
  margin-bottom: 20px;
  width: 320px;
}

.form-tip {
  margin-top: 4px;
  color: #909399;
  font-size: 12px;
  line-height: 1.4;
}
</style>
