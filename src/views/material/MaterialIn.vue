<template>
  <div class="material-in-container">
    <el-card>
      <div class="page-title">材料入库</div>

      <div class="search-area">
        <el-input
          v-model="searchKeyword"
          placeholder="请输入物料编码查询"
          clearable
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button @click="handleSearch">
              <el-icon><Search /></el-icon>
            </el-button>
          </template>
        </el-input>
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="inboundNo" label="入库单号" width="160" />
        <el-table-column prop="inboundTypeLabel" label="入库类别" width="110" />
        <el-table-column prop="inboundDate" label="入库日期" width="120" />
        <el-table-column prop="inboundBy" label="入库人" width="100" />
        <el-table-column prop="supplierName" label="厂家" width="140" />
        <el-table-column prop="supplierCode" label="供应商编码" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="inboundQty" label="入库数量" width="100" />
        <el-table-column prop="receivedQty" label="来料数量" width="100" />
        <el-table-column prop="unitPrice" label="单价" width="90" />
        <el-table-column prop="amount" label="金额" width="100" />
        <el-table-column prop="warehouseLocation" label="仓库位置" width="120" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="120" />
        <el-table-column prop="description" label="说明" min-width="140" />
        <el-table-column prop="remark" label="备注" min-width="140" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialInList } from '@/api/material'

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
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取入库列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取入库列表报错')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  fetchList()
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-in-container {
  padding: 20px;
}

.search-area {
  margin-bottom: 20px;
  width: 320px;
}
</style>
