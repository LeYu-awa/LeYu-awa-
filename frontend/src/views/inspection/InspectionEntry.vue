<template>
  <div class="inspection-entry-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>检验录入</span>
          <el-button @click="router.back()">返回</el-button>
        </div>
      </template>

      <div class="search-area mb-4">
        <el-input
          v-model="searchDispatchNo"
          placeholder="请输入或扫描派工单号"
          style="width: 300px; margin-right: 10px"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button :icon="Search" @click="handleSearch" />
          </template>
        </el-input>
      </div>

      <el-descriptions title="订单及派工信息" border v-if="currentDispatch" class="mb-4">
        <el-descriptions-item label="派工单号">{{ currentDispatch.dispatchNo }}</el-descriptions-item>
        <el-descriptions-item label="生产单号">{{ currentDispatch.orderNo }}</el-descriptions-item>
        <el-descriptions-item label="产品名称">{{ currentDispatch.productName }}</el-descriptions-item>
        <el-descriptions-item label="规格型号">{{ currentDispatch.specification }}</el-descriptions-item>
        <el-descriptions-item label="派工数量">{{ currentDispatch.dispatchQuantity }}</el-descriptions-item>
        <el-descriptions-item label="班组/人员">{{ currentDispatch.teamName }} / {{ currentDispatch.operatorName }}</el-descriptions-item>
      </el-descriptions>

      <el-divider v-if="currentDispatch" />

      <el-form
        v-if="currentDispatch"
        ref="inspectionFormRef"
        :model="inspectionForm"
        :rules="rules"
        label-width="120px"
        class="inspection-form"
      >
        <el-form-item label="检验结果" prop="result">
          <el-radio-group v-model="inspectionForm.result">
            <el-radio label="qualified">合格</el-radio>
            <el-radio label="unqualified">不合格</el-radio>
          </el-radio-group>
        </el-form-item>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="合格数量" prop="qualifiedQty">
              <el-input-number v-model="inspectionForm.qualifiedQty" :min="0" :max="currentDispatch.dispatchQuantity" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="不合格数量" prop="unqualifiedQty">
              <el-input-number v-model="inspectionForm.unqualifiedQty" :min="0" :max="currentDispatch.dispatchQuantity" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注" prop="remark">
          <el-input v-model="inspectionForm.remark" type="textarea" placeholder="请输入检验备注" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="submitForm(inspectionFormRef)">提交检验结果</el-button>
          <el-button @click="resetForm">重置</el-button>
        </el-form-item>
      </el-form>

      <el-empty v-else description="请先查询派工单号" />
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch } from 'vue'
import { useRouter } from 'vue-router'
import type { FormInstance, FormRules } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const router = useRouter()
const searchDispatchNo = ref('')
const inspectionFormRef = ref<FormInstance>()

// 模拟派工单数据
const mockDispatchData: Record<string, any> = {
  'PG202310-001': {
    dispatchNo: 'PG202310-001',
    orderNo: 'PO20231001001',
    productName: '晶圆 A',
    specification: '4英寸',
    dispatchQuantity: 100,
    teamName: '研磨班',
    operatorName: '张三'
  },
  'PG202310-002': {
    dispatchNo: 'PG202310-002',
    orderNo: 'PO20231001002',
    productName: '晶圆 B',
    specification: '6英寸',
    dispatchQuantity: 200,
    teamName: '抛光班',
    operatorName: '王五'
  }
}

const currentDispatch = ref<any>(null)

const inspectionForm = reactive({
  result: 'qualified',
  qualifiedQty: 0,
  unqualifiedQty: 0,
  remark: ''
})

const rules = reactive<FormRules>({
  result: [{ required: true, message: '请选择检验结果', trigger: 'change' }],
  qualifiedQty: [{ required: true, message: '请输入合格数量', trigger: 'blur' }],
  unqualifiedQty: [{ required: true, message: '请输入不合格数量', trigger: 'blur' }]
})

const handleSearch = () => {
  if (!searchDispatchNo.value) {
    ElMessage.warning('请输入派工单号')
    return
  }
  const data = mockDispatchData[searchDispatchNo.value]
  if (data) {
    currentDispatch.value = data
    inspectionForm.qualifiedQty = data.dispatchQuantity
    inspectionForm.unqualifiedQty = 0
    ElMessage.success('查询成功')
  } else {
    currentDispatch.value = null
    ElMessage.error('未找到该派工单')
  }
}

// 自动计算不合格数量
watch(() => inspectionForm.qualifiedQty, (val) => {
  if (currentDispatch.value) {
    inspectionForm.unqualifiedQty = currentDispatch.value.dispatchQuantity - val
  }
})

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
      if (inspectionForm.qualifiedQty + inspectionForm.unqualifiedQty !== currentDispatch.value.dispatchQuantity) {
         ElMessage.warning('合格数量 + 不合格数量必须等于派工数量')
         return
      }
      console.log('submit!', { ...inspectionForm, dispatchNo: currentDispatch.value.dispatchNo })
      ElMessage.success('检验结果提交成功！')
      // 提交后重置
      resetForm()
      searchDispatchNo.value = ''
      currentDispatch.value = null
    } else {
      console.log('error submit!', fields)
    }
  })
}

const resetForm = () => {
  if (inspectionFormRef.value) {
    inspectionFormRef.value.resetFields()
  }
  if (currentDispatch.value) {
    inspectionForm.qualifiedQty = currentDispatch.value.dispatchQuantity
    inspectionForm.unqualifiedQty = 0
  }
}
</script>
