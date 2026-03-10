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
import { ref } from 'vue'

const tableData = ref([
  { 
    manufacturer: "上海高施", 
    supplierCode: "G01", 
    materialCode: "G01.BF33.280.254", 
    materialType1: "原材料", 
    productName: "块料", 
    materialType2: "高硼硅BF33", 
    spec: "280*280*25.4mm", 
    unit: "块", 
    minStock: 10, 
    price: 180, 
    remark: "" 
  },
  { 
    manufacturer: "常州协佳", 
    supplierCode: "X02", 
    materialCode: "X02.BF33.085.025", 
    materialType1: "原材料", 
    productName: "切割片", 
    materialType2: "高硼硅BF33", 
    spec: "85*85*0.25mm", 
    unit: "片", 
    minStock: 1200, 
    price: 1.3, 
    remark: "" 
  },
  { 
    manufacturer: "常州协佳", 
    supplierCode: "X02", 
    materialCode: "X03.BF33.085.018", 
    materialType1: "原材料", 
    productName: "研磨片", 
    materialType2: "高硼硅BF33", 
    spec: "85*85*0.18mm", 
    unit: "片", 
    minStock: 1200, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "东海巨辉", 
    supplierCode: "J01", 
    materialCode: "J01.JGS2.085.200", 
    materialType1: "原材料", 
    productName: "块料", 
    materialType2: "石英JGS2", 
    spec: "85*85*2.0mm", 
    unit: "片", 
    minStock: 1000, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "常州嘉蓝", 
    supplierCode: "L20", 
    materialCode: "L20.4000.35", 
    materialType1: "主辅材料", 
    productName: "磨料", 
    materialType2: "绿碳化硅", 
    spec: "GC4000", 
    unit: "kg", 
    minStock: 40, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "常州嘉蓝", 
    supplierCode: "L20", 
    materialCode: "L20.3000.50", 
    materialType1: "主辅材料", 
    productName: "磨料", 
    materialType2: "绿碳化硅", 
    spec: "GC3000", 
    unit: "kg", 
    minStock: 40, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "常州嘉蓝", 
    supplierCode: "L20", 
    materialCode: "L20.2500.60", 
    materialType1: "主辅材料", 
    productName: "磨料", 
    materialType2: "绿碳化硅", 
    spec: "GC2500", 
    unit: "kg", 
    minStock: 40, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "山东麦丰", 
    supplierCode: "M30", 
    materialCode: "M30.15000", 
    materialType1: "主辅材料", 
    productName: "磨料", 
    materialType2: "氧化铈抛光粉", 
    spec: "D50:1.0", 
    unit: "kg", 
    minStock: 40, 
    price: null, 
    remark: "" 
  },
  { 
    manufacturer: "山东麦丰", 
    supplierCode: "M30", 
    materialCode: "M30.20000", 
    materialType1: "主辅材料", 
    productName: "磨料", 
    materialType2: "氧化铈抛光液", 
    spec: "D50:0.5", 
    unit: "kg", 
    minStock: 40, 
    price: null, 
    remark: "" 
  }
])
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
