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
import { ref, reactive, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { materialOutList } from '@/api/material'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

const searchForm = reactive({
  materialName: '',
  materialType: '',
  spec: ''
})

const rawMaterialData = ref<any[]>([])
const auxMaterialData = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialOutList({
      materialName: searchForm.materialName,
      materialType: searchForm.materialType,
      spec: searchForm.spec
    })
    if (res.code === 200) {
      const allData = (res.data || []).map((item: any) => ({
        inboundDate: item.inboundDate || item.inbound_date ? dayjs(item.inboundDate || item.inbound_date).format('YYYY/MM/DD') : '',
        inboundNo: item.inboundNo || item.inbound_no || '',
        materialCode: item.materialCode || item.material_code || '',
        materialType: item.materialType || item.material_type || '',
        productType: item.productType || item.product_type || '',
        materialName: item.materialName || item.material_name || '',
        spec: item.spec || '',
        unit: item.unit || '',
        stockQty: item.stockQty || item.stock_qty || '',
        outboundQty: item.outboundQty || item.outbound_qty || '',
        receiver: item.receiver || '',
        operator: item.operator || '',
        outboundDate: item.outboundDate || item.outbound_date ? dayjs(item.outboundDate || item.outbound_date).format('YYYY/MM/DD') : '',
        returnQty: item.returnQty || item.return_qty || '',
        returnOperator: item.returnOperator || item.return_operator || '',
        returnDate: item.returnDate || item.return_date ? dayjs(item.returnDate || item.return_date).format('YYYY/MM/DD') : ''
      }))

      // 根据材料类型拆分数据
      rawMaterialData.value = allData.filter((d: any) => d.materialType === '原材料')
      auxMaterialData.value = allData.filter((d: any) => d.materialType === '主辅材料')
    } else {
      ElMessage.error(res.message || '获取列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})

const handleSearch = () => {
  fetchList()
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
