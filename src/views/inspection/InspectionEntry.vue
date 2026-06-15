<template>
  <div class="inspection-page">
    <!-- 左侧主内容区 -->
    <div class="main-content">
      <div class="content-card">
      <div class="page-header">
        <div class="header-left">
          <div class="page-title">检测录入</div>
          <div v-if="currentDispatchNo" class="current-order">
            当前派工单：<el-tag type="primary">{{ currentDispatchNo }}</el-tag>
            <el-tag v-if="isWipDefectiveSource" type="danger" effect="plain" class="source-tag">半成品不良闭环</el-tag>
          </div>
        </div>
        <div class="header-right">
          <el-button class="manual-entry-btn" icon="Plus" @click="showManualEntry">手动录入</el-button>
        </div>
      </div>

      <!-- 报工单报表 UI (按照图片原型设计) -->
      <div class="report-container" v-if="isInfoLoaded">
        <div class="report-table">
          <!-- 标题行 -->
          <div class="report-row title-row">
            <div class="report-cell full-width center">铜陵智芯半导体有限公司</div>
          </div>
          <!-- 第一行：工序与操作人 -->
          <div class="report-row basic-row">
            <div class="report-cell label span-2">工序</div>
            <div class="report-cell value span-4 nowrap-cell">{{ dispatchInfo.processName || '-' }}</div>
            <div class="report-cell label span-2">操作人</div>
            <div class="report-cell value span-4 nowrap-cell">{{ displayOperatorName }}</div>
          </div>
          <!-- 第二行：派工日期 + 派工单号 -->
          <div class="report-row basic-row">
            <div class="report-cell label span-2">派工日期</div>
            <div class="report-cell value span-4 nowrap-cell">{{ dispatchInfo.dispatchDate || '-' }}</div>
            <div class="report-cell label span-2">派工单号</div>
            <div class="report-cell value span-4 nowrap-cell">{{ dispatchInfo.dispatchNo || '-' }}</div>
          </div>
          <!-- 第三行：加工厚度与加工公差 -->
          <div class="report-row size-row">
            <div class="report-cell label span-2">加工厚度</div>
            <div class="report-cell value editable-param-cell readonly-param-cell span-3 nowrap-cell">
              {{ dispatchInfo.thickness || '-' }}
            </div>
            <div class="report-cell unit span-1">mm</div>
            <div class="report-cell label span-2">加工公差</div>
            <div class="report-cell value editable-param-cell readonly-param-cell span-3 nowrap-cell">
              {{ dispatchInfo.tolerance || '-' }}
            </div>
            <div class="report-cell unit span-1">mm</div>
          </div>
          <!-- 第四行：检验数据表头 -->
          <div class="report-row header-row metrics-row">
            <div class="report-cell span-3">检验员</div>
            <div class="report-cell span-3">检验数量</div>
            <div class="report-cell span-3">合格数</div>
            <div class="report-cell span-3">合格率</div>
          </div>
          <div class="report-row input-row metrics-row">
            <div class="report-cell inspector-cell span-3">
              <el-select
                v-model="entryForm.inspector"
                filterable
                allow-create
                default-first-option
                placeholder="请选择或输入检验员"
                class="inspector-select"
              >
                <el-option
                  v-for="item in inspectorOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </el-select>
            </div>
            <div class="report-cell span-3">
              <el-input-number v-model="entryForm.totalQty" :min="0" :controls="false" class="report-number" @change="handleQtyChange" />
            </div>
            <div class="report-cell span-3">
              <el-input-number v-model="entryForm.qualifiedQty" :min="0" :max="entryForm.totalQty" :controls="false" class="report-number" @change="handleQtyChange" />
            </div>
            <div class="report-cell span-3">
              <span class="pass-rate" :class="passRateStatus">{{ passRateDisplay }}</span>
            </div>
          </div>
          <div class="report-row remark-row defect-row">
            <div class="report-cell label span-2">不良项目</div>
            <div class="report-cell value full-width remark-cell span-10">
              <div class="report-defect-layout">
                <el-checkbox-group v-model="entryForm.defects" class="report-defect-group">
                  <el-checkbox
                    v-for="reason in defectReasonOptions"
                    :key="reason"
                    :label="reason"
                    :value="reason"
                    border
                    class="report-defect-option"
                  >
                    {{ reason }}
                  </el-checkbox>
                </el-checkbox-group>
                <el-input
                  v-model.trim="entryForm.otherDefect"
                  placeholder="其他不良项目手动输入"
                  class="report-other-defect-input no-border-input"
                />
              </div>
            </div>
          </div>
        </div>

        <div class="report-actions">
          <el-button type="primary" size="large" @click="submitEntry" :loading="submitLoading">确认提交报工</el-button>
          <el-button size="large" @click="resetEntryOnly">重置</el-button>
        </div>
      </div>

      <div v-else-if="!currentDispatchNo" class="empty-guide">
        <el-empty description="请从右侧选择派工单号，或直接扫描派工单" />
      </div>

      <!-- 历史记录列表 -->
      <div class="history-section">
        <div class="section-title">
          <el-icon><Clock /></el-icon>
          <span>{{ isWipDefectiveSource ? '半成品不良对应检验报告' : '最近检验记录' }}</span>
        </div>
        <el-table 
          :data="historyList" 
          border 
          stripe 
          size="large" 
          class="history-table"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column label="派工时间" width="155">
            <template #default="scope">
              {{ scope.row.dispatch_time || scope.row.dispatch_date || '' }}
            </template>
          </el-table-column>
          <el-table-column prop="dispatch_no" label="派工单号" width="120" />
          <el-table-column label="加工厚度" width="105">
            <template #default="scope">
              {{ extractProcessingThickness(scope.row.process_params) }}
            </template>
          </el-table-column>
          <el-table-column label="加工公差" width="105">
            <template #default="scope">
              {{ extractProcessingTolerance(scope.row.process_params) }}
            </template>
          </el-table-column>
          <el-table-column prop="operator_name" label="检测员" width="87" />
          <el-table-column label="检验数量" width="110">
            <template #default="scope">
              {{ (scope.row.qualified_qty || 0) + (scope.row.unqualified_qty || 0) }}
            </template>
          </el-table-column>
          <el-table-column prop="qualified_qty" label="合格数" width="87" />
          <el-table-column label="合格率" width="87">
            <template #default="scope">
              <span :class="getRateClass(scope.row.qualified_qty, (scope.row.qualified_qty || 0) + (scope.row.unqualified_qty || 0))">
                {{ calculateRate(scope.row.qualified_qty, (scope.row.qualified_qty || 0) + (scope.row.unqualified_qty || 0)) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="不良率" width="90">
            <template #default="scope">
              <span class="text-danger">
                {{ calculateDefectRate(scope.row.qualified_qty, (scope.row.qualified_qty || 0) + (scope.row.unqualified_qty || 0)) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column label="不良项目" min-width="180">
            <template #default="scope">
              <div class="defect-tags">
                <el-tag
                  v-for="reason in splitDefectReasons(scope.row.defect_reasons)"
                  :key="reason"
                  type="danger"
                  effect="plain"
                  class="defect-tag"
                >
                  {{ reason }}
                </el-tag>
                <span v-if="!splitDefectReasons(scope.row.defect_reasons).length">-</span>
              </div>
            </template>
          </el-table-column>
          <el-table-column label="备注" min-width="180">
            <template #default="scope">
              {{ scope.row.remark || '-' }}
            </template>
          </el-table-column>
        </el-table>
      </div>
      </div>
    </div>
    <!-- 手动录入对话框 -->
    <el-dialog
      v-model="manualDialogVisible"
      title="手动录入检测记录"
      width="800px"
      destroy-on-close
    >
      <el-form :model="manualForm" label-width="120px" :rules="manualRules" ref="manualFormRef">
        <el-divider content-position="left">最近检验记录同款字段</el-divider>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="派工时间" prop="inspectionDate">
              <el-date-picker v-model="manualForm.inspectionDate" type="date" placeholder="选择日期" value-format="YYYY-MM-DD" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="派工单号" prop="dispatchNo">
              <el-input v-model="manualForm.dispatchNo" placeholder="请输入派工单号" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">检验结果</el-divider>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="检验员" prop="inspector">
              <el-select v-model="manualForm.inspector" filterable allow-create default-first-option placeholder="请选择或输入检验员" style="width: 100%">
                <el-option
                  v-for="item in inspectorOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="检验数量" prop="totalQty">
              <el-input-number v-model="manualForm.totalQty" :min="0" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="合格数量" prop="qualifiedQty">
              <el-input-number v-model="manualForm.qualifiedQty" :min="0" :max="manualForm.totalQty" style="width: 100%" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="不合格数">
              <span class="text-danger" style="font-weight: bold; font-size: 18px">{{ manualUnqualifiedQty }}</span>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="合格率">
              <span :class="manualPassRateStatus" style="font-weight: bold; font-size: 18px">{{ manualPassRateDisplay }}</span>
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="不良率">
              <span class="text-danger" style="font-weight: bold; font-size: 18px">{{ manualDefectRateDisplay }}</span>
            </el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="不良项目">
          <el-checkbox-group v-model="manualForm.defectReasons" class="defect-reason-group">
            <el-checkbox
              v-for="reason in defectReasonOptions"
              :key="reason"
              :label="reason"
              border
              class="defect-reason-option"
            >
              {{ reason }}
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="其他不良项目">
          <el-input v-model.trim="manualForm.otherDefect" placeholder="请输入自定义不良项目" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model.trim="manualForm.remark" type="textarea" placeholder="请输入自定义备注" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="manualDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitManualEntry" :loading="submitLoading">提交记录</el-button>
      </template>
    </el-dialog>

    <!-- 右侧侧边栏：派工单号列表 -->
    <div class="sidebar">
      <div class="sidebar-header">
        <div class="search-title">派工单号检索</div>
        <el-input
          v-model="orderSearch"
          placeholder="请输入派工单号查询..."
          prefix-icon="Search"
          clearable
          class="sidebar-search-input"
        />
      </div>
      <div class="order-list" v-loading="orderLoading">
        <div
          v-for="dispatch in orderList"
          :key="dispatch.dispatch_no"
          class="order-item"
          :class="{ active: currentDispatchNo === dispatch.dispatch_no }"
          @click="selectDispatch(dispatch)"
        >
          <div class="order-no">{{ dispatch.dispatch_no }}</div>
          <div class="order-info">
            <span class="product-name">{{ dispatch.order_no }} {{ dispatch.step_name }}</span>
            <span class="qty-tag">数量: {{ dispatch.dispatch_quantity }}</span>
          </div>
        </div>
        <el-empty v-if="!orderLoading && orderList.length === 0" description="暂无匹配派工单" :image-size="80" />
      </div>
      <div v-if="orderTotal > 0" class="sidebar-pagination">
        <div class="sidebar-pagination-summary">
          <el-input
            v-model="orderJumpPageInput"
            size="small"
            class="sidebar-page-input"
            placeholder="页码"
            @keyup.enter="jumpToOrderPage"
            @blur="syncOrderJumpPageInput"
          />
          <span>/{{ orderPageCount }} 页</span>
          <el-button size="small" type="primary" plain @click="jumpToOrderPage">跳转</el-button>
        </div>
        <div v-if="orderPageCount > 1" class="sidebar-pagination-actions">
          <el-button size="small" text :disabled="orderPage <= 1" @click="orderPage -= 1">上一页</el-button>
          <el-button size="small" text :disabled="orderPage >= orderPageCount" @click="orderPage += 1">下一页</el-button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Clock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { inspectionDispatch, inspectionCreate, inspectionList, inspectionDispatchList, getDefectReasons } from '@/api/inspection'
import { getUserList } from '@/api/user'
import { getEmployeeList } from '@/api/employee'
import { ROLE_QUALITY, normalizeRoleName } from '@/constants/roles'
import { normalizeAssignedEmployees } from '@/utils/employee'
import dayjs from 'dayjs'

const route = useRoute()
const loading = ref(false)
const orderLoading = ref(false)
const submitLoading = ref(false)
const scanDispatchNo = ref('')
const isInfoLoaded = ref(false)

const orderSearch = ref('')
const orderList = ref<any[]>([])
const orderPage = ref(1)
const orderPageSize = 30
const orderTotal = ref(0)
const currentOrderNo = ref('')
const currentDispatchNo = ref('')
const isWipDefectiveSource = computed(() => route.query.source === 'wip_defective')
const orderPageCount = computed(() => Math.max(1, Math.ceil(orderTotal.value / orderPageSize)))
const orderJumpPageInput = ref('1')
const inspectorOptions = ref<Array<{ label: string; value: string }>>([])
const displayOperatorName = computed(() => {
  return dispatchInfo.operatorName || '-'
})

// 手动录入相关
const manualDialogVisible = ref(false)
const manualFormRef = ref()
const defectReasonOptions = ref<string[]>([])
const manualForm = reactive({
  orderNo: '',
  dispatchNo: '',
  inspectionDate: '',
  inspector: '',
  totalQty: 0,
  qualifiedQty: 0,
  defectReasons: [] as string[],
  otherDefect: '',
  remark: ''
})

const validateTotalQty = (_rule: any, value: number, callback: (error?: Error) => void) => {
  if (value > 0) {
    callback()
    return
  }
  callback(new Error('检验数量必须大于0'))
}

const validateQualifiedQty = (_rule: any, value: number, callback: (error?: Error) => void) => {
  if (value < 0) {
    callback(new Error('合格数量不能小于0'))
    return
  }
  if (value > manualForm.totalQty) {
    callback(new Error('合格数量不能大于检验数量'))
    return
  }
  callback()
}

const manualRules = {
  dispatchNo: [{ required: true, message: '请输入派工单号', trigger: 'blur' }],
  inspectionDate: [{ required: true, message: '请选择派工时间', trigger: 'change' }],
  inspector: [{ required: true, message: '请输入检验员', trigger: 'blur' }],
  totalQty: [{ validator: validateTotalQty, trigger: 'change' }],
  qualifiedQty: [{ validator: validateQualifiedQty, trigger: 'change' }]
}

const manualPassRateDisplay = computed(() => {
  if (manualForm.totalQty === 0) return '0%'
  const rate = (manualForm.qualifiedQty / manualForm.totalQty) * 100
  return rate.toFixed(2) + '%'
})

const manualPassRateStatus = computed(() => {
  if (manualForm.totalQty === 0) return ''
  const rate = (manualForm.qualifiedQty / manualForm.totalQty) * 100
  return rate >= 98 ? 'text-success' : 'text-danger'
})

const manualUnqualifiedQty = computed(() => {
  const diff = manualForm.totalQty - manualForm.qualifiedQty
  return diff > 0 ? diff : 0
})

const manualDefectRateDisplay = computed(() => {
  if (manualForm.totalQty === 0) return '0%'
  return ((manualUnqualifiedQty.value / manualForm.totalQty) * 100).toFixed(2) + '%'
})

const showManualEntry = () => {
  Object.assign(manualForm, {
    orderNo: currentOrderNo.value || '',
    dispatchNo: '',
    inspectionDate: dayjs().format('YYYY-MM-DD'),
    inspector: '',
    totalQty: 0,
    qualifiedQty: 0,
    defectReasons: [],
    otherDefect: '',
    remark: ''
  })
  manualDialogVisible.value = true
}

const submitManualEntry = async () => {
  if (!manualFormRef.value) return
  await manualFormRef.value.validate(async (valid: boolean) => {
    if (valid) {
      submitLoading.value = true
      try {
        if (!manualForm.orderNo && currentOrderNo.value) {
          manualForm.orderNo = currentOrderNo.value
        }
        if (!manualForm.orderNo) {
          try {
            const dispatchRes = await inspectionDispatch(manualForm.dispatchNo)
            if (dispatchRes.code === 200 && dispatchRes.data?.order_no) {
              manualForm.orderNo = dispatchRes.data.order_no
            }
          } catch (e) {}
        }
        if (!manualForm.orderNo) {
          ElMessage.warning('请先在右侧选择当前订单，或输入有效派工单号')
          return
        }

        const dispatchRes = await inspectionDispatch(manualForm.dispatchNo)
        const processParams = dispatchRes.code === 200 ? dispatchRes.data?.process_params || '' : ''
        const normalizedTotalQty = Math.max(manualForm.totalQty, manualForm.qualifiedQty)
        const payload = {
          dispatchNo: manualForm.dispatchNo,
          orderNo: manualForm.orderNo,
          productName: '',
          specification: '',
          dispatchQuantity: normalizedTotalQty,
          teamName: '',
          operatorName: manualForm.inspector,
          result: parseFloat(manualPassRateDisplay.value) >= 98 ? '合格' : '不合格',
          qualifiedQty: manualForm.qualifiedQty,
          unqualifiedQty: normalizedTotalQty - manualForm.qualifiedQty,
          processParams,
          defectReasons: mergeDefectReasons(manualForm.defectReasons),
          remark: buildInspectionRemark(manualForm.remark, manualForm.otherDefect),
          inspectionDate: manualForm.inspectionDate
        }

        const res = await inspectionCreate(payload)
        if (res.code === 200) {
          ElMessage.success('手动录入提交成功')
          manualDialogVisible.value = false
          fetchHistory(manualForm.orderNo || currentOrderNo.value)
        } else {
          ElMessage.error(res.message || '提交失败')
        }
      } catch (error: any) {
        const backendMsg = error?.response?.data?.message
        ElMessage.error(backendMsg || ('提交报错: ' + error.message))
      } finally {
        submitLoading.value = false
      }
    }
  })
}

// 派工信息展示
const dispatchInfo = reactive({
  dispatchNo: '',
  orderNo: '',
  processName: '',
  operatorName: '',
  dispatchDate: '',
  productName: '',
  specification: '',
  dispatchQuantity: 0,
  thickness: '',
  tolerance: ''
})

// 录入表单
const entryForm = reactive({
  inspector: '',
  totalQty: 0,
  qualifiedQty: 0,
  defects: [] as string[],
  otherDefect: '',
  remark: '',
  inspectionDate: dayjs().format('YYYY-MM-DD HH:mm:ss')
})

const historyList = ref([])

const passRateDisplay = computed(() => {
  if (entryForm.totalQty === 0) return '0%'
  const rate = (entryForm.qualifiedQty / entryForm.totalQty) * 100
  return rate.toFixed(2) + '%'
})

const passRateStatus = computed(() => {
  if (entryForm.totalQty === 0) return ''
  const rate = (entryForm.qualifiedQty / entryForm.totalQty) * 100
  return rate >= 98 ? 'text-success' : 'text-danger'
})

const fetchOrders = async () => {
  orderLoading.value = true
  try {
    const res = await inspectionDispatchList({
      page: orderPage.value,
      page_size: orderPageSize,
      keyword: orderSearch.value.trim() || undefined
    })
    if (res.code === 200) {
      orderList.value = res.data || []
      orderTotal.value = Number(res.total ?? orderList.value.length)
      if (orderPage.value > 1 && orderList.value.length === 0 && orderTotal.value > 0) {
        orderPage.value = Math.max(1, Math.ceil(orderTotal.value / orderPageSize))
      }
    }
  } finally {
    orderLoading.value = false
  }
}

const parseOrderJumpPageInput = () => {
  const parsed = Number(orderJumpPageInput.value)
  if (!Number.isFinite(parsed)) {
    return null
  }
  return Math.min(orderPageCount.value, Math.max(1, Math.trunc(parsed)))
}

const syncOrderJumpPageInput = () => {
  const targetPage = parseOrderJumpPageInput()
  orderJumpPageInput.value = String(targetPage ?? orderPage.value)
}

const jumpToOrderPage = () => {
  const targetPage = parseOrderJumpPageInput()
  if (targetPage == null) {
    syncOrderJumpPageInput()
    ElMessage.warning('请输入有效页码')
    return
  }

  orderJumpPageInput.value = String(targetPage)
  if (targetPage !== orderPage.value) {
    orderPage.value = targetPage
  }
}

const selectDispatch = (dispatch: any) => {
  currentDispatchNo.value = dispatch.dispatch_no
  scanDispatchNo.value = dispatch.dispatch_no
  handleScan()
}

const handleQtyChange = () => {
  // 逻辑在 computed 中处理
}

const handleScan = async () => {
  if (!scanDispatchNo.value) {
    ElMessage.warning('请输入或扫描派工单号')
    return
  }

  loading.value = true
  try {
    const res = await inspectionDispatch(scanDispatchNo.value)
    if (res.code === 200 && res.data) {
      const data = res.data
      Object.assign(dispatchInfo, {
        dispatchNo: data.dispatch_no,
        orderNo: data.order_no,
        processName: data.process_name || data.step_name,
        operatorName: data.operator_name || data.operator,
        dispatchDate: data.dispatch_time || data.dispatch_date || '',
        productName: data.product_name,
        specification: data.specification,
        dispatchQuantity: data.dispatch_quantity || 0,
        thickness: extractProcessingThickness(data.process_params, data.process_name),
        tolerance: extractProcessingTolerance(data.process_params, data.process_name)
      })
      
      entryForm.totalQty = dispatchInfo.dispatchQuantity
      entryForm.qualifiedQty = dispatchInfo.dispatchQuantity
      isInfoLoaded.value = true
      
      // 如果扫描的单号不在当前列表，尝试定位订单
      if (dispatchInfo.orderNo && currentOrderNo.value !== dispatchInfo.orderNo) {
        currentOrderNo.value = dispatchInfo.orderNo
      }
      currentDispatchNo.value = data.dispatch_no
      fetchHistory(dispatchInfo.orderNo, data.dispatch_no)
      
      ElMessage.success('数据加载成功')
    } else {
      ElMessage.error(res.message || '未找到派工信息')
      isInfoLoaded.value = false
    }
  } catch (error: any) {
    ElMessage.error('查询失败: ' + error.message)
    isInfoLoaded.value = false
  } finally {
    loading.value = false
  }
}

// 按工序名构建前缀搜索key，确保匹配当前工序的参数
const buildStepKeys = (processName: string | undefined, baseKeys: string[]) => {
  const step = (processName || '').trim()
  if (!step) return baseKeys
  // 先搜带工序前缀的key（如 "研磨_center_thickness"），再搜原始key
  return [...baseKeys.map(k => `${step}_${k}`), ...baseKeys]
}

const extractParam = (paramsJson: any, keys: string | string[], processName?: string) => {
  if (!paramsJson) return ''
  const baseKeys = Array.isArray(keys) ? keys : [keys]
  const targetKeys = processName ? buildStepKeys(processName, baseKeys) : baseKeys
  try {
    const params = typeof paramsJson === 'string' ? JSON.parse(paramsJson) : paramsJson
    for (const targetKey of targetKeys) {
      for (const k in params) {
        const value = params[k]
        if (String(value ?? '').trim() && k.toLowerCase().includes(targetKey.toLowerCase())) return value
      }
    }
  } catch (e) {}
  return ''
}

const extractProcessingThickness = (paramsJson: any, processName?: string) => extractParam(paramsJson, ['厚度', 'center_thickness', 'thickness'], processName)
const extractProcessingTolerance = (paramsJson: any, processName?: string) => extractParam(paramsJson, ['公差', 'tolerance'], processName)

const splitDefectReasons = (remark: string) => {
  return String(remark || '')
    .split(/[、,，;；\s]+/)
    .map(item => item.trim())
    .filter(Boolean)
}

const mergeDefectReasons = (selectedReasons: string[]) => {
  return Array.from(
    new Set(
      (selectedReasons || [])
        .map(item => String(item || '').trim())
        .filter(Boolean)
    )
  ).join('、')
}

const buildInspectionRemark = (remark: string, otherDefect: string) => {
  const parts = [
    String(remark || '').trim(),
    String(otherDefect || '').trim() ? `其他不良项目: ${String(otherDefect || '').trim()}` : ''
  ].filter(Boolean)
  return parts.join('；')
}

const submitEntry = async () => {
  if (!dispatchInfo.dispatchNo) {
    ElMessage.warning('请先扫描或选择派工单号')
    return
  }
  if (!entryForm.inspector.trim()) {
    ElMessage.warning('请输入检验员姓名')
    return
  }
  if (entryForm.totalQty <= 0) {
    ElMessage.warning('检验数量必须大于0')
    return
  }

  submitLoading.value = true
  try {
    const unqualifiedQty = Math.max(entryForm.totalQty - entryForm.qualifiedQty, 0)
    const payload = {
      dispatchNo: dispatchInfo.dispatchNo,
      orderNo: dispatchInfo.orderNo,
      productName: dispatchInfo.productName,
      specification: dispatchInfo.specification,
      dispatchQuantity: entryForm.totalQty,
      teamName: dispatchInfo.processName,
      operatorName: entryForm.inspector.trim(),
      processParams: '',
      result: parseFloat(passRateDisplay.value) >= 98 ? '合格' : '不合格',
      qualifiedQty: entryForm.qualifiedQty,
      unqualifiedQty: unqualifiedQty,
      defectReasons: mergeDefectReasons(entryForm.defects),
      remark: buildInspectionRemark(entryForm.remark, entryForm.otherDefect),
      inspectionDate: dayjs().format('YYYY-MM-DD HH:mm:ss')
    }

    const res = await inspectionCreate(payload)
    if (res.code === 200) {
      ElMessage.success('提交成功')
      const submittedOrderNo = dispatchInfo.orderNo || currentOrderNo.value
      const submittedDispatchNo = dispatchInfo.dispatchNo || currentDispatchNo.value
      await fetchHistory(submittedOrderNo, submittedDispatchNo)
      await fetchOrders()
      resetEntryOnly()
    } else {
      ElMessage.error(res.message || '提交失败')
    }
  } catch (error: any) {
    const backendMsg = error?.response?.data?.message
    ElMessage.error(backendMsg || ('系统错误: ' + error.message))
  } finally {
    submitLoading.value = false
  }
}

const resetEntryOnly = () => {
  Object.assign(entryForm, {
    inspector: '',
    totalQty: 0,
    qualifiedQty: 0,
    defects: [],
    otherDefect: '',
    remark: ''
  })
}

const fetchHistory = async (orderNo?: string, dispatchNo?: string) => {
  try {
    const targetOrderNo = orderNo || currentOrderNo.value
    const targetDispatchNo = dispatchNo || currentDispatchNo.value
    const params = targetDispatchNo ? { dispatchNo: targetDispatchNo } : (targetOrderNo ? { orderNo: targetOrderNo } : undefined)
    const res = await inspectionList(params)
    if (res.code === 200) {
      historyList.value = res.data || []
    }
  } catch (e) {}
}

const calculateRate = (q: number, t: number) => {
  if (!t) return '0%'
  return ((q / t) * 100).toFixed(1) + '%'
}

const calculateDefectRate = (q: number, t: number) => {
  if (!t) return '0%'
  const defectQty = t - q
  return ((defectQty / t) * 100).toFixed(1) + '%'
}

const getRateClass = (q: number, t: number) => {
  if (!t) return ''
  return (q / t) * 100 >= 98 ? 'text-success' : 'text-danger'
}

const fetchDefectReasons = async () => {
  try {
    const res = await getDefectReasons()
    if (res.code === 200) {
      const defaults = ['裂纹', '缺角', '划伤', '脏污', '其它']
      defectReasonOptions.value = Array.from(new Set([...(res.data || []), ...defaults]))
        .filter(item => !['其他', '其它'].includes(String(item || '').trim()))
    }
  } catch (e) {}
}

const applyInspectorOptions = (values: string[]) => {
  const seen = new Set<string>()
  inspectorOptions.value = values
    .map(item => String(item || '').trim())
    .filter(Boolean)
    .filter(item => {
      if (seen.has(item)) return false
      seen.add(item)
      return true
    })
    .map(item => ({ label: item, value: item }))
}

const fetchInspectorOptions = async () => {
  try {
    const res = await getUserList()
    if (res.code === 200) {
      const qualityUsers = (res.data || [])
        .filter((item: any) => normalizeRoleName(item?.role?.role_name || item?.role_name) === ROLE_QUALITY)
        .map((item: any) => String(item?.username || '').trim())
        .filter(Boolean)
      if (qualityUsers.length) {
        applyInspectorOptions(qualityUsers)
        return
      }
    }
  } catch (e) {}

  try {
    const res = await getEmployeeList()
    if (res.code === 200) {
      const employees = normalizeAssignedEmployees(res.data || []).map(item => item.name)
      applyInspectorOptions(employees)
    }
  } catch (e) {}
}

onMounted(() => {
  fetchOrders()
  fetchDefectReasons()
  fetchInspectorOptions()
  
  if (route.query.dispatch_no) {
    scanDispatchNo.value = route.query.dispatch_no as string
    handleScan()
  }
})

watch(() => route.query.dispatch_no, (newVal) => {
  if (newVal) {
    scanDispatchNo.value = newVal as string
    handleScan()
  }
})

watch(orderSearch, () => {
  if (orderPage.value !== 1) {
    orderPage.value = 1
    return
  }
  fetchOrders()
})

watch(orderPage, () => {
  orderJumpPageInput.value = String(orderPage.value)
  fetchOrders()
})
</script>

<style scoped>
.inspection-page {
  display: flex;
  height: calc(100vh - 40px);
  background-color: var(--page-bg);
  overflow: hidden;
}

/* 侧边栏样式 - 移至右侧并放大 */
.sidebar {
  width: 400px;
  background-color: var(--card-bg);
  border-left: 1px solid var(--border-light);
  display: flex;
  flex-direction: column;
}

.sidebar-header {
  padding: 25px;
  border-bottom: 1px solid var(--border-light);
}

.search-title {
  font-size: 18px;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 15px;
}

.sidebar-search-input :deep(.el-input__wrapper) {
  height: 50px;
  font-size: 16px;
}

.order-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px 0;
  background-color: var(--card-bg);
}

.sidebar-pagination {
  padding: 14px 18px 18px;
  border-top: 1px solid var(--border-light);
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  background: var(--card-bg);
}

.sidebar-pagination-summary {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: #606266;
  font-weight: 600;
}

.sidebar-pagination-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.sidebar-page-input {
  width: 92px;
}

.sidebar-page-input :deep(.el-input__wrapper) {
  min-height: 30px;
}

.order-item {
  padding: 18px 25px; /* 增加点击区域 */
  cursor: pointer;
  transition: all 0.3s;
  border-right: 5px solid transparent;
}

.order-item:hover {
  background-color: #f9f9f9;
}

.order-item.active {
  background-color: var(--el-color-primary-light-9);
  border-right-color: var(--el-color-primary);
}

.order-no {
  font-weight: 700;
  font-size: 16px;
  color: var(--text-primary);
  margin-bottom: 8px;
}

.order-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  color: var(--text-muted);
}

.product-name {
  max-width: 220px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.qty-tag {
  background: #f4f4f5;
  padding: 3px 10px;
  border-radius: 6px;
}

/* 主内容区样式 */
.main-content {
  flex: 1;
  padding: 30px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 25px;
  background-color: transparent;
}

.content-card {
  background: var(--card-bg);
  border: 1px solid rgba(80, 121, 158, 0.08);
  border-radius: var(--card-radius);
  box-shadow: var(--card-shadow);
  padding: 28px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 20px;
  border-bottom: 1px solid var(--border-light);
}

.header-right {
  display: flex;
  gap: 10px;
}

.manual-entry-btn {
  background-color: var(--el-color-primary) !important;
  border-color: var(--el-color-primary) !important;
  color: #fff !important;
}

.manual-entry-btn:hover {
  background-color: var(--el-color-primary-dark-2) !important;
  border-color: var(--el-color-primary-dark-2) !important;
  color: #fff !important;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 25px;
}

.page-title {
  font-size: 20px;
  font-weight: 700;
  color: var(--text-primary);
  padding-left: 14px;
  border-left: 4px solid var(--el-color-primary);
  line-height: 1.3;
}

.current-order {
  display: flex;
  align-items: center;
  gap: 8px;
}

.source-tag {
  margin-left: 4px;
}

/* 工序选择器 */
.task-selector {
  background: var(--card-bg);
  padding: 20px;
  border: 1px solid var(--border-light);
  border-radius: var(--card-radius);
  display: flex;
  align-items: center;
  gap: 20px;
}

.section-label {
  font-size: 16px;
  font-weight: bold;
  color: var(--text-secondary);
  white-space: nowrap;
}

.task-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.task-tag {
  cursor: pointer;
  font-size: 14px;
  padding: 8px 15px;
}

/* 报表 UI */
.report-container {
  background: var(--card-bg);
  padding: 28px 24px;
  border-radius: var(--card-radius);
}

.report-table {
  width: 100%;
  border: 1px solid #000;
  max-width: none;
  margin: 0 auto;
}

.report-row {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  border-bottom: 1px solid #000;
}

.report-row:last-child {
  border-bottom: none;
}

.report-cell {
  padding: 16px 20px;
  display: flex;
  align-items: center;
  font-size: 20px;
  color: var(--text-primary);
  min-height: 78px;
  min-width: 0;
  box-sizing: border-box;
}

.report-cell.label {
  font-weight: bold;
  border-right: 1px solid #000;
  background-color: #f8fafc;
  color: var(--text-secondary);
}

.report-cell.value {
  border-right: 1px solid #000;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.report-cell.value:last-child {
  border-right: none;
}

.report-cell.full-width {
  border-right: none;
}

.span-1 { grid-column: span 1; }
.span-2 { grid-column: span 2; }
.span-3 { grid-column: span 3; }
.span-4 { grid-column: span 4; }
.span-10 { grid-column: span 10; }
.span-12 { grid-column: span 12; }

.nowrap-cell {
  white-space: nowrap;
}

.report-cell.center {
  justify-content: center;
}

.report-cell.unit {
  justify-content: center;
  border-right: 1px solid #000;
}

.report-cell.unit:last-child {
  border-right: none;
}

.title-row .report-cell {
  font-size: 34px;
  font-weight: bold;
  min-height: 100px;
}

.title-row .full-width {
  grid-column: 1 / -1;
}

.scan-cell {
  padding: 8px 20px;
}

.report-scan-input :deep(.el-input__wrapper) {
  box-shadow: none !important;
  font-size: 20px;
  height: 50px;
}

.header-row {
  background-color: #f8fafc;
  color: var(--text-secondary);
  font-weight: bold;
}

.header-row .report-cell {
  justify-content: center;
  border-right: 1px solid #000;
  font-size: 22px;
  min-height: 68px;
}

.header-row .report-cell:last-child {
  border-right: none;
}

.input-row .report-cell {
  padding: 0;
  border-right: 1px solid #000;
  min-height: 92px;
  justify-content: center;
  overflow: hidden;
}

.input-row .report-cell:last-child {
  border-right: none;
}

.remark-row .report-cell {
  min-height: 86px;
}

.remark-cell {
  padding: 10px 16px;
  align-items: stretch;
}

.remark-input {
  width: 100%;
}

.no-border-input :deep(.el-input__wrapper) {
  box-shadow: none !important;
  min-height: 100%;
  background: transparent !important;
  border-radius: 0;
  padding: 0 18px;
}

.no-border-input :deep(.el-input__inner) {
  font-size: 18px;
}

.inspector-cell {
  align-items: stretch;
}

.inspector-input {
  width: 100%;
}

.inspector-select {
  width: 100%;
  height: 100%;
}

.inspector-select :deep(.el-select__wrapper) {
  min-height: 100%;
  box-shadow: none !important;
  border-radius: 0;
  background: transparent !important;
  padding: 0 18px;
}

.inspector-select :deep(.el-select__selected-item),
.inspector-select :deep(.el-select__placeholder) {
  font-size: 18px;
}

.readonly-param-cell {
  justify-content: center;
  font-size: 20px;
  color: var(--text-primary);
}

.report-number {
  width: 100%;
  height: 100%;
}

.report-number :deep(.el-input-number) {
  width: 100%;
  height: 100%;
}

.report-number :deep(.el-input__wrapper) {
  box-shadow: none !important;
  height: 100%;
  min-height: 100%;
  background: transparent !important;
  border-radius: 0;
  padding: 0 18px;
}

.report-number :deep(.el-input) {
  height: 100%;
}

.report-number :deep(.el-input__inner) {
  font-size: 20px;
  font-weight: bold;
  text-align: center;
  color: var(--text-primary);
  background: transparent !important;
}

.report-number :deep(.el-input-number__decrease),
.report-number :deep(.el-input-number__increase) {
  display: none !important;
}

.report-defect-group {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  width: 100%;
  align-items: center;
}

.report-defect-layout {
  display: flex;
  flex-direction: column;
  gap: 12px;
  width: 100%;
  justify-content: center;
}

.report-defect-option {
  margin-right: 0;
  min-width: 108px;
  height: 40px;
  border-radius: 999px;
  border-color: #d7dbe3;
  background: #fff;
}

.report-defect-option.is-checked {
  border-color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}

.report-defect-option :deep(.el-checkbox__label) {
  padding-left: 8px;
  font-size: 15px;
  color: #4a5568;
}

.report-defect-option.is-checked :deep(.el-checkbox__label) {
  color: var(--el-color-primary);
  font-weight: 600;
}

.report-other-defect-input {
  width: 100%;
}

.report-other-defect-input :deep(.el-input__wrapper) {
  min-height: 44px;
  border: 1px solid #d7dbe3;
  border-radius: 10px;
  box-shadow: none !important;
  background: #fff !important;
  padding: 0 14px;
}

.report-other-defect-input :deep(.el-input__inner) {
  font-size: 15px;
}

.pass-rate {
  width: 100%;
  text-align: center;
  font-weight: bold;
  font-size: 24px;
}

.defect-reason-group {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  width: 100%;
}

.defect-reason-option {
  margin-right: 0;
  width: 100%;
}

.defect-reason-option :deep(.el-checkbox__label) {
  width: 100%;
  text-align: center;
}

.text-success { color: #67c23a; }
.text-danger { color: #f56c6c; }

.report-actions {
  margin-top: 30px;
  display: flex;
  justify-content: center;
  gap: 20px;
}

/* 历史记录 */
.history-section {
  background: transparent;
  padding: 0;
}

:deep(.history-table .el-table__cell) {
  font-size: 18px;
  padding: 15px 0;
  vertical-align: top;
}

.defect-tags {
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 6px;
  line-height: 1.4;
  white-space: normal;
}

.defect-tag {
  margin: 0;
}

:deep(.history-table .el-table__header .cell) {
  font-size: 18px;
  font-weight: bold;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  margin-bottom: 15px;
  color: var(--el-color-primary);
}

.empty-guide {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border-radius: var(--card-radius);
}

@media (max-width: 900px) {
  .defect-reason-group {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>




