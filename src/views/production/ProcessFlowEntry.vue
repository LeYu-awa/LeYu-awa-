<template>
  <div class="process-flow-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <span class="title">生产工艺流程录入</span>
            <el-tag type="info" class="ml-10">建立生产工艺流程录入端，方便后续调用</el-tag>
          </div>
          <div class="header-actions">
            <el-button type="success" plain @click="handleExport">
              <el-icon><Download /></el-icon> 导出
            </el-button>
            <el-button type="primary" @click="handleAdd">
              <el-icon><Plus /></el-icon> 新增工艺流程
            </el-button>
          </div>
        </div>
      </template>

      <!-- 查询条件区 -->
      <div class="query-area">
        <el-form :inline="true" :model="queryForm" class="demo-form-inline">
          <el-form-item label="工艺编号">
            <el-input v-model="queryForm.processCode" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="我司物料编码">
            <el-input v-model="queryForm.materialCode" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="产品类型">
            <el-input v-model="queryForm.productType" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="客户">
            <el-input v-model="queryForm.customer" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item label="规格">
            <el-input v-model="queryForm.spec" placeholder="请输入" clearable />
          </el-form-item>
          <el-form-item>
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
          </el-form-item>
        </el-form>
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
        <el-table-column prop="processCode" label="工艺编号" width="120" fixed />
        <el-table-column prop="materialCode" label="我司物料编码" width="150" />
        <el-table-column prop="productType" label="产品类型" width="150" />
        <el-table-column prop="customer" label="客户" width="100" />
        <el-table-column prop="customerMaterialNo" label="客户物料号" width="150" />
        <el-table-column prop="spec" label="规格" width="150" />
        <el-table-column prop="supplier" label="供应商" width="100" />
        <el-table-column prop="incomingSize" label="来料尺寸" width="100" />
        <el-table-column prop="cutting" label="开料" width="100" />
        <el-table-column prop="cuttingTolerance" label="开料公差" width="100" />
        <el-table-column prop="shaping" label="整形" width="100" />
        <el-table-column prop="shapingTolerance" label="整形公差" width="100" />
        <el-table-column prop="rounding" label="滚圆" width="100" />
        <el-table-column prop="roundingTolerance" label="滚圆公差" width="100" />
        <el-table-column prop="carving" label="精雕" width="100" />
        <el-table-column prop="carvingTolerance" label="精雕公差" width="100" />
        <el-table-column prop="wireCuttingSpec" label="线切割(投入)规格" width="150" />
        <el-table-column prop="grindingSpec" label="研磨规格" width="120" />
        <el-table-column prop="grindingThickness" label="研磨中心厚度" width="120" />
        <el-table-column prop="grindingTolerance" label="研磨公差" width="100" />
        <el-table-column prop="roughPolishingSpec" label="粗抛规格" width="120" />
        <el-table-column prop="polishingThickness" label="抛光中心厚度" width="120" />
        <el-table-column prop="roughPolishingTolerance" label="粗抛公差" width="100" />
        <el-table-column prop="finePolishingSpec" label="精抛规格" width="120" />
        <el-table-column prop="finePolishingThickness" label="精抛中心厚度" width="120" />
        <el-table-column prop="finePolishingTolerance" label="精抛公差" width="100" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination-container">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          :total="total"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="900px"
      top="5vh"
    >
      <el-form :model="form" label-width="140px" class="dialog-form">
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="工艺编号">
              <el-input v-model="form.processCode" placeholder="如 GBFS85012" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="我司物料编码">
              <el-input v-model="form.materialCode" placeholder="如 XTBF33SHGS025" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="产品类型">
              <el-input v-model="form.productType" placeholder="如 BF33双抛光片" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="客户">
              <el-input v-model="form.customer" placeholder="如 ZXKH" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="客户物料号">
              <el-input v-model="form.customerMaterialNo" placeholder="如 01.01.121.255" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="规格">
              <el-input v-model="form.spec" placeholder="如 85*85*0.12" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="供应商">
              <el-input v-model="form.supplier" placeholder="如 SHGS" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="来料尺寸">
              <el-input v-model="form.incomingSize" />
            </el-form-item>
          </el-col>
        </el-row>

        <el-divider content-position="left">工序信息</el-divider>

        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="开料">
              <el-input v-model="form.cutting" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="开料公差">
              <el-input v-model="form.cuttingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="整形">
              <el-input v-model="form.shaping" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="整形公差">
              <el-input v-model="form.shapingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="滚圆">
              <el-input v-model="form.rounding" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="滚圆公差">
              <el-input v-model="form.roundingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="精雕">
              <el-input v-model="form.carving" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="精雕公差">
              <el-input v-model="form.carvingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="线切割(投入)规格">
              <el-input v-model="form.wireCuttingSpec" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="研磨规格">
              <el-input v-model="form.grindingSpec" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="研磨中心厚度">
              <el-input v-model="form.grindingThickness" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="研磨公差">
              <el-input v-model="form.grindingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="粗抛规格">
              <el-input v-model="form.roughPolishingSpec" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="抛光中心厚度">
              <el-input v-model="form.polishingThickness" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="粗抛公差">
              <el-input v-model="form.roughPolishingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="精抛规格">
              <el-input v-model="form.finePolishingSpec" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="精抛中心厚度">
              <el-input v-model="form.finePolishingThickness" />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="精抛公差">
              <el-input v-model="form.finePolishingTolerance" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSave">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { Plus, Search, Download } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'

// 查询表单
const queryForm = reactive({
  processCode: '',
  materialCode: '',
  productType: '',
  customer: '',
  spec: ''
})

// 分页
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(10)

// 表格数据
const tableData = ref([
  {
    processCode: 'GBFS85012',
    materialCode: 'XTBF33SHGS025',
    productType: 'BF33双抛光片',
    customer: 'ZXKH',
    customerMaterialNo: '01.01.121.255',
    spec: '85*85*0.12',
    supplier: 'SHGS',
    incomingSize: '',
    cutting: '',
    cuttingTolerance: '',
    shaping: '',
    shapingTolerance: '',
    rounding: '',
    roundingTolerance: '',
    carving: '',
    carvingTolerance: '',
    wireCuttingSpec: '',
    grindingSpec: '85*85*0.25',
    grindingThickness: '0.140',
    grindingTolerance: '+0.005',
    roughPolishingSpec: '85*85*0.12',
    polishingThickness: '0.120',
    roughPolishingTolerance: '±0.008',
    finePolishingSpec: '',
    finePolishingThickness: '',
    finePolishingTolerance: ''
  }
])

// 弹窗相关
const dialogVisible = ref(false)
const dialogTitle = ref('新增工艺流程')
const form = reactive({
  processCode: '',
  materialCode: '',
  productType: '',
  customer: '',
  customerMaterialNo: '',
  spec: '',
  supplier: '',
  incomingSize: '',
  cutting: '',
  cuttingTolerance: '',
  shaping: '',
  shapingTolerance: '',
  rounding: '',
  roundingTolerance: '',
  carving: '',
  carvingTolerance: '',
  wireCuttingSpec: '',
  grindingSpec: '',
  grindingThickness: '',
  grindingTolerance: '',
  roughPolishingSpec: '',
  polishingThickness: '',
  roughPolishingTolerance: '',
  finePolishingSpec: '',
  finePolishingThickness: '',
  finePolishingTolerance: ''
})

const handleSearch = () => {
  ElMessage.success('查询成功')
}

const handleAdd = () => {
  dialogTitle.value = '新增工艺流程'
  Object.keys(form).forEach(key => form[key as keyof typeof form] = '')
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogTitle.value = '编辑工艺流程'
  Object.assign(form, row)
  dialogVisible.value = true
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm('确认删除该工艺流程吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(() => {
    ElMessage.success('删除成功')
  })
}

const handleSave = () => {
  ElMessage.success('保存成功')
  dialogVisible.value = false
}

const handleExport = () => {
  ElMessage.success('正在导出Excel...')
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}
</script>

<style scoped>
.process-flow-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-left {
  display: flex;
  align-items: center;
}
.title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}
.ml-10 {
  margin-left: 10px;
}
.query-area {
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
:deep(.dialog-form .el-form-item) {
  margin-bottom: 18px;
}
</style>
