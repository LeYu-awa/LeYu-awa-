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
            <el-form-item label="生产单号" prop="workOrderId">
              <el-select 
                v-model="dispatchForm.workOrderId" 
                placeholder="请选择生产单号" 
                style="width: 100%"
                filterable
              >
                <el-option
                  v-for="item in workOrders"
                  :key="item.work_order_id"
                  :label="item.work_order_no"
                  :value="item.work_order_id"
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
                  v-for="item in teams"
                  :key="item.team_id"
                  :label="item.team_name"
                  :value="item.team_id"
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
                  v-for="item in operators"
                  :key="item.employee_id"
                  :label="item.employee_name"
                  :value="item.employee_id"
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
                value-format="YYYY-MM-DD"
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
        <p><strong>生产单号：</strong>{{ getWorkOrderNo(dispatchForm.workOrderId) }}</p>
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
import { dispatchCreate, dispatchReference, teamList, teamMembers, workOrderOptions } from '@/api/production'

interface DispatchForm {
  dispatchNo: string
  workOrderId: number | null
  teamId: number | null
  operatorId: number | null
  dispatchDate: string
  quantity: number
  remark: string
}

const dispatchFormRef = ref<FormInstance>()
const printVisible = ref(false)

const dispatchForm = reactive<DispatchForm>({
  dispatchNo: '',
  workOrderId: null,
  teamId: null,
  operatorId: null,
  dispatchDate: dayjs().format('YYYY-MM-DD'),
  quantity: 0,
  remark: ''
})

const workOrders = ref<any[]>([])
const teams = ref<any[]>([])
const operators = ref<any[]>([])

const rules = reactive<FormRules>({
  workOrderId: [{ required: true, message: '请选择生产单号', trigger: 'change' }],
  teamId: [{ required: true, message: '请选择班组', trigger: 'change' }],
  operatorId: [{ required: true, message: '请选择操作人员', trigger: 'change' }],
  dispatchDate: [{ required: true, message: '请选择派工日期', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入数量', trigger: 'blur' }]
})

const loadReference = async () => {
  const res: any = await dispatchReference()
  if (res.code === 200 && res.data) {
    dispatchForm.dispatchNo = res.data.dispatch_no
    dispatchForm.dispatchDate = res.data.dispatch_date || dayjs().format('YYYY-MM-DD')
  }
}

const loadWorkOrders = async () => {
  const res: any = await workOrderOptions()
  if (res.code === 200) {
    workOrders.value = res.data || []
  }
}

const loadTeams = async () => {
  const res: any = await teamList()
  if (res.code === 200) {
    teams.value = res.data || []
  }
}

onMounted(async () => {
  await Promise.all([loadReference(), loadWorkOrders(), loadTeams()])
})

const handleTeamChange = async (val: number) => {
  dispatchForm.operatorId = null
  operators.value = []
  const res: any = await teamMembers(val)
  if (res.code === 200) {
    operators.value = res.data || []
  }
}

const resetForm = (formEl: FormInstance | undefined) => {
  if (!formEl) return
  formEl.resetFields()
  operators.value = []
  dispatchForm.workOrderId = null
  dispatchForm.teamId = null
  dispatchForm.operatorId = null
  dispatchForm.quantity = 0
  dispatchForm.remark = ''
  loadReference()
}

const handlePrint = () => {
  printVisible.value = true
}

const confirmPrint = () => {
  window.print()
  printVisible.value = false
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (!valid) return
    if (!dispatchForm.workOrderId || !dispatchForm.teamId || !dispatchForm.operatorId) return

    const res: any = await dispatchCreate({
      dispatch_no: dispatchForm.dispatchNo,
      work_order_id: dispatchForm.workOrderId,
      team_id: dispatchForm.teamId,
      operator_id: dispatchForm.operatorId,
      dispatch_date: dispatchForm.dispatchDate,
      quantity: dispatchForm.quantity,
      remark: dispatchForm.remark
    })
    if (res.code === 200) {
      ElMessage.success('派工成功！')
      await loadReference()
    } else {
      ElMessage.error(res.message || '派工失败')
    }
  })
}

const getTeamName = (id: number | null) => teams.value.find((t: any) => t.team_id === id)?.team_name || ''
const getOperatorName = (id: number | null) => operators.value.find((o: any) => o.employee_id === id)?.employee_name || ''
const getWorkOrderNo = (id: number | null) => workOrders.value.find((w: any) => w.work_order_id === id)?.work_order_no || ''

</script>
