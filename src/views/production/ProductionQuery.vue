<template>
  <div class="production-query-container">
    
    <!-- 上半部分：销售订单查询模块 -->
    <el-card class="mb-30">
      <div class="page-title-container">
        <div class="page-title">销售订单查询</div>
        <el-button type="success" plain size="small" @click="handleExportSales">
          <el-icon><Download /></el-icon> 导出Excel
        </el-button>
      </div>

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
            <el-input v-model="salesQueryForm.purchaseOrderNo" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="产品规格">
            <el-input v-model="salesQueryForm.productSpec" placeholder="请输入" clearable style="width: 150px" />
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
      <div class="page-title-container">
        <div class="page-title">生产查询</div>
        <el-button type="success" plain size="small" @click="handleExportProduction">
          <el-icon><Download /></el-icon> 导出Excel
        </el-button>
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
import { productionDashboardQuery } from '@/api/production'
import dayjs from 'dayjs'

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

const salesData = ref<any[]>([])

const handleSalesSearch = async () => {
  try {
    const res = await productionDashboardQuery({
      salesStartDate: salesQueryForm.startDate,
      salesEndDate: salesQueryForm.endDate,
      purchaseOrderNo: salesQueryForm.purchaseOrderNo,
      productSpec: salesQueryForm.productSpec,
      pendingQty: salesQueryForm.pendingQty
    })
    if (res.code === 200) {
      salesData.value = (res.data?.sales_orders || []).map((item: any) => ({
        customerName: item.customer_name || '',
        productionOrderNo: item.production_order_no || '',
        purchaseOrderNo: item.purchase_order_no || '',
        customerMaterialNo: item.customer_material_no || '',
        productName: item.product_name || '',
        productSpec: item.product_spec || '',
        orderQuantity: item.order_quantity || 0,
        price: item.price ? `¥${item.price}` : '',
        deliveredQty: item.delivered_qty || 0,
        pendingQty: item.pending_qty || 0
      }))
      salesPage.total = salesData.value.length
    } else {
      ElMessage.error(res.message || '查询销售订单失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询销售订单报错')
  }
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

const prodData = ref<any[]>([])

const handleProdSearch = async () => {
  try {
    const res = await productionDashboardQuery({
      prodStartDate: prodQueryForm.startDate,
      prodEndDate: prodQueryForm.endDate,
      purchaseOrderNo: prodQueryForm.purchaseOrderNo,
      productSpec: prodQueryForm.productSpec,
      process: prodQueryForm.process === '全部' ? '' : prodQueryForm.process,
      processTypes: prodQueryForm.processTypes.join(',')
    })
    if (res.code === 200) {
      prodData.value = (res.data?.production_records || []).map((item: any) => ({
        date: item.date ? dayjs(item.date).format('YYYY-MM-DD') : '',
        productionOrderNo: item.production_order_no || '',
        purchaseOrderNo: item.purchase_order_no || '',
        productInfo: item.product_info || '',
        process: item.process || '',
        inputQty: item.input_qty || 0,
        qualifiedQty: item.qualified_qty || 0,
        passRate: item.pass_rate || '0%',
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

// 初始化默认日期
onMounted(() => {
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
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
  margin-bottom: 15px;
  margin-right: 15px;
}
/* 解决多选框和选择框导致高度不一致的问题 */
:deep(.el-form-item__content) {
  display: flex;
  align-items: center;
}
/* 给表单增加 flex wrap 属性使其自然换行 */
.demo-form-inline {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
}
</style>
