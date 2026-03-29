<template>
  <div class="material-stock-container">
    <el-card>
      <div class="page-title">材料库存量</div>

      <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="supplierName" label="厂家" width="140" />
        <el-table-column prop="supplierCode" label="供应商编码" width="120" />
        <el-table-column prop="materialCode" label="物料编码" min-width="180" />
        <el-table-column prop="materialCategoryLabel" label="材料类型" width="110" />
        <el-table-column prop="productType" label="产品类型" width="110" />
        <el-table-column prop="materialName" label="材料名称" width="140" />
        <el-table-column prop="spec" label="规格(mm)" min-width="150" />
        <el-table-column prop="unit" label="单位" width="80" />
        <el-table-column prop="currentStock" label="当前库存" width="110" />
        <el-table-column prop="minStock" label="最低库存量" width="110" />
        <el-table-column prop="unitPrice" label="单价" width="100" />
        <el-table-column prop="alarm" label="预警状态" width="110">
          <template #default="{ row }">
            <el-tag v-if="row.warningStatus === 'out_of_stock'" type="danger">{{ row.alarm }}</el-tag>
            <el-tag v-else-if="row.warningStatus === 'low_stock'" type="warning">{{ row.alarm }}</el-tag>
            <el-tag v-else type="success">{{ row.alarm }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" />
      </el-table>

      <div class="footer-tip">
        <el-alert title="物料编码示例：G01.BF33.280.254" type="info" :closable="false" show-icon>
          <template #default>
            <p>
              可按“供应商编码.材料牌号.长度/宽度.厚度”维护编码，数据库中仍只保存完整物料编码。
            </p>
          </template>
        </el-alert>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'

import { materialStockList } from '@/api/material'

const loading = ref(false)
const tableData = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialStockList()
    if (res.code === 200) {
      tableData.value = res.data || []
    } else {
      ElMessage.error(res.message || '获取库存列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.material-stock-container {
  padding: 20px;
}

.footer-tip {
  margin-top: 20px;
}
</style>
