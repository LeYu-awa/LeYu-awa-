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
          <el-form-item label="采购单号">
            <el-input v-model="prodQueryForm.purchaseOrderNo" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="产品规格">
            <el-input v-model="prodQueryForm.productSpec" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="工序">
            <el-select v-model="prodQueryForm.process" placeholder="请选择" style="width: 100px">
              <el-option label="全部" value="全部" />
              <el-option label="精雕" value="精雕" />
              <el-option label="研磨" value="研磨" />
              <el-option label="抛光" value="抛光" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-checkbox-group v-model="prodQueryForm.processTypes">
              <el-checkbox label="精雕" />
              <el-checkbox label="研磨" />
              <el-checkbox label="抛光" />
            </el-checkbox-group>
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
            <template v-if="col.prop === 'passRate'" #default="scope">
              <span :class="{ 'text-success': parseFloat(scope.row.passRate) >= 90, 'text-warning': parseFloat(scope.row.passRate) < 90 }">
                {{ scope.row.passRate }}
              </span>
            </template>
          </el-table-column>
        </template>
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
import { productionDashboardQuery } from '@/api/production'
import dayjs from 'dayjs'
import printJS from 'print-js'

// --- 生产查询相关 ---
const prodQueryForm = reactive({
  startDate: '',
  endDate: '',
  purchaseOrderNo: '',
  productSpec: '',
  process: '全部',
  processTypes: [] as string[]
})

const prodPage = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

const prodData = ref<any[]>([])

const showColumnSetting = ref(false)
const allColumns = [
  { prop: 'date', label: '日期', width: '120', sortable: true, visible: true },
  { prop: 'productionOrderNo', label: '生产订单号', width: '140', visible: true },
  { prop: 'purchaseOrderNo', label: '采购单号', width: '140', visible: true },
  { prop: 'productInfo', label: '产品规格', minWidth: '250', showOverflow: true, visible: true },
  { prop: 'process', label: '工序', width: '100', visible: true },
  { prop: 'inputQty', label: '投入数', width: '100', visible: true },
  { prop: 'qualifiedQty', label: '合格数', width: '100', visible: true },
  { prop: 'passRate', label: '合格率', width: '100', visible: true },
  { prop: 'defects', label: '不良项', minWidth: '200', showOverflow: true, visible: true },
  { prop: 'inspector', label: '检验人', width: '100', visible: true }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const handleProdSearch = async () => {
  try {
    const res = await productionDashboardQuery({
      prodStartDate: prodQueryForm.startDate ? dayjs(prodQueryForm.startDate).format('YYYY-MM-DD') : '',
      prodEndDate: prodQueryForm.endDate ? dayjs(prodQueryForm.endDate).format('YYYY-MM-DD') : '',
      purchaseOrderNo: prodQueryForm.purchaseOrderNo,
      productSpec: prodQueryForm.productSpec,
      process: prodQueryForm.process === '全部' ? '' : prodQueryForm.process,
      processTypes: prodQueryForm.processTypes.join(',')
    })
    if (res.code === 200) {
      const productionRecords = res.data?.prodData || res.data?.production_records || []
      prodData.value = productionRecords.map((item: any) => ({
        date: item.date ? dayjs(item.date).format('YYYY-MM-DD') : '',
        productionOrderNo: item.productionOrderNo || item.production_order_no || '',
        purchaseOrderNo: item.purchaseOrderNo || item.purchase_order_no || '',
        productInfo: item.productInfo || item.product_info || '',
        process: item.process || '',
        inputQty: item.inputQty || item.input_qty || 0,
        qualifiedQty: item.qualifiedQty || item.qualified_qty || 0,
        passRate: item.passRate || item.pass_rate || '0%',
        defects: item.defects || '',
        inspector: item.inspector || ''
      }))
      prodPage.total = prodData.value.length
    } else {
      ElMessage.error(res.message || '查询生产记录失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询生产记录报错')
  }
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
