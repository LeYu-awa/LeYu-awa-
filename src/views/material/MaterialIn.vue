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
import { ref, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { materialInList } from '@/api/material'
import { ElMessage } from 'element-plus'
import dayjs from 'dayjs'

const searchKeyword = ref('')
const tableData = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialInList({
      materialCode: searchKeyword.value
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        codeSelection: '',
        materialCategory: item.materialCategory || item.material_category || '',
        spec: item.spec || '',
        unit: item.unit || '',
        inboundQty: item.inboundQty || item.inbound_qty || '',
        receivedQty: item.receivedQty || item.received_qty || '',
        price: item.price || '',
        refOrderNo: item.refOrderNo || item.ref_order_no || '',
        location: item.location || '',
        returnQty: item.returnQty || item.return_qty || '',
        returnDate: item.returnDate || item.return_date || '',
        description: item.description || '',
        sourceType: item.sourceType || item.source_type || '',
        date: item.date ? dayjs(item.date).format('YYYY/MM/DD') : '',
        operator: item.operator || '',
        manufacturer: item.manufacturer || '',
        supplierCode: item.supplierCode || item.supplier_code || '',
        materialCode: item.materialCode || item.material_code || '',
        materialType1: item.materialType1 || item.material_type1 || '',
        productName: item.productName || item.product_name || '',
        materialType2: item.materialType2 || item.material_type2 || ''
      }))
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
.material-in-container {
  padding: 20px;
}
.search-area {
  margin-bottom: 20px;
  width: 300px;
}
</style>
