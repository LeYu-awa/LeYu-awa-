<template>
  <div class="material-stock-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">材料库存量</div>
        <el-button type="primary" @click="handleAddInbound">材料入库</el-button>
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
      </el-table>

      <div class="footer-tip">
        <el-alert title="物料编码示例：G01.BF33.280.254" type="info" :closable="false" show-icon>
          <template #default>
            <p>
              可按“供应商编码.材料牌号.长度/宽度.厚度”维护编码，数据库中仍只保存完整物料编码。
            </p>
          </template>
        </el-alert>
      </div>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      title="材料库存录入"
      width="800px"
      top="8vh"
      :fullscreen="isMobile"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="110px">
        <el-row :gutter="20">
          <!-- 第一行：厂家信息 -->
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

          <!-- 第二行：物料基础信息 -->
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
              </el-select>
            </el-form-item>
          </el-col>

          <!-- 第三行：产品与规格 -->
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

          <!-- 第四行：规格与单位 -->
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

          <!-- 第五行：库存与预警 -->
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

          <!-- 第六行：单价与金额 -->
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

          <!-- 第七行：备注 -->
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
import { computed, onMounted, reactive, ref, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import dayjs from 'dayjs'

import { materialStockList, materialInCreate, type MaterialInboundPayload } from '@/api/material'

const loading = ref(false)
const tableData = ref<any[]>([])
const isMobile = ref(false)

const checkMobile = () => {
  isMobile.value = window.innerWidth <= 768
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialStockList()
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取库存列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存列表报错')
  } finally {
    loading.value = false
  }
}

// 材料入库相关逻辑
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

const displayAmount = computed(() => {
  const amount = (Number(form.inboundQty) || 0) * (Number(form.unitPrice) || 0)
  return amount.toFixed(2)
})

const handleAddInbound = () => {
  Object.assign(form, createDefaultForm())
  dialogVisible.value = true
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

      const res = await materialInCreate(payload)

      if (res.code === 200) {
        ElMessage.success('新增成功')
        dialogVisible.value = false
        await fetchList() // 刷新库存列表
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
  margin-bottom: 20px;
}

.form-tip {
  margin-top: 4px;
  color: #909399;
  font-size: 12px;
  line-height: 1.4;
}

.footer-tip {
  margin-top: 20px;
}
</style>
