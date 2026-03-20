<template>
  <div class="customer-management-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>客户信息管理</span>
          <el-button type="primary" @click="handleAdd">新增客户</el-button>
        </div>
      </template>

      <!-- 搜索栏 -->
      <div class="search-bar">
        <el-input
          v-model="searchKeyword"
          placeholder="请输入客户名称或编号进行搜索"
          style="width: 300px"
          clearable
          @clear="handleSearch"
          @keyup.enter="handleSearch"
        >
          <template #append>
            <el-button :icon="Search" @click="handleSearch" />
          </template>
        </el-input>
      </div>

      <!-- 客户列表表格 -->
      <el-table :data="filteredTableData" border style="width: 100%; margin-top: 20px">
        <el-table-column prop="code" label="客户编号" width="180" sortable />
        <el-table-column prop="name" label="客户名称" min-width="200" sortable />
        <el-table-column prop="region" label="所属地区" width="120" />
        <el-table-column prop="contact" label="联系人" width="120" />
        <el-table-column prop="phone" label="联系电话" width="150" />
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button
              size="small"
              type="danger"
              @click="handleDelete(scope.row)"
            >删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 (模拟) -->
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

    <!-- 新增/编辑客户弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增客户' : '编辑客户'"
      width="500px"
    >
      <el-form
        ref="customerFormRef"
        :model="customerForm"
        :rules="rules"
        label-width="100px"
      >
        <el-form-item label="客户名称" prop="name">
          <el-input v-model="customerForm.name" placeholder="请输入客户名称" @input="handleNameInput" />
        </el-form-item>
        <el-form-item label="所属地区" prop="region">
          <el-select v-model="customerForm.region" placeholder="请选择地区" style="width: 100%" @change="handleRegionChange">
            <el-option label="华东 (HD)" value="HD" />
            <el-option label="华南 (HN)" value="HN" />
            <el-option label="华北 (HB)" value="HB" />
            <el-option label="海外 (OV)" value="OV" />
          </el-select>
        </el-form-item>
        <el-form-item label="客户编号" prop="code">
          <el-input v-model="customerForm.code" placeholder="自动生成" disabled />
          <div class="form-tip">规则：地区缩写 + 公司首字母 + 序号</div>
        </el-form-item>
        <el-form-item label="联系人" prop="contact">
          <el-input v-model="customerForm.contact" placeholder="请输入联系人姓名" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="customerForm.phone" placeholder="请输入联系电话" />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm(customerFormRef)">
            确认
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { getCustomerList, createCustomer, updateCustomer, deleteCustomer } from '@/api/customer'

// --- 数据定义 ---
interface Customer {
  id: number
  code: string
  name: string
  region: string
  contact: string
  phone: string
}

const searchKeyword = ref('')
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const customerFormRef = ref<FormInstance>()
const loading = ref(false)

const allCustomers = ref<Customer[]>([])

const customerForm = reactive({
  id: 0,
  name: '',
  region: '',
  code: '',
  contact: '',
  phone: ''
})

const rules = reactive<FormRules>({
  name: [{ required: true, message: '请输入客户名称', trigger: 'blur' }],
  region: [{ required: true, message: '请选择所属地区', trigger: 'change' }],
  contact: [{ required: true, message: '请输入联系人', trigger: 'blur' }],
  phone: [{ required: true, message: '请输入联系电话', trigger: 'blur' }]
})

// --- 计算属性 ---
const filteredTableData = computed(() => {
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  
  let result = allCustomers.value
  
  if (searchKeyword.value) {
    const keyword = searchKeyword.value.toLowerCase()
    result = result.filter(item => 
      item.name.toLowerCase().includes(keyword) || 
      item.code.toLowerCase().includes(keyword)
    )
  }
  
  total.value = result.length
  return result.slice(start, end)
})

// --- 方法 ---

const handleSearch = () => {
  currentPage.value = 1 // 重置到第一页
  fetchCustomerList()
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const handleAdd = () => {
  dialogType.value = 'add'
  customerForm.id = 0
  customerForm.name = ''
  customerForm.region = ''
  customerForm.code = ''
  customerForm.contact = ''
  customerForm.phone = ''
  dialogVisible.value = true
}

const handleEdit = (row: Customer) => {
  dialogType.value = 'edit'
  customerForm.id = row.id
  customerForm.name = row.name
  customerForm.region = row.region
  customerForm.code = row.code
  customerForm.contact = row.contact
  customerForm.phone = row.phone
  dialogVisible.value = true
}

const handleDelete = (row: Customer) => {
  ElMessageBox.confirm(
    `确定要删除客户 "${row.name}" 吗？`,
    '警告',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning',
    }
  )
    .then(async () => {
      try {
        const res = await deleteCustomer(row.id)
        if (res.code === 200) {
          ElMessage.success('删除成功')
          fetchCustomerList()
        } else {
          ElMessage.error(res.message || '删除失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '删除报错')
      }
    })
    .catch(() => {
      // 取消删除
    })
}

// 自动生成编号逻辑
const generateCode = () => {
  if (dialogType.value === 'edit') return // 编辑模式下不重新生成
  if (!customerForm.region || !customerForm.name) return

  const regionCode = customerForm.region
  let nameCode = 'XX'
  if (customerForm.name.includes('智芯')) nameCode = 'ZX'
  else if (customerForm.name.includes('华为')) nameCode = 'HW'
  else if (customerForm.name.includes('比亚迪')) nameCode = 'BYD'
  else if (customerForm.name.includes('Tesla')) nameCode = 'TSLA'
  else nameCode = 'NEW'

  // 序号模拟
  const seq = String(allCustomers.value.length + 1).padStart(3, '0')
  
  customerForm.code = `${regionCode}-${nameCode}-${seq}`
}

const handleRegionChange = () => {
  generateCode()
}

const handleNameInput = () => {
  generateCode()
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        if (dialogType.value === 'add') {
          const res = await createCustomer(customerForm)
          if (res.code === 200) {
            ElMessage.success('新增客户成功')
            dialogVisible.value = false
            fetchCustomerList()
          } else {
            ElMessage.error(res.message || '新增失败')
          }
        } else {
          const res = await updateCustomer(customerForm.id, customerForm)
          if (res.code === 200) {
            ElMessage.success('更新客户成功')
            dialogVisible.value = false
            fetchCustomerList()
          } else {
            ElMessage.error(res.message || '更新失败')
          }
        }
      } catch (error: any) {
        ElMessage.error(error.message || '提交报错')
      } finally {
        loading.value = false
      }
    }
  })
}

const fetchCustomerList = async () => {
  try {
    const res = await getCustomerList()
    if (res.code === 200) {
      allCustomers.value = res.data || []
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  }
}

onMounted(() => {
  fetchCustomerList()
})
</script>

<style scoped>
.customer-management-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.search-bar {
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.form-tip {
  font-size: 12px;
  color: #909399;
  line-height: 1.5;
  margin-top: 5px;
}
</style>
