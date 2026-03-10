<template>
  <div class="material-in-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>材料入库</span>
        </div>
      </template>
      
      <!-- 搜索栏 -->
      <div class="search-area">
        <el-input
          v-model="searchQuery"
          placeholder="请输入物料编码或厂家查询"
          class="search-input"
          clearable
        >
          <template #append>
            <el-button>
              <el-icon><Search /></el-icon>
            </el-button>
          </template>
        </el-input>
      </div>

      <!-- 表格区域 -->
      <el-table 
        :data="tableData" 
        border 
        stripe 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column label="编码选择" width="120" fixed>
          <template #default="scope">
             <el-select v-model="scope.row.codeSelection" placeholder="请选择" size="small">
                <el-option label="编码1" value="1" />
                <el-option label="编码2" value="2" />
             </el-select>
          </template>
        </el-table-column>
        <el-table-column prop="materialCategory" label="主辅材料" width="100" />
        <el-table-column prop="spec" label="料规格(mm)" width="150" />
        <el-table-column prop="unit" label="单位" width="60" />
        <el-table-column prop="inboundQty" label="入库数量(PCS)" width="120" />
        <el-table-column prop="receivedQty" label="来料数量" width="100" />
        <el-table-column prop="price" label="单价" width="80" />
        <el-table-column prop="refOrderNo" label="引用单号" width="150" />
        <el-table-column prop="location" label="仓库位置" width="100" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="160">
          <template #default="scope">
            <el-date-picker
              v-model="scope.row.returnDate"
              type="date"
              placeholder="选择日期"
              value-format="YYYY-MM-DD"
              style="width: 100%"
            />
          </template>
        </el-table-column>
        <el-table-column prop="description" label="说明" width="150">
          <template #default="scope">
            <el-input v-model="scope.row.description" placeholder="请输入说明" />
          </template>
        </el-table-column>
        <el-table-column prop="sourceType" label="自制/外购/外协" width="150">
           <template #default="scope">
             <el-select v-model="scope.row.sourceType" placeholder="请选择" size="small">
               <el-option label="自制" value="自制" />
               <el-option label="外购" value="外购" />
               <el-option label="外协" value="外协" />
             </el-select>
           </template>
        </el-table-column>
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="operator" label="入库人" width="100" />
        <el-table-column prop="manufacturer" label="厂家" width="120" />
        <el-table-column prop="supplierCode" label="供应商编码" width="100" />
        <el-table-column prop="materialCode" label="物料编码" width="180" />
        <el-table-column prop="materialType1" label="材料类型" width="100" />
        <el-table-column prop="productName" label="产品名称" width="100" />
        <el-table-column prop="materialType2" label="材料类型" width="120" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Search } from '@element-plus/icons-vue'

const searchQuery = ref('')

const tableData = ref([
  {
    codeSelection: '',
    materialCategory: '原材料',
    spec: '280*280*25.4mm',
    unit: '块',
    inboundQty: 10,
    receivedQty: 12,
    price: 180,
    refOrderNo: 'RKZ2060306001',
    location: 'A-017',
    returnQty: 2,
    returnDate: '2026-03-06',
    description: '破损',
    sourceType: '自制',
    date: '2026/3/6',
    operator: '曾凡林',
    manufacturer: '上海高施',
    supplierCode: 'G01',
    materialCode: 'X02.BF33.280.254',
    materialType1: '原材料',
    productName: '切割片',
    materialType2: '高硼硅BF33'
  },
  {
    codeSelection: '',
    materialCategory: '原材料',
    spec: '85*85*0.18mm',
    unit: '片',
    inboundQty: 1200,
    receivedQty: 1200,
    price: '',
    refOrderNo: 'RKZ2060306002',
    location: 'A-018',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '自制',
    date: '2026/3/6',
    operator: '曾凡林',
    manufacturer: '常州协佳',
    supplierCode: 'X02',
    materialCode: 'X03.BF33.085.018',
    materialType1: '原材料',
    productName: '研磨片',
    materialType2: '高硼硅BF33'
  },
  {
    codeSelection: '',
    materialCategory: '原材料',
    spec: '85*85*0.18mm',
    unit: '片',
    inboundQty: 1200,
    receivedQty: 1200,
    price: '',
    refOrderNo: 'RKZ2060306003',
    location: 'A-019',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '自制',
    date: '2026/3/6',
    operator: '曾凡林',
    manufacturer: '常州协佳',
    supplierCode: 'X02',
    materialCode: 'X03.BF33.085.018',
    materialType1: '原材料',
    productName: '研磨片',
    materialType2: '高硼硅BF33'
  },
  {
    codeSelection: '',
    materialCategory: '原材料',
    spec: '85*85*2.0mm',
    unit: '片',
    inboundQty: 2500,
    receivedQty: 3000,
    price: '',
    refOrderNo: 'RKZ2060306004',
    location: 'A-020',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '自制',
    date: '2026/3/6',
    operator: '曾凡林',
    manufacturer: '东海巨辉',
    supplierCode: 'J01',
    materialCode: 'J05.S2.085.200',
    materialType1: '原材料',
    productName: '石英JGS2',
    materialType2: ''
  },
  {
    codeSelection: '',
    materialCategory: '主辅材料',
    spec: '',
    unit: '',
    inboundQty: '',
    receivedQty: '',
    price: '',
    refOrderNo: '',
    location: '',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '',
    date: '',
    operator: '曾凡林',
    manufacturer: '常州嘉蓝',
    supplierCode: 'L20',
    materialCode: '20.11.4000',
    materialType1: '主辅材料',
    productName: '',
    materialType2: ''
  },
  {
    codeSelection: '',
    materialCategory: '主辅材料',
    spec: '',
    unit: '',
    inboundQty: '',
    receivedQty: '',
    price: '',
    refOrderNo: '',
    location: '',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '',
    date: '',
    operator: '曾凡林',
    manufacturer: '常州嘉蓝',
    supplierCode: 'L20.',
    materialCode: '20.11.3000',
    materialType1: '主辅材料',
    productName: '',
    materialType2: ''
  },
  {
    codeSelection: '',
    materialCategory: '主辅材料',
    spec: '',
    unit: '',
    inboundQty: '',
    receivedQty: '',
    price: '',
    refOrderNo: '',
    location: '',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '',
    date: '',
    operator: '曾凡林',
    manufacturer: '常州喜蓝',
    supplierCode: 'L20',
    materialCode: '20.11.2500',
    materialType1: '主辅材料',
    productName: '',
    materialType2: ''
  },
  {
    codeSelection: '',
    materialCategory: '主辅材料',
    spec: '',
    unit: '',
    inboundQty: '',
    receivedQty: '',
    price: '',
    refOrderNo: '',
    location: '',
    returnQty: '',
    returnDate: '',
    description: '',
    sourceType: '',
    date: '',
    operator: '曾凡林',
    manufacturer: '山东麦丰',
    supplierCode: 'M30',
    materialCode: '30.12.1000',
    materialType1: '主辅材料',
    productName: '',
    materialType2: ''
  },
  {
    codeSelection: '',
    materialCategory: '主辅材料',
    spec: '',
    unit: '',
    inboundQty: '',
    receivedQty: '',
    price: '',
    refOrderNo: '',
    location: '',
    returnQty: '',
    returnDate: '',
    description: '消耗品',
    sourceType: '',
    date: '',
    operator: '曾凡林',
    manufacturer: '山东小麦丰',
    supplierCode: 'M30',
    materialCode: '40.13.0500',
    materialType1: '主辅材料',
    productName: '',
    materialType2: ''
  }
])
</script>

<style scoped>
.material-in-container {
  padding: 20px;
}
.search-area {
  margin-bottom: 20px;
  width: 300px;
}
</style>
