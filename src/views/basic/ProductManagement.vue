<template>
  <div class="product-management-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">产品资料管理</div>
        <el-button type="primary" @click="handleAdd">新增产品</el-button>
      </div>

      <div class="search-bar">
        <el-form :inline="true" :model="searchForm" @submit.prevent="handleSearch">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="关键词">
                <el-input v-model="searchForm.keyword" placeholder="产品名称/编码/规格" clearable />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="产品类型" class="search-form-item">
                <el-select v-model="searchForm.productType" placeholder="全部类型" clearable class="search-select">
                  <el-option v-for="item in PRODUCT_TYPE_OPTIONS" :key="item.value" :label="item.label" :value="item.value" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="启用状态" class="search-form-item">
                <el-select v-model="searchForm.isEnabled" placeholder="全部状态" clearable class="search-select">
                  <el-option label="启用" value="true" />
                  <el-option label="停用" value="false" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="4">
              <el-form-item>
                <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>

      <el-table :data="pagedTableData" border style="width: 100%; margin-top: 20px" v-loading="loading">
        <el-table-column prop="product_code" label="产品编码" width="150" sortable />
        <el-table-column prop="product_name" label="产品名称" min-width="180" sortable />
        <el-table-column prop="specification" label="规格" min-width="180" show-overflow-tooltip />
        <el-table-column prop="product_type" label="产品类型" width="150">
          <template #default="{ row }">
            <el-tag>{{ getProductTypeLabel(row.product_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="unit" label="单位" width="90" />
        <el-table-column prop="default_process_code" label="默认工艺" width="150" show-overflow-tooltip />
        <el-table-column prop="is_enabled" label="状态" width="130">
          <template #default="{ row }">
            <el-tag :type="row.is_enabled ? 'success' : 'info'">{{ row.is_enabled ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="remark" label="备注" min-width="160" show-overflow-tooltip />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="handleEdit(row)">编辑</el-button>
            <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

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

    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增产品' : '编辑产品'"
      width="720px"
      destroy-on-close
    >
      <el-form ref="productFormRef" :model="productForm" :rules="rules" label-width="110px">
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="产品名称" prop="product_name">
              <el-input v-model="productForm.product_name" placeholder="请输入产品名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品编码" prop="product_code">
              <el-input v-model="productForm.product_code" placeholder="留空则自动生成" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="规格" prop="specification">
              <el-input v-model="productForm.specification" placeholder="请输入规格型号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="产品类型" prop="product_type">
              <el-select v-model="productForm.product_type" placeholder="请选择产品类型" style="width: 100%">
                <el-option v-for="item in PRODUCT_TYPE_OPTIONS" :key="item.value" :label="item.label" :value="item.value" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="单位" prop="unit">
              <el-input v-model="productForm.unit" placeholder="默认 PCS" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="默认工艺">
              <el-select
                v-model="productForm.default_process_code"
                placeholder="请选择工艺编码"
                clearable
                filterable
                style="width: 100%"
              >
                <el-option
                  v-for="item in processCatalogOptions"
                  :key="item.catalog_id"
                  :label="`${item.process_code}${item.remark ? ` (${item.remark})` : ''}`"
                  :value="item.process_code"
                />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态">
              <el-switch v-model="productForm.is_enabled" />
            </el-form-item>
          </el-col>
          <el-col :span="24">
            <el-form-item label="备注">
              <el-input v-model="productForm.remark" type="textarea" :rows="3" placeholder="请输入备注" />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" :loading="submitLoading" @click="submitForm(productFormRef)">确认</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { createProduct, deleteProduct, getProductList, updateProduct } from '@/api/product'
import { processCatalogList } from '@/api/processCatalog'

type ProductFormModel = {
  product_id: number
  product_name: string
  product_code: string
  specification: string
  product_type: string
  unit: string
  default_process_code: string
  is_enabled: boolean
  remark: string
}

const PRODUCT_TYPE_OPTIONS = [
  { label: '双抛片', value: 'double_polished' },
  { label: '单抛片', value: 'single_polished' },
  { label: '毛坯片', value: 'rough' }
]

const searchForm = reactive({
  keyword: '',
  productType: '',
  isEnabled: ''
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)
const submitLoading = ref(false)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const productFormRef = ref<FormInstance>()
const allTableData = ref<any[]>([])
const processCatalogOptions = ref<any[]>([])

const productForm = reactive<ProductFormModel>({
  product_id: 0,
  product_name: '',
  product_code: '',
  specification: '',
  product_type: 'double_polished',
  unit: 'PCS',
  default_process_code: '',
  is_enabled: true,
  remark: ''
})

const rules = reactive<FormRules<ProductFormModel>>({
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  specification: [{ required: true, message: '请输入规格', trigger: 'blur' }],
  product_type: [{ required: true, message: '请选择产品类型', trigger: 'change' }],
  unit: [{ required: true, message: '请输入单位', trigger: 'blur' }]
})

const pagedTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  return allTableData.value.slice(start, start + pageSize.value)
})

function getProductTypeLabel(value: string) {
  return PRODUCT_TYPE_OPTIONS.find(item => item.value === value)?.label || value || '-'
}

function resetProductForm() {
  Object.assign(productForm, {
    product_id: 0,
    product_name: '',
    product_code: '',
    specification: '',
    product_type: 'double_polished',
    unit: 'PCS',
    default_process_code: '',
    is_enabled: true,
    remark: ''
  })
}

function buildPayload() {
  return {
    product_name: productForm.product_name.trim(),
    product_code: productForm.product_code.trim(),
    specification: productForm.specification.trim(),
    product_type: productForm.product_type,
    unit: productForm.unit.trim(),
    default_process_code: productForm.default_process_code.trim(),
    is_enabled: productForm.is_enabled,
    remark: productForm.remark.trim()
  }
}

async function fetchList() {
  loading.value = true
  try {
    const res = await getProductList({
      keyword: searchForm.keyword.trim(),
      product_type: searchForm.productType,
      is_enabled: searchForm.isEnabled
    })
    if (res.code === 200) {
      allTableData.value = res.data || []
      total.value = allTableData.value.length
      if ((currentPage.value - 1) * pageSize.value >= total.value && currentPage.value > 1) {
        currentPage.value = Math.max(1, Math.ceil(total.value / pageSize.value))
      }
      return
    }
    ElMessage.error(res.message || '获取产品列表失败')
  } catch (error: any) {
    ElMessage.error(error.message || '获取产品列表失败')
  } finally {
    loading.value = false
  }
}

async function fetchProcessCatalog() {
  try {
    const res = await processCatalogList()
    if (res.code === 200) {
      processCatalogOptions.value = res.data || []
    }
  } catch (error) {
    console.error('获取工艺目录失败:', error)
  }
}

function handleSearch() {
  currentPage.value = 1
  fetchList()
}

function handleSizeChange(value: number) {
  pageSize.value = value
}

function handleCurrentChange(value: number) {
  currentPage.value = value
}

function handleAdd() {
  dialogType.value = 'add'
  resetProductForm()
  dialogVisible.value = true
}

function handleEdit(row: any) {
  dialogType.value = 'edit'
  Object.assign(productForm, {
    product_id: row.product_id || row.id || 0,
    product_name: row.product_name || '',
    product_code: row.product_code || '',
    specification: row.specification || '',
    product_type: row.product_type || 'double_polished',
    unit: row.unit || 'PCS',
    default_process_code: row.default_process_code || '',
    is_enabled: row.is_enabled !== false,
    remark: row.remark || ''
  })
  dialogVisible.value = true
}

function handleDelete(row: any) {
  ElMessageBox.confirm(`确定要删除产品“${row.product_name || row.product_code}”吗？`, '提示', {
    type: 'warning'
  }).then(async () => {
    try {
      const res = await deleteProduct(row.product_id || row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        await fetchList()
        return
      }
      ElMessage.error(res.message || '删除失败')
    } catch (error: any) {
      ElMessage.error(error.message || '删除失败')
    }
  })
}

async function submitForm(formEl?: FormInstance) {
  if (!formEl) return

  const valid = await formEl.validate().catch(() => false)
  if (!valid) {
    return
  }

  submitLoading.value = true
  try {
    const payload = buildPayload()
    const res =
      dialogType.value === 'add'
        ? await createProduct(payload)
        : await updateProduct(productForm.product_id, payload)

    if (res.code === 200) {
      ElMessage.success(dialogType.value === 'add' ? '新增成功' : '保存成功')
      dialogVisible.value = false
      await fetchList()
      return
    }
    ElMessage.error(res.message || '保存失败')
  } catch (error: any) {
    ElMessage.error(error.message || '保存失败')
  } finally {
    submitLoading.value = false
  }
}

onMounted(() => {
  fetchList()
  fetchProcessCatalog()
})
</script>

<style scoped>
.product-management-container {
  padding: 20px;
}

.search-bar {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-bottom: 20px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}

.search-form-item {
  width: 100%;
}

.search-form-item :deep(.el-form-item__content) {
  width: 180px;
}

.search-select {
  width: 180px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
