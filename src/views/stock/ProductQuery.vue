<template>
  <div class="product-query-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>产品查询</span>
        </div>
      </template>

      <!-- 顶部查询条件区 -->
      <div class="query-area">
        <!-- 第一行 -->
        <el-form :inline="true" :model="queryForm" class="demo-form-inline">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="起">
                <el-date-picker
                  v-model="queryForm.startDate"
                  type="date"
                  placeholder="开始日期"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="止">
                <el-date-picker
                  v-model="queryForm.endDate"
                  type="date"
                  placeholder="结束日期"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-tag>日期</el-tag>
            </el-col>
          </el-row>

          <!-- 第二行 -->
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="按类型">
                <el-select v-model="queryForm.queryType" placeholder="查询类型" style="width: 100%">
                  <el-option label="按产品" value="product" />
                  <el-option label="按入库单" value="inbound" />
                  <el-option label="按出库单" value="outbound" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-button type="primary" plain @click="handleFilterType('out')">出库</el-button>
              <el-button plain @click="handlePrint('statement')">对账单打印</el-button>
              <el-select v-model="queryForm.printTemplate1" placeholder="模板：1.2.3" style="width: 120px; margin-left: 10px;">
                <el-option label="模板1" value="1" />
                <el-option label="模板2" value="2" />
                <el-option label="模板3" value="3" />
              </el-select>
            </el-col>
            <el-col :span="6">
              <el-button type="success" plain @click="handleExport">
                <el-icon><Download /></el-icon> 导出 EXCEL
              </el-button>
            </el-col>
          </el-row>

          <!-- 第三行 -->
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="按客户">
                <el-select v-model="queryForm.customer" placeholder="请选择客户" style="width: 100%" clearable>
                  <el-option label="深圳鑫振华" value="深圳鑫振华" />
                  <el-option label="上海高施" value="上海高施" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-button type="primary" plain @click="handleFilterType('in')">入库</el-button>
              <el-button plain @click="handlePrint('query')">查询打印</el-button>
              <el-select v-model="queryForm.printTemplate2" placeholder="模板：1.2.3" style="width: 120px; margin-left: 10px;">
                <el-option label="模板1" value="1" />
                <el-option label="模板2" value="2" />
                <el-option label="模板3" value="3" />
              </el-select>
            </el-col>
            <el-col :span="6">
              <el-button type="primary" @click="handleSearch">
                <el-icon><Search /></el-icon> 查询
              </el-button>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <!-- 中间快捷筛选区 -->
      <div class="filter-area">
        <el-form :inline="true" :model="filterForm" class="demo-form-inline">
          <el-form-item label="产品类型">
            <el-select v-model="filterForm.productType" placeholder="请选择" clearable style="width: 150px">
              <el-option label="BF33单抛片" value="BF33单抛片" />
              <el-option label="BF33双抛片" value="BF33双抛片" />
            </el-select>
          </el-form-item>
          <el-form-item label="规格(mm)">
            <el-input v-model="filterForm.spec" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="材料名称">
            <el-input v-model="filterForm.materialName" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item label="客户编码">
            <el-input v-model="filterForm.customerCode" placeholder="请输入" clearable style="width: 150px" />
          </el-form-item>
          <el-form-item>
            <el-checkbox v-model="filterForm.allowEditPrice">权限修改价格</el-checkbox>
          </el-form-item>
        </el-form>
      </div>

      <!-- 底部表格展示区 -->
      <div class="table-area">
        <el-table
          :data="tableData"
          border
          stripe
          style="width: 100%"
          :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
          :cell-style="{ textAlign: 'center' }"
        >
          <el-table-column prop="productionOrderNo" label="生产单号" width="140" fixed />
          <el-table-column prop="inboundOrderNo" label="入库单号" width="160" />
          <el-table-column prop="materialCode" label="物料编码" width="160" />
          <el-table-column prop="materialName" label="材料名称" width="120" />
          <el-table-column prop="productType" label="产品类型" width="120" />
          <el-table-column prop="spec" label="规格(mm)" width="150" />
          <el-table-column prop="unit" label="单位" width="60" />
          <el-table-column prop="inboundQty" label="入库数量" width="100" />
          <el-table-column prop="outboundQty" label="出库数量(PCS)" width="120" />
          <el-table-column prop="balanceQty" label="结存数量" width="100" />
          <el-table-column prop="customer" label="客户" width="120" />
          <el-table-column prop="price" label="价格" width="100">
            <template #default="scope">
              <span v-if="filterForm.allowEditPrice">
                <el-input v-model="scope.row.price" size="small" />
              </span>
              <span v-else>{{ scope.row.price }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="receiver" label="领用人" width="100" />
          <el-table-column prop="outboundOperator" label="出库人" width="100" />
          <el-table-column prop="receiveDate" label="领用日期" width="120" />
          <el-table-column prop="returnStatus" label="退库" width="80">
            <template #default="scope">
              <el-tag v-if="scope.row.returnStatus" type="danger" size="small">退库</el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="returnQty" label="退库数量" width="100" />
          <el-table-column prop="returnOperator" label="退库人" width="100" />
          <el-table-column prop="returnDate" label="退库日期" width="120" />
        </el-table>

        <div class="pagination-container">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            layout="total, sizes, prev, pager, next, jumper"
            :total="total"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search, Download } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productAvailableStock } from '@/api/stock'
import dayjs from 'dayjs'

// 查询表单
const queryForm = reactive({
  startDate: '',
  endDate: '',
  queryType: 'product',
  customer: '深圳鑫振华',
  printTemplate1: '1',
  printTemplate2: '1'
})

// 快捷筛选表单
const filterForm = reactive({
  productType: '',
  spec: '',
  materialName: '',
  customerCode: '',
  allowEditPrice: false
})

// 分页
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)

// 表格数据
const tableData = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productAvailableStock({
      product_type: filterForm.productType,
      specification: filterForm.spec,
      material_name: filterForm.materialName
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        productionOrderNo: item.production_no || '',
        inboundOrderNo: item.stock_in_no || '',
        materialCode: item.material_code || '',
        materialName: item.material_name || '',
        productType: item.product_type || '',
        spec: item.specification || '',
        unit: item.unit || 'PCS',
        inboundQty: item.stock_in_quantity || 0,
        outboundQty: item.out_quantity || 0, // 可能接口里没有直接的出库数量，视具体数据结构而定
        balanceQty: item.stock_quantity || 0, // 当前可用库存
        customer: item.customer_code || '',
        price: '0.00', // 接口中可能没有
        receiver: '',
        outboundOperator: '',
        receiveDate: item.stock_in_date ? dayjs(item.stock_in_date).format('YYYY/MM/DD') : '',
        returnStatus: false,
        returnQty: 0,
        returnOperator: '',
        returnDate: ''
      }))
      total.value = tableData.value.length
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  // 初始化日期
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
  queryForm.startDate = firstDay.toISOString()
  queryForm.endDate = lastDay.toISOString()
  
  fetchList()
})

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleFilterType = (type: string) => {
  ElMessage.success(`已筛选${type === 'in' ? '入库' : '出库'}记录`)
}

const handlePrint = (type: string) => {
  ElMessage.success(`正在打印${type === 'statement' ? '对账单' : '查询结果'}...`)
}

const handleExport = () => {
  ElMessage.success('正在导出Excel...')
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}
</script>

<style scoped>
.product-query-container {
  padding: 20px;
}
.query-area {
  margin-bottom: 20px;
  padding-bottom: 20px;
  border-bottom: 1px solid #ebeef5;
}
.filter-area {
  margin-bottom: 20px;
  background-color: #f8f9fa;
  padding: 15px;
  border-radius: 4px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
:deep(.el-form-item) {
  margin-bottom: 0;
  width: 100%;
}
:deep(.el-form-item__content) {
  width: 100%;
}
/* Ensure form labels have consistent width */
:deep(.el-form-item__label) {
  width: 80px;
  justify-content: flex-end;
}
.el-row {
  margin-bottom: 15px;
  align-items: center;
}
.el-row:last-child {
  margin-bottom: 0;
}
.demo-form-inline .el-button {
  margin-left: 10px;
}
</style>
