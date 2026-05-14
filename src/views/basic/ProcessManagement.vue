<template>
  <div class="process-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">工艺流程管理</div>
        <el-button type="primary" @click="handleAdd">新增工艺</el-button>
      </div>
      <div class="filter-bar">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="产品名称">
            <el-input v-model="searchForm.name" placeholder="请输入产品名称" />
          </el-form-item>
          <el-form-item label="产品类型">
            <el-select v-model="searchForm.productType" placeholder="全部类型" clearable>
              <el-option label="双抛片" value="double_polished" />
              <el-option label="单抛片" value="single_polished" />
              <el-option label="毛坯片" value="raw" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>
      <el-table :data="tableData" border style="width: 100%">
        <el-table-column prop="process_code" label="工艺编号" width="160" />
        <el-table-column prop="material_code" label="物料编码" width="140" />
        <el-table-column prop="product_name" label="产品名称" min-width="160" />
        <el-table-column prop="customer" label="客户" width="120" />
        <el-table-column prop="product_type" label="产品类型" width="120">
          <template #default="scope">
            <el-tag>{{ getProductTypeName(scope.row.product_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="specification" label="规格" width="120" />
        <el-table-column prop="supplier" label="供应商" width="120" />
        <el-table-column prop="roughness" label="粗糙度" width="120" />
        <el-table-column prop="glossiness" label="光洁度" width="120" />
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(scope.row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增工艺流程' : '编辑工艺流程'"
      width="82%"
      top="4vh"
    >
      <el-form ref="processFormRef" :model="processForm" :rules="rules" label-width="130px">
        <el-tabs v-model="activeTab">
          <el-tab-pane label="基础信息" name="basic">
            <el-row :gutter="18">
              <el-col :span="8"><el-form-item label="工艺编号" prop="process_code"><el-input v-model="processForm.process_code" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="物料编码"><el-input v-model="processForm.material_code" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="产品名称" prop="product_name"><el-input v-model="processForm.product_name" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="客户"><el-input v-model="processForm.customer" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="产品类型" prop="product_type"><el-select v-model="processForm.product_type" style="width: 100%"><el-option label="双抛片" value="double_polished" /><el-option label="单抛片" value="single_polished" /><el-option label="毛坯片" value="raw" /></el-select></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="规格"><el-input v-model="processForm.specification" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="供应商"><el-input v-model="processForm.supplier" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="来料尺寸"><el-input v-model="processForm.incoming_size" /></el-form-item></el-col>
              <el-col :span="24"><el-form-item label="备注"><el-input v-model="processForm.remark" type="textarea" :rows="2" /></el-form-item></el-col>
            </el-row>
          </el-tab-pane>
          <el-tab-pane label="工艺参数" name="params">
            <el-row :gutter="18">
              <el-col :span="8"><el-form-item label="开料"><el-input v-model="processForm.cutting" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="开料公差"><el-input v-model="processForm.cutting_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="整形"><el-input v-model="processForm.shaping" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="整形公差"><el-input v-model="processForm.shaping_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="滚圆"><el-input v-model="processForm.rounding" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="滚圆公差"><el-input v-model="processForm.rounding_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="精雕"><el-input v-model="processForm.engraving" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="精雕公差"><el-input v-model="processForm.engraving_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="线切割规格"><el-input v-model="processForm.wire_cut_spec" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="研磨规格"><el-input v-model="processForm.grinding_spec" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="研磨中心厚度"><el-input v-model="processForm.grinding_center_thickness" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="研磨公差"><el-input v-model="processForm.grinding_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="粗抛规格"><el-input v-model="processForm.rough_polish_spec" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="抛光中心厚度"><el-input v-model="processForm.polishing_center_thickness" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="粗抛公差"><el-input v-model="processForm.rough_polish_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="精抛规格"><el-input v-model="processForm.fine_polish_spec" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="精抛中心厚度"><el-input v-model="processForm.fine_polish_center_thickness" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="精抛公差"><el-input v-model="processForm.fine_polish_tolerance" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="粗糙度"><el-input v-model="processForm.roughness" /></el-form-item></el-col>
              <el-col :span="8"><el-form-item label="光洁度"><el-input v-model="processForm.glossiness" /></el-form-item></el-col>
            </el-row>
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm(processFormRef)">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import dayjs from 'dayjs'
import { processList, processCreate, processUpdate, processDelete } from '@/api/process'

interface ProcessRecord {
  process_id: number
  process_code: string
  material_code: string
  product_name: string
  customer: string
  product_type: string
  specification: string
  supplier: string
  incoming_size: string
  cutting: string
  cutting_tolerance: string
  shaping: string
  shaping_tolerance: string
  rounding: string
  rounding_tolerance: string
  engraving: string
  engraving_tolerance: string
  wire_cut_spec: string
  grinding_spec: string
  grinding_center_thickness: string
  grinding_tolerance: string
  rough_polish_spec: string
  polishing_center_thickness: string
  rough_polish_tolerance: string
  fine_polish_spec: string
  fine_polish_center_thickness: string
  fine_polish_tolerance: string
  roughness: string
  glossiness: string
  remark: string
}

const createDefaultForm = (): ProcessRecord => ({
  process_id: 0,
  process_code: '',
  material_code: '',
  product_name: '',
  customer: '',
  product_type: '',
  specification: '',
  supplier: '',
  incoming_size: '',
  cutting: '',
  cutting_tolerance: '',
  shaping: '',
  shaping_tolerance: '',
  rounding: '',
  rounding_tolerance: '',
  engraving: '',
  engraving_tolerance: '',
  wire_cut_spec: '',
  grinding_spec: '',
  grinding_center_thickness: '',
  grinding_tolerance: '',
  rough_polish_spec: '',
  polishing_center_thickness: '',
  rough_polish_tolerance: '',
  fine_polish_spec: '',
  fine_polish_center_thickness: '',
  fine_polish_tolerance: '',
  roughness: '',
  glossiness: '',
  remark: ''
})

const searchForm = reactive({
  name: '',
  productType: ''
})

const tableData = ref<ProcessRecord[]>([])
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const activeTab = ref('basic')
const processFormRef = ref<FormInstance>()
const processForm = reactive<ProcessRecord>(createDefaultForm())

const rules = reactive<FormRules>({
  process_code: [{ required: true, message: '请输入工艺编号', trigger: 'blur' }],
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  product_type: [{ required: true, message: '请选择产品类型', trigger: 'change' }]
})

import { useDict, getDictLabel } from '@/utils/dict'

const productTypeOptions = useDict('product_type')

const getProductTypeName = (type: string) => {
  return getDictLabel(productTypeOptions.value, type, type)
}

const loadTableData = async () => {
  const res = await processList({
    name: searchForm.name,
    product_type: searchForm.productType
  })
  if (res.code === 200) {
    tableData.value = res.data || []
  }
}

const handleSearch = async () => {
  await loadTableData()
}

const resetSearch = async () => {
  searchForm.name = ''
  searchForm.productType = ''
  await loadTableData()
}

const handleAdd = () => {
  dialogType.value = 'add'
  activeTab.value = 'basic'
  Object.assign(processForm, createDefaultForm())
  processForm.process_code = `PR-${dayjs().format('YYYYMMDDHHmmss')}`
  dialogVisible.value = true
}

const handleEdit = (row: ProcessRecord) => {
  dialogType.value = 'edit'
  activeTab.value = 'basic'
  Object.assign(processForm, JSON.parse(JSON.stringify(row)))
  dialogVisible.value = true
}

const handleDelete = (row: ProcessRecord) => {
  ElMessageBox.confirm('确认删除该工艺流程吗？', '警告', { type: 'warning' })
    .then(async () => {
      const res = await processDelete(row.process_id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        await loadTableData()
      }
    })
    .catch(() => {})
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (!valid) return
    const payload = { ...processForm }
    let res
    if (dialogType.value === 'add') {
      res = await processCreate(payload)
    } else {
      res = await processUpdate(processForm.process_id, payload)
    }
    if (res.code === 200) {
      ElMessage.success(dialogType.value === 'add' ? '新增成功' : '更新成功')
      dialogVisible.value = false
      await loadTableData()
    }
  })
}

onMounted(async () => {
  await loadTableData()
})
</script>

<style scoped>
.process-management-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.filter-bar {
  margin-bottom: 20px;
}
</style>
