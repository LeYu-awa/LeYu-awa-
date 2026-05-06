<template>
  <div class="material-out-container">
    <el-card>
      <div class="page-title">材料领用</div>

      <div class="search-area">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="材料名称">
            <el-input v-model="searchForm.materialName" placeholder="请输入材料名称" clearable />
          </el-form-item>
          <el-form-item label="材料类型">
            <el-select v-model="searchForm.materialType" placeholder="请选择" clearable style="width: 140px">
              <el-option label="原材料" value="raw_material" />
              <el-option label="主辅材料" value="main_aux_material" />
            </el-select>
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="searchForm.spec" placeholder="请输入规格" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon>
              查询
            </el-button>
          </el-form-item>
        </el-form>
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
        <el-table-column prop="sourceInboundDate" label="来源入库日期" width="120" />
        <el-table-column prop="sourceInboundNo" label="来源入库单号" width="160" />
        <el-table-column prop="outboundNo" label="出库单号" width="160" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="beforeStockQty" label="出库前库存" width="110" />
        <el-table-column prop="stockQty" label="当前库存" width="100" />
        <el-table-column prop="outboundQty" label="领用数量" width="100" />
        <el-table-column prop="receiverName" label="领用人" width="100" />
        <el-table-column prop="receiverDepartment" label="领用部门" width="120" />
        <el-table-column prop="outboundBy" label="出库人" width="100" />
        <el-table-column prop="outboundDate" label="领用日期" width="120" />
        <el-table-column prop="returnQty" label="退库数量" width="100" />
        <el-table-column prop="returnBy" label="退库人" width="100" />
        <el-table-column prop="returnDate" label="退库日期" width="120" />
        <el-table-column prop="remark" label="备注" min-width="140" />
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

import { materialOutList } from '@/api/material'

const searchForm = reactive({
  materialName: '',
  materialType: '',
  spec: ''
})

const tableData = ref<any[]>([])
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
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取领用列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取领用列表报错')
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
.material-out-container {
  padding: 20px;
}

.search-area {
  margin-bottom: 20px;
}
</style>
