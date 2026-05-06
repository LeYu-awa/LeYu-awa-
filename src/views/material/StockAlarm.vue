<template>
  <div class="stock-alarm-container">
    <el-card>
      <div class="page-title">最低库存报警表</div>

      <div class="header-tips">
        <el-alert
          title="当材料当前库存小于等于最低库存时自动出现在此处，入库补足后会自动恢复正常。"
          type="info"
          show-icon
          :closable="false"
        />
      </div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="date" label="日期" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="currentStock" label="结存数量" width="100" />
        <el-table-column prop="minStock" label="最低库存" width="100" />
        <el-table-column prop="alarm" label="报警" width="120">
          <template #default="{ row }">
            <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
            <el-tag v-else type="warning">{{ row.alarm }}</el-tag>
          </template>
        </el-table-column>
      </el-table>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

import { materialAlarmList } from '@/api/material'

const tableData = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialAlarmList()
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取报警列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取报警列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.stock-alarm-container {
  padding: 20px;
}

.header-tips {
  margin-bottom: 20px;
}
</style>
