<template>
  <div class="production-dispatch-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>生产派工</span>
          <el-button type="primary" :icon="Printer" @click="handlePrint">打印派工单</el-button>
        </div>
      </template>

      <el-form
        ref="dispatchFormRef"
        :model="dispatchForm"
        :rules="rules"
        label-width="120px"
        class="dispatch-form"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工单号">
              <el-input v-model="dispatchForm.dispatchNo" disabled placeholder="自动生成" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="生产单号" prop="orderNo">
              <el-select 
                v-model="dispatchForm.orderNo" 
                placeholder="请选择生产单号" 
                style="width: 100%"
                filterable
              >
                <el-option
                  v-for="item in orderList"
                  :key="item.orderNo"
                  :label="item.orderNo + ' - ' + item.productName"
                  :value="item.orderNo"
                />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="生产班组" prop="teamId">
              <el-select 
                v-model="dispatchForm.teamId" 
                placeholder="请选择班组" 
                style="width: 100%"
                @change="handleTeamChange"
              >
                <el-option
                  v-for="item in teamList"
                  :key="item.id"
                  :label="item.name"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="操作人员" prop="operatorId">
              <el-select 
                v-model="dispatchForm.operatorId" 
                placeholder="请选择操作人员" 
                style="width: 100%"
                :disabled="!dispatchForm.teamId"
              >
                <el-option
                  v-for="item in currentOperators"
                  :key="item.id"
                  :label="item.name"
                  :value="item.id"
                />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工日期" prop="dispatchDate">
              <el-date-picker
                v-model="dispatchForm.dispatchDate"
                type="date"
                placeholder="选择日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="派工数量" prop="quantity">
              <el-input-number v-model="dispatchForm.quantity" :min="1" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-form-item label="备注" prop="remark">
          <el-input v-model="dispatchForm.remark" type="textarea" placeholder="请输入备注" />
        </el-form-item>

        <el-form-item>
          <el-button type="primary" @click="submitForm(dispatchFormRef)">确认派工</el-button>
          <el-button @click="resetForm(dispatchFormRef)">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 打印预览弹窗 (简化版) -->
    <el-dialog
      v-model="printVisible"
      title="派工单预览"
      width="50%"
    >
      <div class="print-preview">
        <h3>生产派工单</h3>
        <p><strong>单号：</strong>{{ dispatchForm.dispatchNo }}</p>
        <p><strong>生产单号：</strong>{{ dispatchForm.orderNo }}</p>
        <p><strong>班组：</strong>{{ getTeamName(dispatchForm.teamId) }}</p>
        <p><strong>操作人：</strong>{{ getOperatorName(dispatchForm.operatorId) }}</p>
        <p><strong>数量：</strong>{{ dispatchForm.quantity }}</p>
        <p><strong>日期：</strong>{{ dispatchForm.dispatchDate }}</p>
      </div>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="printVisible = false">取消</el-button>
          <el-button type="primary" @click="confirmPrint">打印</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Printer } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

interface DispatchForm {
  dispatchNo: string
  orderNo: string
  teamId: string
  operatorId: string
  dispatchDate: string
  quantity: number
  remark: string
}

const dispatchFormRef = ref<FormInstance>()
const printVisible = ref(false)

const dispatchForm = reactive<DispatchForm>({
  dispatchNo: '',
  orderNo: '',
  teamId: '',
  operatorId: '',
  dispatchDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  remark: ''
})

// 模拟数据
const orderList = [
  { orderNo: 'PO20231001001', productName: '晶圆 A' },
  { orderNo: 'PO20231001002', productName: '晶圆 B' }
]

const teamList = [
  { id: 't001', name: '研磨班' },
  { id: 't002', name: '抛光班' },
  { id: 't003', name: '清洗班' }
]

const operatorData: Record<string, { id: string; name: string }[]> = {
  't001': [
    { id: 'op001', name: '张三' },
    { id: 'op002', name: '李四' }
  ],
  't002': [
    { id: 'op003', name: '王五' },
    { id: 'op004', name: '赵六' }
  ],
  't003': [
    { id: 'op005', name: '孙七' }
  ]
}

const currentOperators = ref<{ id: string; name: string }[]>([])

const rules = reactive<FormRules>({
  orderNo: [{ required: true, message: '请选择生产单号', trigger: 'change' }],
  teamId: [{ required: true, message: '请选择班组', trigger: 'change' }],
  operatorId: [{ required: true, message: '请选择操作人员', trigger: 'change' }],
  dispatchDate: [{ required: true, message: '请选择派工日期', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入数量', trigger: 'blur' }]
})

const generateDispatchNo = () => {
  const date = dayjs().format('YYYYMM')
  const random = Math.floor(Math.random() * 1000).toString().padStart(3, '0')
  dispatchForm.dispatchNo = `PG${date}-${random}`
}

onMounted(() => {
  generateDispatchNo()
})

const handleTeamChange = (val: string) => {
  dispatchForm.operatorId = ''
  currentOperators.value = operatorData[val] || []
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid, fields) => {
    if (valid) {
      console.log('submit!', dispatchForm)
      ElMessage.success('派工成功！')
      generateDispatchNo() // 重新生成单号
    } else {
      console.log('error submit!', fields)
    }
  })
}

const resetForm = (formEl: FormInstance | undefined) => {
  if (!formEl) return
  formEl.resetFields()
  currentOperators.value = []
  generateDispatchNo()
}

const handlePrint = () => {
  printVisible.value = true
}

const confirmPrint = () => {
  window.print()
  printVisible.value = false
}

const getTeamName = (id: string) => teamList.find(t => t.id === id)?.name || ''
const getOperatorName = (id: string) => currentOperators.value.find(o => o.id === id)?.name || ''

</script>
