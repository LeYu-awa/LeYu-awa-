<template>
  <div class="material-stock-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>材料库存量</span>
        </div>
      </template>
      
      <!-- 表格区域 -->
      <el-table 
        :data="tableData" 
        border 
        stripe 
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <el-table-column prop="manufacturer" label="厂家" width="120" />
        <el-table-column prop="supplierCode" label="供应商编码" width="100" />
        <el-table-column prop="materialCode" label="物料编码" width="180" />
        <el-table-column prop="materialType1" label="材料类型" width="100" />
        <el-table-column prop="productName" label="产品名称" width="100" />
        <el-table-column prop="materialType2" label="材料明细" width="120" />
        <el-table-column prop="spec" label="规格(mm)" width="150" />
        <el-table-column prop="unit" label="单位" width="60" />
        <el-table-column prop="minStock" label="最低库存量" width="100" />
        <el-table-column prop="price" label="单价" width="80">
          <template #default="scope">
            {{ scope.row.price ? scope.row.price + '元' : '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" />
      </el-table>

      <!-- 底部说明 -->
      <div class="footer-tip">
        <el-alert
          title="物料编码解析规则示例"
          type="info"
          :closable="false"
          show-icon
        >
          <template #default>
            <p>
              以 <strong>G01.BF33.280.254</strong> 为例：
              <span class="tip-item">供应商编码: G01</span>
              <span class="tip-item">材料牌号: BF33</span>
              <span class="tip-item">材料长/宽: 280</span>
              <span class="tip-item">材料厚度: 254</span>
            </p>
          </template>
        </el-alert>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { materialStockList } from '@/api/material'
import { ElMessage } from 'element-plus'

const tableData = ref<any[]>([])
const loading = ref(false)

const fetchList = async () => {
  loading.value = true
  try {
    const res = await materialStockList()
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        manufacturer: item.manufacturer || '',
        supplierCode: item.supplier_code || '',
        materialCode: item.material_code || '',
        materialType1: item.material_type1 || '',
        productName: item.product_name || '',
        materialType2: item.material_type2 || '',
        spec: item.spec || '',
        unit: item.unit || '',
        minStock: item.min_stock || 0,
        price: item.price || null,
        remark: item.remark || ''
      }))
    } else {
      ElMessage.error(res.message || '获取库存量失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取库存量报错')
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
.tip-item {
  margin-right: 20px;
  font-weight: bold;
}
</style>
