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
              <el-form-item label="按">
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
                <el-icon><Download /></el-icon> EXCLS，导出
              </el-button>
            </el-col>
          </el-row>

          <!-- 第三行 -->
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="按客户">
                <el-select v-model="queryForm.customer" placeholder="请选择客户" style="width: 100%">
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
const total = ref(2)

// 表格数据
const tableData = ref([
  {
    productionOrderNo: 'P0260306001',
    inboundOrderNo: 'RKZ20260306001',
    materialCode: 'G01.BF33.085.S018',
    materialName: '肖特BF33',
    productType: '85*85*0.18', // 注意：示例中产品类型列填的是规格，这里按示例
    spec: '片', // 示例中规格列填的是单位
    unit: '550', // 示例中单位列填的是库存数量
    inboundQty: 50,
    outboundQty: 500,
    balanceQty: 0,
    customer: '深圳鑫振华',
    price: '引用价格',
    receiver: '曾凡林',
    outboundOperator: '詹越',
    receiveDate: '2026/3/6',
    returnStatus: true,
    returnQty: 2,
    returnOperator: '詹越',
    returnDate: '2026/3/6'
  },
  {
    productionOrderNo: 'P0260306002',
    inboundOrderNo: 'RKZ20260306002',
    materialCode: 'G01.BF33.085.D040',
    materialName: '肖特BF33',
    productType: '85*85*0.4005',
    spec: '片',
    unit: '1200',
    inboundQty: 1000,
    outboundQty: 200,
    balanceQty: 800,
    customer: '曾凡林', // 示例数据这里的客户列填的是人名，可能列错位，暂按示例
    price: '引用价格',
    receiver: '詹越',
    outboundOperator: '2026/3/6', // 示例错位
    receiveDate: '退库',
    returnStatus: true,
    returnQty: 2,
    returnOperator: '詹越',
    returnDate: '2026/3/6'
  }
])

// 修正数据映射 (根据列名重新调整，使其更合理)
const fixedTableData = ref([
  {
    productionOrderNo: 'P0260306001',
    inboundOrderNo: 'RKZ20260306001',
    materialCode: 'G01.BF33.085.S018',
    materialName: '肖特BF33',
    productType: '单抛片',
    spec: '85*85*0.18',
    unit: '片',
    inboundQty: 550,
    outboundQty: 50,
    balanceQty: 500,
    customer: '深圳鑫振华',
    price: '引用价格',
    receiver: '曾凡林',
    outboundOperator: '詹越',
    receiveDate: '2026/3/6',
    returnStatus: true,
    returnQty: 2,
    returnOperator: '詹越',
    returnDate: '2026/3/6'
  },
  {
    productionOrderNo: 'P0260306002',
    inboundOrderNo: 'RKZ20260306002',
    materialCode: 'G01.BF33.085.D040',
    materialName: '肖特BF33',
    productType: '双抛片',
    spec: '85*85*0.4005',
    unit: '片',
    inboundQty: 1200,
    outboundQty: 1000,
    balanceQty: 200,
    customer: '深圳鑫振华',
    price: '引用价格',
    receiver: '曾凡林',
    outboundOperator: '詹越',
    receiveDate: '2026/3/6',
    returnStatus: true,
    returnQty: 2,
    returnOperator: '詹越',
    returnDate: '2026/3/6'
  }
])

onMounted(() => {
  // 初始化日期
  const now = new Date()
  const firstDay = new Date(now.getFullYear(), now.getMonth(), 1)
  const lastDay = new Date(now.getFullYear(), now.getMonth() + 1, 0)
  
  queryForm.startDate = firstDay.toISOString()
  queryForm.endDate = lastDay.toISOString()
  
  // 使用修正后的数据
  tableData.value = fixedTableData.value
})

const handleSearch = () => {
  ElMessage.success('查询成功')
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
  background-color: #f5f7fa;
  padding: 15px;
  border-radius: 4px;
  margin-bottom: 20px;
}
.filter-area {
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
:deep(.el-form-item) {
  margin-bottom: 0;
  margin-right: 10px;
}
.el-row {
  margin-bottom: 15px;
}
.el-row:last-child {
  margin-bottom: 0;
}
</style>
