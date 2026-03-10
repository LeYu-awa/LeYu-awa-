<template>
  <div class="material-out-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>材料领用</span>
        </div>
      </template>

      <!-- 查询区域 -->
      <div class="search-area">
        <el-form :inline="true" :model="searchForm" class="demo-form-inline">
          <el-form-item label="材料名称">
            <el-input v-model="searchForm.materialName" placeholder="请输入材料名称" clearable />
          </el-form-item>
          <el-form-item label="材料类型">
            <el-input v-model="searchForm.materialType" placeholder="请输入材料类型" clearable />
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="searchForm.spec" placeholder="请输入规格" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 原材料领用记录 -->
      <div class="section-title">原材料领用记录</div>
      <el-table 
        :data="rawMaterialData" 
        border 
        stripe 
        style="width: 100%; margin-bottom: 20px;"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="inboundDate" label="入库日期" width="120" />
        <el-table-column prop="inboundNo" label="入库单号" width="150" />
        <el-table-column prop="materialCode" label="物料编码" width="150" />
        <el-table-column prop="materialType" label="材料类型" width="100" />
        <el-table-column prop="productType" label="产品类型" width="100" />
        <el-table-column prop="materialName" label="材料名称" width="120" />
        <el-table-column prop="spec" label="规格(mm)" width="150" />
        <el-table-column prop="unit" label="单位" width="60" />
        <el-table-column prop="stockQty" label="库存数量" width="100" />
        <el-table-column label="操作" width="150">
           <template #default>
             <el-button type="primary" link size="small">领用</el-button>
             <el-button type="danger" link size="small">退库</el-button>
           </template>
        </el-table-column>
        <el-table-column prop="outboundQty" label="领用数量(PCS)" width="120" />
        <el-table-column prop="receiver" label="领用人" width="100" />
        <el-table-column prop="operator" label="出库人" width="100" />
        <el-table-column prop="outboundDate" label="领用日期" width="120" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnOperator" label="退库人" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="120" />
      </el-table>

      <!-- 主辅材料领用列表 -->
      <div class="section-title">主辅材料领用列表</div>
      <el-table 
        :data="auxMaterialData" 
        border 
        stripe 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="materialName" label="材料名称" width="150" />
        <el-table-column prop="materialType" label="材料类型" width="120" />
        <el-table-column prop="spec" label="规格(mm)" width="150" />
        <el-table-column prop="unit" label="单位" width="60" />
        <el-table-column prop="stockQty" label="库存数量" width="100" />
        <el-table-column label="操作" width="150">
           <template #default>
             <el-button type="primary" link size="small">领用</el-button>
             <el-button type="danger" link size="small">退库</el-button>
           </template>
        </el-table-column>
        <el-table-column prop="outboundQty" label="领用数量(PCS)" width="120" />
        <el-table-column prop="receiver" label="领用人" width="100" />
        <el-table-column prop="operator" label="出库人" width="100" />
        <el-table-column prop="outboundDate" label="领用日期" width="120" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnOperator" label="退库人" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="120" />
      </el-table>

    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Search } from '@element-plus/icons-vue'

const searchForm = reactive({
  materialName: '',
  materialType: '',
  spec: ''
})

const rawMaterialData = ref([
  {
    inboundDate: '2026/3/6',
    inboundNo: 'RK22060306001',
    materialCode: 'G01.BF33.280.254',
    materialType: '原材料',
    productType: '块料',
    materialName: '高硼硅BF33',
    spec: '280*280*25.4mm',
    unit: '块',
    stockQty: 8,
    outboundQty: 6,
    receiver: '曾凡林',
    operator: '詹越',
    outboundDate: '2026/3/6',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    inboundDate: '2026/3/6',
    inboundNo: 'RK22060306002',
    materialCode: 'G01.BF33.280.254',
    materialType: '原材料',
    productType: '块料',
    materialName: '高硼硅BF34',
    spec: '280*280*25.5mm',
    unit: '块',
    stockQty: 2,
    outboundQty: 2,
    receiver: '曾凡林',
    operator: '詹越',
    outboundDate: '2026/3/6',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    inboundDate: '2026/3/6',
    inboundNo: 'RK22060306003',
    materialCode: 'X02.BF33.085.025',
    materialType: '原材料',
    productType: '切割片',
    materialName: '高硼硅BF33',
    spec: '85*85*0.25mm',
    unit: '片',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    inboundDate: '2026/3/6',
    inboundNo: 'RK22060306004',
    materialCode: 'X03.BF33.085.018',
    materialType: '原材料',
    productType: '研磨片',
    materialName: '高硼硅BF33',
    spec: '85*85*0.18mm',
    unit: '片',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    inboundDate: '2026/3/6',
    inboundNo: 'RK22060306005',
    materialCode: 'J01.JGS2.085.200',
    materialType: '原材料',
    productType: '块料',
    materialName: '石英JGS2',
    spec: '85*85*2.0mm',
    unit: '片',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  }
])

const auxMaterialData = ref([
  {
    materialName: '20.11.4000',
    materialType: '主辅材料',
    spec: '',
    unit: '',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    materialName: '20.11.3000',
    materialType: '主辅材料',
    spec: '',
    unit: '',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    materialName: '20.11.2500',
    materialType: '主辅材料',
    spec: '',
    unit: '',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    materialName: '30.12.1000',
    materialType: '主辅材料',
    spec: '',
    unit: '',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  },
  {
    materialName: '40.13.0500',
    materialType: '主辅材料',
    spec: '',
    unit: '',
    stockQty: '',
    outboundQty: '',
    receiver: '',
    operator: '',
    outboundDate: '',
    returnQty: '',
    returnOperator: '',
    returnDate: ''
  }
])

const handleSearch = () => {
  console.log('Search with:', searchForm)
}
</script>

<style scoped>
.material-out-container {
  padding: 20px;
}
.search-area {
  margin-bottom: 20px;
}
.section-title {
  font-size: 16px;
  font-weight: bold;
  margin: 20px 0 10px;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
}
</style>
