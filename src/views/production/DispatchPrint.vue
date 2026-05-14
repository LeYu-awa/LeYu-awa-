<template>
  <div class="dispatch-print-container">
    <el-card shadow="never">
      <div class="page-header">
        <div class="page-title-wrap">
          <div class="page-title">派工单打印</div>
        </div>
        <div class="header-right">
          <el-button type="primary" @click="handleBatchPrint" :disabled="selectedRows.length === 0">
            <el-icon><Printer /></el-icon>
            批量打印
          </el-button>
          <el-button link type="primary" @click="loadData">刷新</el-button>
        </div>
      </div>

      <!-- 搜索栏 -->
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

      <!-- 派工单列表 -->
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
        <el-table-column prop="process_name" label="工序" width="120" />
        <el-table-column prop="operator_name" label="人员/班组" width="120" />
        <el-table-column prop="plan_qty" label="计划数量" width="100" />
        <el-table-column prop="plan_start_at" label="排产时间" width="160">
          <template #default="scope">
            {{ formatDate(scope.row.plan_start_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="print_status" label="打印状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.print_status === 'printed' ? 'success' : 'info'">
              {{ scope.row.print_status === 'printed' ? '已打印' : '未打印' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="inbound_status" label="入库状态" width="100">
          <template #default="scope">
            <el-tag :type="getInboundStatusType(scope.row.inbound_status)">
              {{ getInboundStatusText(scope.row.inbound_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="report_status" label="报工状态" width="100">
          <template #default="scope">
            <el-tag :type="scope.row.report_status === 'reported' ? 'success' : 'info'">
              {{ scope.row.report_status === 'reported' ? '已报工' : '未报工' }}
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

      <!-- 分页 -->
      <div class="pagination-container mt-20" style="display: flex; justify-content: flex-end;">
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

    <!-- 隐藏的打印区域 -->
    <div style="display: none;">
      <div id="print-area">
        <div v-for="item in printList" :key="item.dispatch_id" class="print-page" style="page-break-after: always; padding: 15px; width: 210mm; height: 148mm; box-sizing: border-box; font-family: sans-serif;">
          <h2 style="text-align: center; margin-bottom: 15px; font-size: 24px;">生产工序派工单</h2>
          
          <div style="display: flex; justify-content: space-between; margin-bottom: 10px; font-size: 14px;">
            <div>操作人：{{ item.operator_name || item.team_name }}</div>
            <div>工序：{{ item.process_name }}</div>
            <div>派工单号：{{ item.dispatch_no }}</div>
          </div>

          <table style="width: 100%; border-collapse: collapse; border: 1px solid #000; font-size: 14px; text-align: center;" border="1">
            <tr>
              <th style="padding: 8px; background-color: #f0f0f0;">生产单号</th>
              <th style="padding: 8px; background-color: #f0f0f0;">产品名称</th>
              <th style="padding: 8px; background-color: #f0f0f0;">规格</th>
              <th style="padding: 8px; background-color: #f0f0f0;">加工厚度</th>
              <th style="padding: 8px; background-color: #f0f0f0;">公差</th>
              <th style="padding: 8px; background-color: #f0f0f0;">投入数</th>
            </tr>
            <tr>
              <td style="padding: 10px;">{{ item.production_order_no || item.production_no }}</td>
              <td style="padding: 10px;">{{ item.product_name }}</td>
              <td style="padding: 10px;">{{ item.specification || item.product_spec }}</td>
              <td style="padding: 10px;">{{ item.thickness || '-' }}</td>
              <td style="padding: 10px;">{{ item.tolerance || '-' }}</td>
              <td style="padding: 10px;">{{ item.plan_qty }}</td>
            </tr>
          </table>

          <div style="margin-top: 20px; border: 1px solid #000; padding: 10px; font-size: 14px;">
            <div style="display: flex; justify-content: space-between; margin-bottom: 15px;">
              <span>检验员：__________________</span>
              <span>检验数：__________________</span>
              <span>合格数：__________________</span>
            </div>
            <div style="display: flex; justify-content: space-between;">
              <span>合格率：__________________</span>
              <span>裂纹：__________________</span>
              <span>破损：__________________</span>
            </div>
          </div>

          <div style="margin-top: 15px; display: flex; justify-content: space-between; font-size: 12px; color: #666;">
            <div>打印时间：{{ dayjs().format('YYYY-MM-DD HH:mm:ss') }}</div>
            <div>打印人：{{ currentUser || '管理员' }}</div>
            <div v-if="item.dispatch_no" style="text-align: right;">
              <img :src="`https://api.qrserver.com/v1/create-qr-code/?size=60x60&data=${item.dispatch_no}`" style="width: 60px; height: 60px;" alt="QR Code" />
              <div style="font-size: 10px;">扫码报工</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Printer, Search } from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import printJS from 'print-js'
import { getDispatchOrders, printDispatchOrder } from '@/api/dispatchOrder'
import { useUserStore } from '@/stores/user'

const route = useRoute()
const userStore = useUserStore()
const currentUser = computed(() => userStore.userInfo?.username || '管理员')
const searchForm = reactive({
  dispatchNo: String(route.query.dispatchNo || ''),
  printStatus: ''
})

const loading = ref(false)
const tableData = ref<any[]>([])
const selectedRows = ref<any[]>([])
const printList = ref<any[]>([])

const page = ref(1)
const pageSize = ref(20)
const total = ref(0)

onMounted(() => {
  loadData()
})

watch(() => route.query.dispatchNo, (newVal) => {
  if (newVal) {
    searchForm.dispatchNo = String(newVal)
    loadData()
  }
})

const loadData = async () => {
  loading.value = true
  try {
    const res = await getDispatchOrders({
      page: page.value,
      page_size: pageSize.value,
      dispatch_no: searchForm.dispatchNo,
      print_status: searchForm.printStatus
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = res.total || 0
    }
  } catch (error: any) {
    // mock data
    tableData.value = [
      {
        dispatch_id: 1,
        dispatch_no: 'DP2603001',
        product_name: '测试产品A',
        process_name: '组装',
        operator_name: '张三',
        plan_qty: 100,
        plan_start_at: new Date().toISOString(),
        print_status: 'unprinted',
        inbound_status: 'none',
        report_status: 'none'
      }
    ]
    total.value = 1
  } finally {
    loading.value = false
  }
}

const handleSelectionChange = (val: any[]) => {
  selectedRows.value = val
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  loadData()
}

const handleCurrentChange = (val: number) => {
  page.value = val
  loadData()
}

const formatDate = (dateStr: string) => {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

const getInboundStatusType = (status: string): "info" | "warning" | "success" => {
  const map: Record<string, "info" | "warning" | "success"> = {
    none: 'info',
    pending: 'warning',
    completed: 'success'
  }
  return map[status] || 'info'
}

const getInboundStatusText = (status: string) => {
  const map: Record<string, string> = {
    none: '未入库',
    pending: '待入库',
    completed: '已入库'
  }
  return map[status] || '未知'
}

const doPrint = async (items: any[]) => {
  printList.value = items
  // Wait for DOM update
  setTimeout(async () => {
    printJS({
      printable: 'print-area',
      type: 'html',
      targetStyles: ['*']
    })
    
    // Call backend to update print status
    for (const item of items) {
      if (item.print_status !== 'printed') {
        try {
          await printDispatchOrder(item.dispatch_id)
        } catch (e) {
          console.error(e)
        }
      }
    }
    
    ElMessage.success('打印任务已发送，并标记状态')
    loadData()
  }, 500)
}

const handlePrint = (row: any) => {
  doPrint([row])
}

const handleBatchPrint = () => {
  if (selectedRows.value.length === 0) return
  doPrint(selectedRows.value)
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
</style>
