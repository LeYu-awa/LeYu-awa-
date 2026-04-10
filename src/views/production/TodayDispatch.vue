<template>
  <div class="today-dispatch-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">
            濞寸姴锕ュΛ鈺侇嚗閸涱喗鐑︾€?
            <el-tag type="success" effect="plain" class="page-title-tag">
              {{ selectedDateDisplay }}
            </el-tag>
          </div>
        </div>
        <div class="header-right">
          <el-date-picker
            v-model="selectedDate"
            type="date"
            placeholder="闂侇偄顦扮€氥劑寮妷锔藉焸"
            value-format="YYYY-MM-DD"
            style="width: 160px"
            @change="handleDateChange"
          />
          <el-button link type="primary" @click="refresh" class="refresh-btn">
            [闁告帡鏀遍弻濂?
          </el-button>
        </div>
      </div>

      <el-alert
        v-if="totalTasks === 0"
        type="info"
        show-icon
        :closable="false"
        title="\u4eca\u65e5\u6682\u65e0\u5f85\u6d3e\u5de5\u4efb\u52a1\uff0c\u8bf7\u5148\u5728\u6392\u73ed\u8ba1\u5212\u4e2d\u4fdd\u5b58\u4eca\u65e5\u6392\u73ed\u3002"
        style="margin-bottom: 16px"
      />

      <div v-for="group in processGroups" :key="group" class="group-section">
        <div class="group-header" @click="toggleGroup(group)">
          <el-icon class="toggle-icon" :class="{ 'is-collapsed': collapsedGroups.includes(group) }">
            <CaretBottom />
          </el-icon>
          <span class="group-name">{{ group }}</span>
          <el-tag v-if="(groupedData[group] || []).length > 0" size="small" type="success" style="margin-left: 10px">
            {{ (groupedData[group] || []).length }} 濞戞搩浜欓幑銏ゅ礉?
          </el-tag>
        </div>

        <el-collapse-transition>
          <div v-show="!collapsedGroups.includes(group)">
            <el-table
              :data="groupedData[group] || []"
              border
              stripe
              style="width: 100%"
              class="dispatch-table"
              :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
              :cell-style="{ textAlign: 'center' }"
            >
              <template #empty>
                <div class="empty-text">閻犲洢鍎辨导鎰償韫囨洜鐭嬮柡鍡楀€瑰Λ銈吤洪幆褌绱ｅù鐘侯嚙婵?/div>
              </template>

              <el-table-column prop="productionOrderNo" label="闁汇垻鍠嶆鍥础閺囩偛濞? min-width="150" />
              <el-table-column prop="processName" label="鐎规悶鍎辩花? min-width="130" />
              <el-table-column prop="productName" label="濞存籂鍐╂儌闁告艾绉惰ⅷ" min-width="150" show-overflow-tooltip />
              <el-table-column prop="productSpec" label="濞存籂鍐╂儌閻熸瑥瀚悧? min-width="160" show-overflow-tooltip />
              <el-table-column prop="plannedShift" label="閻犱讲鈧啿鐏婇柣婵愬幗椤? width="110">
                <template #default="scope">
                  <span>{{ scope.row.plannedShift || '闁哄牜浜濈€垫氨鈧? }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="machineName" label="閻犱讲鈧啿鐏婇柡鍫濇惈瑜? width="130">
                <template #default="scope">
                  <span>{{ scope.row.machineName || '闁哄牜浜濈€垫氨鈧? }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="planQuantity" label="閻犱讲鈧啿鐏婇柡浣峰嵆閸? width="100" />
              <el-table-column prop="paramSummary" label="鐎规悶鍎存竟鎾诲矗閸屾稒娈? min-width="220" show-overflow-tooltip />
              <el-table-column label="闁瑰灝绉崇紞? width="120" fixed="right">
                <template #default="scope">
                  <el-button
                    v-if="scope.row.dispatchStatus !== 'done'"
                    type="primary"
                    link
                    @click="openConfirm(scope.row)"
                  >
                    婵炲弶鍎虫导?
                  </el-button>
                  <el-tag v-else type="success" size="small">鐎圭寮跺ǎ鍐差啅?/el-tag>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-collapse-transition>
      </div>

      <div v-if="processGroups.length === 0" class="empty-state">
        <el-empty description="缂侇垵宕电划娲汲閸屾稒锟ョ€瑰憡鐓￠崢銈囩磾椤旂偓鐣辩€规悶鍎辩花顓犵磼閸曞墎绀夐悹鍥у槻閸樻盯宕滃鍛獢鐎规悶鍎存竟鎾舵崉椤栨粌娈犻梺鏉跨Ф閻ゅ棙銇勯悽鍛婃〃婵烇綀顕ф慨? />
      </div>
    </el-card>

    <el-dialog v-model="confirmVisible" title="婵炲弶鍎虫导鎰兜椤旀鍚? width="600px" destroy-on-close>
      <el-form :model="confirmForm" label-width="120px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="婵炲弶鍎虫导鎰板础閺囩偛濞?>
              <el-input v-model="confirmForm.dispatchNo" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="闁汇垻鍠嶆鍥础閺囩偛濞?>
              <el-input v-model="confirmForm.productionOrderNo" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="鐎规悶鍎辩花?>
              <el-input v-model="confirmForm.processName" readonly />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="闁圭鍋撻悘鐐靛仧缁?>
              <el-input v-model="confirmForm.processGroup" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="闁绘繍鍘介?>
              <el-select v-model="confirmForm.shift" style="width: 100%" :disabled="confirmForm.shiftLocked">
                <el-option v-for="shift in shiftOptions" :key="shift" :label="shift" :value="shift" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="閻犱讲鈧啿鐏婇柡浣峰嵆閸?>
              <el-input v-model="confirmForm.planQuantity" readonly />
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="闁哄牆鎼ぐ?閻犱焦鍎抽ˇ?>
              <el-select
                v-model="confirmForm.machine"
                placeholder="閺夊牊鎸搁崣鍡涘箣閺嶎厸鍋撴径瀣仴闁哄牆鎼ぐ?
                style="width: 100%"
                filterable
                allow-create
                default-first-option
              >
                <el-option v-for="machine in machineOptions" :key="machine" :label="machine" :value="machine" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="闁瑰灝绉崇紞鏂款啅?>
              <el-select v-model="confirmForm.operator" placeholder="闂侇偄顦扮€氥劑骞欏鍕▕鐎? style="width: 100%" filterable>
                <el-option v-for="operator in operatorOptions" :key="operator" :label="operator" :value="operator" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>

        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="婵炲弶鍎虫导鎰板极娴兼潙娅?>
              <el-input-number v-model="confirmForm.dispatchQuantity" :min="1" style="width: 100%" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="闁规鍋嗛悥婊兠洪幆褌绱ｉ柛妤佹礀瑜?>
              <div class="scan-row">
                <el-input v-model="confirmForm.scanCode" placeholder="闁规鍋呭鍧楀箣閺嶃劌顤侀弶鍫熸尰濞ｅ啿顔忛妷銉ョ闁? />
                <el-button type="primary" plain @click="simulateScan">闁规鍋嗛悥?/el-button>
              </div>
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>

      <template #footer>
        <el-button @click="confirmVisible = false">闁告瑦鐗楃粔?/el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleConfirm">缁绢収鍠涢璇裁洪幆褌绱?/el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute } from 'vue-router'
import dayjs from 'dayjs'
import { CaretBottom } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { dispatchReference, productionOrderList } from '@/api/production'
import { processTaskDispatch, processTaskList, tasksAwaitingDispatch } from '@/api/processTask'
import { processCatalogList } from '@/api/processCatalog'
import { processRouteList } from '@/api/processRoute'

type TodayRow = {
  taskId: number
  productionOrderNo: string
  productName: string
  productSpec: string
  processName: string
  processGroup: string
  planQuantity: number
  paramSummary: string
  plannedShift: string
  machineName: string
  dispatchStatus: string
}

type ProductionOrderMeta = {
  productName: string
  productSpec: string
}

const route = useRoute()
const selectedDate = ref<string>(String(route.query.date || dayjs().format('YYYY-MM-DD')))
const selectedDateDisplay = computed(() => dayjs(selectedDate.value).format('YYYY/MM/DD'))
const totalTasks = computed(() => processGroups.value.reduce((sum, group) => sum + (groupedData[group]?.length || 0), 0))

const processGroups = ref<string[]>([])
const groupedData = reactive<Record<string, TodayRow[]>>({})
const collapsedGroups = ref<string[]>([])
const machineOptions = ref<string[]>([])
const operatorOptions = ref<string[]>(['鐎殿喚濮崇粭?, '闁哄楠稿ú?, '闁绘粌顑勭花?, '閻犙囨涧閸?, '闂佽棄褰夌粩?])
const shiftOptions = ['闁谎呮櫕瑜?, '濞戞搩鍘捐ぐ?, '濠㈣埖绮庤ぐ?]

const confirmVisible = ref(false)
const submitLoading = ref(false)
const confirmForm = reactive({
  taskId: 0,
  dispatchNo: '',
  productionOrderNo: '',
  processName: '',
  processGroup: '',
  shift: '',
  shiftLocked: false,
  machine: '',
  operator: '',
  planQuantity: 0,
  dispatchQuantity: 0,
  scanCode: ''
})

function uniqueStrings(values: string[]) {
  return Array.from(new Set(values.filter(Boolean)))
}

async function loadOrderMetaMap() {
  const orderMetaMap = new Map<string, ProductionOrderMeta>()
  try {
    const res = await productionOrderList()
    if (res.code === 200 && Array.isArray(res.data)) {
      res.data.forEach((item: any) => {
        const productionNo = item?.production_no
        if (!productionNo) {
          return
        }
        orderMetaMap.set(productionNo, {
          productName: item?.product_name || '',
          productSpec: item?.specification || ''
        })
      })
    }
  } catch (_) {}
  return orderMetaMap
}

async function loadKnownGroups() {
  const groupSet = new Set<string>()
  try {
    const catalogRes = await processCatalogList()
    if (catalogRes.code === 200 && Array.isArray(catalogRes.data)) {
      const routePromises = catalogRes.data.map((item: any) => processRouteList(item.process_code))
      const routeResults = await Promise.all(routePromises)
      routeResults.forEach((res: any) => {
        if (res.code === 200 && Array.isArray(res.data)) {
          res.data.forEach((route: any) => {
            if (route.step_group) {
              groupSet.add(route.step_group)
            } else if (route.step_name) {
              groupSet.add(route.step_name)
            }
          })
        }
      })
    }
  } catch (error) {
    console.error('闁兼儳鍢茶ぐ鍥ь啅閵夈儳纰嶇紓浣稿閵囨垹鎷?', error)
  }
  return Array.from(groupSet).sort()
}

async function genDispatchNo() {
  try {
    const res = await dispatchReference()
    if (res.code === 200 && res.data?.dispatch_no) {
      confirmForm.dispatchNo = res.data.dispatch_no
      return
    }
  } catch (_) {}
  confirmForm.dispatchNo = `DP-${dayjs().format('YYYYMMDDHHmmss')}`
}

function summarizeParams(jsonStr?: string) {
  if (!jsonStr) {
    return ''
  }
  try {
    const obj = JSON.parse(jsonStr)
    const entries = Object.entries(obj)
    if (entries.length === 0) {
      return ''
    }
    return entries
      .slice(0, 3)
      .map(([key, value]) => `${key}:${value}`)
      .join('闁?)
  } catch (_) {
    return jsonStr || ''
  }
}

function toggleGroup(group: string) {
  const index = collapsedGroups.value.indexOf(group)
  if (index > -1) {
    collapsedGroups.value.splice(index, 1)
    return
  }
  collapsedGroups.value.push(group)
}

function handleDateChange(val?: string) {
  if (val) {
    loadData()
  }
}

function loadMachineOptions(row: TodayRow) {
  const sameGroupRows = groupedData[row.processGroup] || []
  machineOptions.value = uniqueStrings([
    ...sameGroupRows.map(item => item.machineName || ''),
    row.machineName || ''
  ])
}

async function openConfirm(row: TodayRow) {
  confirmForm.taskId = row.taskId
  confirmForm.productionOrderNo = row.productionOrderNo
  confirmForm.processName = row.processName
  confirmForm.processGroup = row.processGroup
  confirmForm.shift = row.plannedShift || shiftOptions[0] || ''
  confirmForm.shiftLocked = Boolean(row.plannedShift)
  confirmForm.planQuantity = row.planQuantity
  confirmForm.dispatchQuantity = row.planQuantity
  confirmForm.scanCode = ''
  confirmForm.operator = operatorOptions.value[0] || ''

  loadMachineOptions(row)
  await genDispatchNo()
  confirmForm.machine = row.machineName || machineOptions.value[0] || ''
  confirmVisible.value = true
}

function simulateScan() {
  confirmForm.scanCode = confirmForm.dispatchNo
}

async function handleConfirm() {
  if (!confirmForm.shift) {
    ElMessage.warning('閻犲洤鍢查崢娑㈡焻婢跺顏ラ柣婵愬幗椤?)
    return
  }
  if (!confirmForm.machine) {
    ElMessage.warning('閻犲洤鍢查崢娑欐綇閹惧啿寮抽柟瀛樼墵閳ь剙顦扮€氥劑寮甸崫鍕叡')
    return
  }
  if (!confirmForm.operator) {
    ElMessage.warning('閻犲洨鍏橀埀顒€顦扮€氥劑骞欏鍕▕鐎?)
    return
  }

  submitLoading.value = true
  try {
    const res = await processTaskDispatch(confirmForm.taskId, {
      dispatch_no: confirmForm.dispatchNo,
      shift: confirmForm.shift,
      machine: confirmForm.machine,
      operator: confirmForm.operator
    })
    if (res.code === 200) {
      ElMessage.success('婵炲弶鍎虫导鎰板箣閹邦剙顫?)
      confirmVisible.value = false
      await loadData()
    } else {
      ElMessage.error(res.message || '婵炲弶鍎虫导鎰緞鏉堫偉袝')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '婵炲弶鍎虫导鎰板箮閵夆晜鏅?)
  } finally {
    submitLoading.value = false
  }
}

async function loadData() {
  const [orderMetaMap, knownGroups] = await Promise.all([loadOrderMetaMap(), loadKnownGroups()])
  let rows: TodayRow[] = []

  try {
    const res = await tasksAwaitingDispatch({ date: dayjs(selectedDate.value).format('YYYY-MM-DD') })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => ({
        taskId: task.task_id,
        productionOrderNo: task.production_order_no,
        productName: orderMetaMap.get(task.production_order_no)?.productName || '',
        productSpec: orderMetaMap.get(task.production_order_no)?.productSpec || '',
        processName: task.step_name,
        processGroup: task.step_group || task.step_name || '闁哄牜浜滈崹搴ｇ磼?,
        planQuantity: task.plan_quantity || 0,
        paramSummary: summarizeParams(task.process_params),
        plannedShift: task.shift || '',
        machineName: task.machine_name || '',
        dispatchStatus: task.dispatch_status || 'pending'
      }))
    }
  } catch (_) {
    const res = await processTaskList({ date: dayjs(selectedDate.value).format('YYYY-MM-DD'), status: 'pending' })
    if (res.code === 200) {
      rows = (res.data || []).map((task: any) => ({
        taskId: task.task_id,
        productionOrderNo: task.production_order_no,
        productName: orderMetaMap.get(task.production_order_no)?.productName || '',
        productSpec: orderMetaMap.get(task.production_order_no)?.productSpec || '',
        processName: task.step_name,
        processGroup: task.step_group || task.step_name || '闁哄牜浜滈崹搴ｇ磼?,
        planQuantity: task.plan_quantity || 0,
        paramSummary: summarizeParams(task.process_params),
        plannedShift: task.shift || '',
        machineName: task.machine_name || '',
        dispatchStatus: task.dispatch_status || 'pending'
      }))
    }
  }

  const byGroup: Record<string, TodayRow[]> = {}
  knownGroups.forEach(group => {
    byGroup[group] = []
  })
  rows.forEach(row => {
    const key = row.processGroup || row.processName || '闁哄牜浜滈崹搴ｇ磼?
    if (!byGroup[key]) {
      byGroup[key] = []
    }
    byGroup[key].push(row)
  })

  Object.keys(groupedData).forEach(key => {
    delete groupedData[key]
  })
  processGroups.value = Object.keys(byGroup).sort()
  processGroups.value.forEach(group => {
    groupedData[group] = byGroup[group] || []
  })
}

function refresh() {
  loadData()
}

onMounted(() => {
  loadData()
})
</script>

<style scoped>
.today-dispatch-container {
  padding: 20px;
  background-color: #f0f2f5;
  min-height: calc(100vh - 84px);
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title-wrap {
  display: flex;
  align-items: center;
}

.page-title {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.page-title-tag {
  font-weight: normal;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 15px;
}

.refresh-btn {
  font-size: 14px;
}

.group-section {
  margin-bottom: 25px;
}

.group-header {
  display: flex;
  align-items: center;
  padding: 10px 15px;
  background-color: #fff;
  border: 1px solid #ebeef5;
  border-bottom: none;
  cursor: pointer;
  user-select: none;
  transition: background-color 0.3s;
}

.group-header:hover {
  background-color: #f5f7fa;
}

.toggle-icon {
  margin-right: 10px;
  font-size: 18px;
  color: #909399;
  transition: transform 0.3s;
}

.toggle-icon.is-collapsed {
  transform: rotate(-90deg);
}

.group-name {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.dispatch-table {
  border-top: none;
}

.empty-state {
  margin-top: 50px;
}

.empty-text {
  padding: 20px;
  color: #909399;
  font-style: italic;
}

.scan-row {
  display: flex;
  gap: 10px;
  align-items: center;
}

:deep(.el-card__body) {
  padding: 20px;
}

:deep(.el-table th.el-table__cell) {
  background-color: #f5f7fa !important;
}
</style>
