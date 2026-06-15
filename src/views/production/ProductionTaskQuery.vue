<template>
  <div class="production-task-query-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">生产查询</div>
        <div class="header-actions">
          <el-button type="success" plain size="small" @click="handleExportProduction">
            <el-icon><Download /></el-icon> 导出Excel
          </el-button>
          <el-button type="success" plain size="small" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="small" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <!-- 查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="prodQueryForm" class="demo-form-inline">
          <el-form-item label="日期 起">
            <el-date-picker
              v-model="prodQueryForm.startDate"
              type="date"
              placeholder="开始日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="止">
            <el-date-picker
              v-model="prodQueryForm.endDate"
              type="date"
              placeholder="结束日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="派工单号">
            <el-input v-model="prodQueryForm.dispatchNo" placeholder="请输入派工单号" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleProdSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 结果表格区 -->
      <el-table
        :data="prodData"
        border
        stripe
        style="width: 100%"
        height="100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :min-width="col.minWidth"
            :sortable="col.sortable"
            :show-overflow-tooltip="col.showOverflow"
          >
            <template v-if="col.prop === 'qualified_rate'" #default="scope">
              <span :class="{ 'text-success': parseFloat(scope.row.qualified_rate) >= 90, 'text-warning': parseFloat(scope.row.qualified_rate) < 90 }">
                {{ scope.row.qualified_rate }}
              </span>
            </template>
          </el-table-column>
        </template>
        <el-table-column label="操作" width="100" fixed="right">
          <template #default="scope">
            <el-button type="primary" link @click="goInspect(scope.row)">去检验</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-container">
        <el-pagination
          v-model:current-page="prodPage.currentPage"
          v-model:page-size="prodPage.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="prodPage.total"
          @size-change="handleProdSizeChange"
          @current-change="handleProdCurrentChange"
        />
      </div>
    </el-card>

    <!-- 列设置弹窗 -->
    <el-dialog v-model="showColumnSetting" title="表格列设置" width="400px">
      <el-checkbox-group v-model="visibleColumns">
        <div v-for="col in allColumns" :key="col.prop" class="column-checkbox">
          <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Search, Download, Printer, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { getWorkReportList } from '@/api/dispatchOrder'
import { useRouter } from 'vue-router'
import dayjs from 'dayjs'
import printJS from 'print-js'

const router = useRouter()

// --- 报工查询相关 ---
const prodQueryForm = reactive({
  startDate: '',
  endDate: '',
  dispatchNo: ''
})

const prodPage = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

const prodData = ref<any[]>([])

const showColumnSetting = ref(false)
const allColumns = [
  { prop: 'report_time', label: '报工时间', width: '160', sortable: true, visible: true },
  { prop: 'dispatch_no', label: '派工单号', width: '140', visible: true },
  { prop: 'production_order_no', label: '生产单号', width: '140', visible: true },
  { prop: 'product_name', label: '产品名称', width: '150', visible: true },
  { prop: 'product_spec', label: '产品规格', minWidth: '150', showOverflow: true, visible: true },
  { prop: 'process_name', label: '工序', width: '100', visible: true },
  { prop: 'operator_name', label: '操作人', width: '100', visible: true },
  { prop: 'report_qty', label: '报工数', width: '100', visible: true },
  { prop: 'qualified_qty', label: '合格数', width: '100', visible: true },
  { prop: 'defective_qty', label: '不良数', width: '100', visible: true },
  { prop: 'qualified_rate', label: '合格率', width: '100', visible: true },
  { prop: 'defective_reasons', label: '不良原因', minWidth: '150', showOverflow: true, visible: true },
  { prop: 'remark', label: '备注', minWidth: '150', showOverflow: true, visible: true }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const defectDetailNames: Record<string, string> = {
  crack_qty: '裂纹',
  scratch_qty: '划伤',
  missing_corner_qty: '缺角',
  dirty_qty: '脏污',
  other_defect_qty: '其它'
}

const formatDefectiveReasons = (value: any) => {
  const text = String(value || '').trim()
  if (!text) return ''
  if (!text.startsWith('{')) return text

  try {
    const details = JSON.parse(text)
    if (!details || typeof details !== 'object') return text
    const reasons = Object.entries(defectDetailNames)
      .filter(([key]) => Number(details[key] || 0) > 0)
      .map(([, name]) => name)
    return reasons.join('、') || ''
  } catch (_) {
    return text
  }
}

const handleProdSearch = async () => {
  try {
    const res = await getWorkReportList({
      startDate: prodQueryForm.startDate ? dayjs(prodQueryForm.startDate).format('YYYY-MM-DD') : '',
      endDate: prodQueryForm.endDate ? dayjs(prodQueryForm.endDate).format('YYYY-MM-DD') : '',
      dispatchNo: prodQueryForm.dispatchNo,
      page: prodPage.currentPage,
      pageSize: prodPage.pageSize
    })
    if (res.code === 200) {
      const records = res.data?.list || []
      prodData.value = records.map((item: any) => ({
        ...item,
        report_time: item.report_time ? dayjs(item.report_time).format('YYYY-MM-DD HH:mm:ss') : '',
        qualified_rate: item.qualified_rate ? item.qualified_rate + '%' : '0%',
        defective_reasons: formatDefectiveReasons(item.defective_reasons || item.defect_details)
      }))
      prodPage.total = res.data?.total || 0
    } else {
      ElMessage.error(res.message || '查询报工记录失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报工记录报错')
  }
}

const goInspect = (row: any) => {
  router.push({
    path: '/inspection/entry',
    query: { dispatch_no: row.dispatch_no }
  })
}

const handleExportProduction = () => {
  ElMessage.success('正在导出生产数据...')
}

const handleProdSizeChange = (val: number) => {
  prodPage.pageSize = val
  handleProdSearch()
}

const handleProdCurrentChange = (val: number) => {
  prodPage.currentPage = val
  handleProdSearch()
}

const printTable = () => {
  if (prodData.value.length === 0) {
    ElMessage.warning('没有可打印的数据')
    return
  }

  const activeCols = allColumns.filter(col => visibleColumns.value.includes(col.prop))
  if (activeCols.length === 0) {
    ElMessage.warning('请至少选择一列打印')
    return
  }

  const printData = prodData.value.map(row => {
    const newRow: any = {}
    activeCols.forEach(col => {
      newRow[col.prop] = row[col.prop]
    })
    return newRow
  })

  printJS({
    printable: printData,
    properties: activeCols.map(col => ({ field: col.prop, displayName: col.label })),
    type: 'json',
    header: '<h2 style="text-align:center;">生产查询报表</h2>',
    gridHeaderStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center; background-color: #f8f8f8;',
    gridStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center;'
  })
}

// 初始化默认日期
onMounted(() => {
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
  prodQueryForm.startDate = firstDay.toISOString()
  prodQueryForm.endDate = lastDay.toISOString()
  
  // 初始加载数据
  handleProdSearch()
})
</script>

<style scoped>
.production-task-query-container {
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
}
.production-task-query-container :deep(.el-card) {
  flex: 1;
  display: flex;
  flex-direction: column;
}
.production-task-query-container :deep(.el-card__body) {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 24px;
  overflow: hidden;
}
.query-area {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-bottom: 20px;
  flex-shrink: 0;
  border: 1px solid rgba(80, 121, 158, 0.06);
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  flex-shrink: 0;
}
.text-success {
  color: #67C23A;
}
.text-warning {
  color: #E6A23C;
}
.column-checkbox {
  margin-bottom: 10px;
  padding: 4px 0;
  border-radius: 6px;
  transition: background-color 0.2s ease;
}
.column-checkbox:hover {
  background-color: #f5f7fa;
}
.header-actions {
  display: flex;
  gap: 10px;
}
:deep(.el-form-item) {
  margin-bottom: 15px;
  margin-right: 15px;
}
.demo-form-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}
</style>
