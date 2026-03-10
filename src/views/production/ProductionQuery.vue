<template>
  <div class="production-query-container">
    
    <!-- 上半部分：销售订单查询模块 -->
    <el-card class="mb-30">
      <template #header>
        <div class="card-header">
          <span>销售订单查询</span>
          <el-button type="success" plain size="small" @click="handleExportSales">
            <el-icon><Download /></el-icon> 导出Excel
          </el-button>
        </div>
      </template>

      <!-- 查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="salesQueryForm" class="demo-form-inline">
          <el-form-item label="日期 起">
            <el-date-picker
              v-model="salesQueryForm.startDate"
              type="date"
              placeholder="开始日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="止">
            <el-date-picker
              v-model="salesQueryForm.endDate"
              type="date"
              placeholder="结束日期"
              style="width: 140px"
            />
          </el-form-item>
          <el-form-item label="采购单号">
            <el-input v-model="salesQueryForm.purchaseOrderNo" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="产品规格">
            <el-input v-model="salesQueryForm.productSpec" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="待交数量 ≥">
            <el-input v-model="salesQueryForm.pendingQty" type="number" placeholder="请输入" clearable style="width: 100px" />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSalesSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 结果表格区 -->
      <el-table
        :data="salesData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="customerName" label="客户名称" width="120" />
        <el-table-column prop="productionOrderNo" label="生产订单号" width="140" sortable />
        <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
        <el-table-column prop="customerMaterialNo" label="客户物料号" width="140" />
        <el-table-column prop="productName" label="产品名称" width="120" />
        <el-table-column prop="productSpec" label="产品规格" width="150" />
        <el-table-column prop="orderQuantity" label="订单数量" width="100" sortable />
        <el-table-column prop="price" label="单价" width="80" />
        <el-table-column prop="deliveredQty" label="已交数量" width="100" />
        <el-table-column prop="pendingQty" label="待交数量" width="100" sortable>
          <template #default="scope">
            <span :class="{ 'text-danger': scope.row.pendingQty > 0 }">{{ scope.row.pendingQty }}</span>
          </template>
        </el-table-column>
      </el-table>
      
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="salesPage.currentPage"
          v-model:page-size="salesPage.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="salesPage.total"
          @size-change="handleSalesSizeChange"
          @current-change="handleSalesCurrentChange"
        />
      </div>
    </el-card>

    <!-- 下半部分：生产查询模块 -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>生产查询</span>
          <el-button type="success" plain size="small" @click="handleExportProduction">
            <el-icon><Download /></el-icon> 导出Excel
          </el-button>
        </div>
      </template>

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
            <el-input v-model="prodQueryForm.purchaseOrderNo" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="产品规格">
            <el-input v-model="prodQueryForm.productSpec" placeholder="请输入" clearable />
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
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="date" label="日期" width="120" sortable />
        <el-table-column prop="productionOrderNo" label="生产订单号" width="140" />
        <el-table-column prop="purchaseOrderNo" label="采购单号" width="140" />
        <el-table-column prop="productInfo" label="产品规格" width="200" show-overflow-tooltip />
        <el-table-column prop="process" label="工序" width="100" />
        <el-table-column prop="inputQty" label="投入数" width="100" />
        <el-table-column prop="qualifiedQty" label="合格数" width="100" />
        <el-table-column prop="passRate" label="合格率" width="100">
          <template #default="scope">
            <span :class="{ 'text-success': parseFloat(scope.row.passRate) >= 90, 'text-warning': parseFloat(scope.row.passRate) < 90 }">
              {{ scope.row.passRate }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="defects" label="不良项" width="150" show-overflow-tooltip />
        <el-table-column prop="inspector" label="检验人" width="100" />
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
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search, Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

// --- 销售订单查询相关 ---
const salesQueryForm = reactive({
  startDate: '',
  endDate: '',
  purchaseOrderNo: '',
  productSpec: '',
  pendingQty: ''
})

const salesPage = reactive({
  currentPage: 1,
  pageSize: 10,
  total: 0
})

const salesData = ref([
  {
    customerName: '上海高施',
    productionOrderNo: 'PN26030001',
    purchaseOrderNo: 'PO20260301',
    customerMaterialNo: '01.01.025.121',
    productName: 'BF33单批片',
    productSpec: '85*85*0.17',
    orderQuantity: 2000,
    price: '¥18',
    deliveredQty: 1500,
    pendingQty: 500
  },
  {
    customerName: '常州协佳',
    productionOrderNo: 'PN26030002',
    purchaseOrderNo: 'PO20260305',
    customerMaterialNo: '02.01.025.122',
    productName: 'BF33单批片',
    productSpec: '85*85*0.25',
    orderQuantity: 1000,
    price: '¥20',
    deliveredQty: 1000,
    pendingQty: 0
  }
])

const handleSalesSearch = () => {
  ElMessage.success('销售订单查询成功')
  // 模拟刷新数据
  salesPage.total = salesData.value.length
}

const handleExportSales = () => {
  ElMessage.success('正在导出销售订单数据...')
}

const handleSalesSizeChange = (val: number) => {
  salesPage.pageSize = val
  handleSalesSearch()
}

const handleSalesCurrentChange = (val: number) => {
  salesPage.currentPage = val
  handleSalesSearch()
}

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

const prodData = ref([
  {
    date: '2026-03-06',
    productionOrderNo: 'PN26030001',
    purchaseOrderNo: 'PO20260301',
    productInfo: 'BF33单批片 85*85*0.17',
    process: '研磨',
    inputQty: 2000,
    qualifiedQty: 1950,
    passRate: '97.5%',
    defects: '划痕',
    inspector: '张三'
  },
  {
    date: '2026-03-07',
    productionOrderNo: 'PN26030001',
    purchaseOrderNo: 'PO20260301',
    productInfo: 'BF33单批片 85*85*0.17',
    process: '抛光',
    inputQty: 1950,
    qualifiedQty: 1900,
    passRate: '97.4%',
    defects: '崩边',
    inspector: '李四'
  }
])

const handleProdSearch = () => {
  ElMessage.success('生产查询成功')
  prodPage.total = prodData.value.length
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

// 初始化默认日期
onMounted(() => {
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
  // 格式化日期 YYYY-MM-DD (Date Picker会自动处理Date对象，这里为了逻辑统一)
  salesQueryForm.startDate = firstDay.toISOString()
  salesQueryForm.endDate = lastDay.toISOString()
  
  prodQueryForm.startDate = firstDay.toISOString()
  prodQueryForm.endDate = lastDay.toISOString()
  
  // 初始加载数据
  handleSalesSearch()
  handleProdSearch()
})
</script>

<style scoped>
.production-query-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: bold;
  font-size: 16px;
}
.mb-30 {
  margin-bottom: 30px;
}
.query-area {
  background-color: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.text-danger {
  color: #F56C6C;
  font-weight: bold;
}
.text-success {
  color: #67C23A;
}
.text-warning {
  color: #E6A23C;
}
:deep(.el-form-item) {
  margin-bottom: 0;
  margin-right: 15px;
}
</style>
