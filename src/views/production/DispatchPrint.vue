<template>
  <div class="dispatch-print-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">加工单打印</div>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="handleBatchPrint" :disabled="selectedRows.length === 0">
            <el-icon><Printer /></el-icon>
            批量打印
          </el-button>
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <div class="search-bar mb-20">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="派工单号">
            <el-input v-model="searchForm.dispatchNo" placeholder="请输入派工单号" clearable @keyup.enter="loadData" />
          </el-form-item>
          <el-form-item label="打印状态">
            <el-select v-model="searchForm.printStatus" placeholder="选择状态" clearable style="width: 120px">
              <el-option label="未打印" value="unprinted" />
              <el-option label="已打印" value="printed" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="loadData">查询</el-button>
          </el-form-item>
        </el-form>
      </div>

      <el-table
        :data="tableData"
        border
        stripe
        style="width: 100%"
        @selection-change="handleSelectionChange"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
        v-loading="loading"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="dispatch_no" label="派工单号" min-width="150" />
        <el-table-column prop="product_name" label="产品名称" min-width="150" show-overflow-tooltip />
        <el-table-column prop="product_spec" label="规格" min-width="120" show-overflow-tooltip />
        <el-table-column prop="process_name" label="工序" width="120" />
        <el-table-column prop="operator_name" label="人员/班组" width="120" />
        <el-table-column prop="plan_qty" label="计划数量" width="100" />
        <el-table-column prop="plan_start_at" label="排产时间" width="160">
          <template #default="scope">
            {{ formatDispatchDate(scope.row.plan_start_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="print_status" label="打印状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.print_status === 'printed' ? 'success' : 'info'">
              {{ getDispatchPrintStatusText(scope.row.print_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="inbound_status" label="入库状态" width="100">
          <template #default="scope">
            <el-tag :type="getDispatchInboundStatusType(scope.row.inbound_status)">
              {{ getDispatchInboundStatusText(scope.row.inbound_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="report_status" label="报工状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.report_status === 'reported' ? 'success' : 'info'">
              {{ getDispatchReportStatusText(scope.row.report_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="handlePrint(scope.row)">
              打印
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container mt-20">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <DispatchPrintPreviewDialog
      v-model="printDialogVisible"
      ref="printPreviewRef"
      :items="printList"
      :current-user="currentUser"
      :confirm-loading="previewLoading"
      confirm-text="打印"
      @confirm="handlePreviewConfirm"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Printer } from '@element-plus/icons-vue'
import DispatchPrintPreviewDialog from '@/components/DispatchPrintPreviewDialog.vue'
import { getDispatchOrders, printDispatchOrder } from '@/api/dispatchOrder'
import { inspectionList } from '@/api/inspection'
import { useUserStore } from '@/stores/user'
import {
  formatDispatchDate,
  getDispatchInboundStatusText,
  getDispatchInboundStatusType,
  getDispatchPrintStatusText,
  getDispatchReportStatusText,
  type DispatchPrintPreviewItem
} from '@/utils/dispatchPrint'

const route = useRoute()
const userStore = useUserStore()

const currentUser = computed(() => userStore.userInfo?.username || '管理员')
const searchForm = reactive({
  dispatchNo: String(route.query.dispatchNo || ''),
  printStatus: ''
})

const loading = ref(false)
const previewLoading = ref(false)
const printDialogVisible = ref(false)
const tableData = ref<DispatchPrintPreviewItem[]>([])
const selectedRows = ref<DispatchPrintPreviewItem[]>([])
const printList = ref<DispatchPrintPreviewItem[]>([])
const printPreviewRef = ref<InstanceType<typeof DispatchPrintPreviewDialog> | null>(null)

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

onMounted(() => {
  loadData()
})

watch(
  () => route.query.dispatchNo,
  newVal => {
    searchForm.dispatchNo = String(newVal || '')
    page.value = 1
    loadData()
  }
)

async function loadData() {
  loading.value = true
  try {
    const res = await getDispatchOrders({
      page: page.value,
      page_size: pageSize.value,
      dispatch_no: searchForm.dispatchNo,
      print_status: searchForm.printStatus
    })
    if (res.code === 200) {
      tableData.value = Array.isArray(res.data) ? res.data : []
      total.value = Number(res.total || 0)
      return
    }
    ElMessage.error(res.message || '加载失败')
  } catch (error: any) {
    ElMessage.error(error.message || '请求异常')
  } finally {
    loading.value = false
  }
}

function handleSelectionChange(val: DispatchPrintPreviewItem[]) {
  selectedRows.value = val
}

function handleSizeChange(val: number) {
  pageSize.value = val
  loadData()
}

function handleCurrentChange(val: number) {
  page.value = val
  loadData()
}

async function markPrinted(items: DispatchPrintPreviewItem[]) {
  const pendingItems = items.filter(item => item.print_status !== 'printed' && item.dispatch_id)
  await Promise.all(pendingItems.map(item => printDispatchOrder(item.dispatch_id as number)))
}

function doPrint(items: DispatchPrintPreviewItem[]) {
  preparePrintList(items)
}

async function handlePrint(row: DispatchPrintPreviewItem) {
  await doPrint([row])
}

async function handleBatchPrint() {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先勾选需要打印的派工单')
    return
  }
  await doPrint(selectedRows.value)
}

async function fetchLatestInspectionMap(dispatchNos: string[]) {
  const normalizedNos = Array.from(new Set(dispatchNos.map(item => String(item || '').trim()).filter(Boolean)))
  const result = new Map<string, any>()
  await Promise.all(
    normalizedNos.map(async dispatchNo => {
      try {
        const res = await inspectionList({ dispatchNo })
        if (res.code === 200 && Array.isArray(res.data) && res.data.length > 0) {
          result.set(dispatchNo, res.data[0])
        }
      } catch (_) {}
    })
  )
  return result
}

async function preparePrintList(items: DispatchPrintPreviewItem[]) {
  previewLoading.value = true
  try {
    const inspectionMap = await fetchLatestInspectionMap(items.map(item => String(item.dispatch_no || '')))
    printList.value = items.map(item => {
      const inspection = inspectionMap.get(String(item.dispatch_no || '').trim())
      const qualifiedQty = Number(inspection?.qualified_qty || 0)
      const unqualifiedQty = Number(inspection?.unqualified_qty || 0)
      return {
        ...item,
        inspection_total_qty: qualifiedQty + unqualifiedQty,
        inspection_qualified_qty: qualifiedQty,
        inspection_unqualified_qty: unqualifiedQty,
        inspection_defect_reasons: inspection?.defect_reasons || '',
        inspection_remark: inspection?.remark || '',
        inspection_inspector: inspection?.operator_name || '',
        inspection_date: inspection?.inspectionDate || ''
      }
    })
    printDialogVisible.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '加载检验记录失败')
  } finally {
    previewLoading.value = false
  }
}

async function handlePreviewConfirm() {
  if (!printPreviewRef.value) {
    ElMessage.error('打印预览尚未准备完成')
    return
  }

  previewLoading.value = true
  try {
    await printPreviewRef.value.print()
    await markPrinted(printList.value)
    printDialogVisible.value = false
    ElMessage.success('打印任务已发送，并标记状态')
    await loadData()
  } catch (error: any) {
    console.error('打印发生错误:', error)
    ElMessage.error('RAW打印任务发送失败，请检查本地南天打印代理与打印机连接: ' + (error.message || '未知错误'))
  } finally {
    previewLoading.value = false
  }
}
</script>

<style scoped>
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title {
  font-size: 18px;
  font-weight: bold;
}

.pagination-container {
  display: flex;
  justify-content: flex-end;
}
</style>
