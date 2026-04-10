<template>
  <div class="customer-price-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">客户价格表单</div>
        <div class="header-actions">
          <el-button type="primary" size="large" @click="handleAdd">
            <el-icon><Plus /></el-icon> 新增价格
          </el-button>
          <el-button type="success" plain size="large" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="large" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <!-- 查询区域 -->
      <el-form :inline="true" :model="queryForm" class="query-form">
        <el-form-item label="客户名称">
          <el-input v-model="queryForm.customer_name" placeholder="请输入客户名称" clearable @keyup.enter="handleQuery" />
        </el-form-item>
        <el-form-item label="产品名称">
          <el-input v-model="queryForm.product_name" placeholder="请输入产品名称" clearable @keyup.enter="handleQuery" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleQuery">查询</el-button>
          <el-button @click="resetQuery">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 数据表格 -->
      <el-table :data="tableData" border style="width: 100%" v-loading="loading">
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :min-width="col.minWidth"
            :sortable="col.sortable"
            :align="col.align"
          >
            <template v-if="col.prop === 'unit_price'" #default="scope">
              <span class="price-text">¥ {{ formatPrice(scope.row.unit_price) }}</span>
            </template>
          </el-table-column>
        </template>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" size="small" link @click="handleEdit(scope.row)">编辑</el-button>
            <el-popconfirm title="确定删除此价格记录吗？" @confirm="handleDelete(scope.row.price_id)">
              <template #reference>
                <el-button type="danger" size="small" link>删除</el-button>
              </template>
            </el-popconfirm>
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

    <!-- 列设置弹窗 -->
    <el-dialog v-model="showColumnSetting" title="表格列设置" width="400px">
      <el-checkbox-group v-model="visibleColumns">
        <div v-for="col in allColumns" :key="col.prop" class="column-checkbox">
          <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </el-dialog>

    <!-- 新增/编辑弹窗 -->
    <el-dialog v-model="dialogVisible" :title="dialogType === 'add' ? '新增客户价格' : '编辑客户价格'" width="550px">
      <el-form :model="priceForm" :rules="rules" ref="priceFormRef" label-width="100px">
        <el-form-item label="客户名称" prop="customer_id">
          <el-select 
            v-model="priceForm.customer_id" 
            placeholder="请选择客户" 
            style="width: 100%" 
            filterable
            @change="handleCustomerChange"
          >
            <el-option
              v-for="item in customerOptions"
              :key="item.id"
              :label="item.name"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="客户编号">
          <el-input v-model="priceForm.customer_code" disabled placeholder="选择客户后自动带入" />
        </el-form-item>
        <el-form-item label="产品名称" prop="product_name">
          <el-input v-model="priceForm.product_name" placeholder="请输入产品名称" />
        </el-form-item>
        <el-form-item label="产品规格" prop="specification">
          <el-input v-model="priceForm.specification" placeholder="请输入产品规格" />
        </el-form-item>
        <el-form-item label="产品单价" prop="unit_price">
          <el-input-number 
            v-model="priceForm.unit_price" 
            :precision="2" 
            :step="0.1" 
            :min="0"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="priceForm.remark" type="textarea" placeholder="请输入备注信息" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm" :loading="submitLoading">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { Plus, Printer, Setting } from '@element-plus/icons-vue'
import { customerPriceList, customerPriceCreate, customerPriceUpdate, customerPriceDelete } from '@/api/customerPrice'
import { getCustomerList } from '@/api/customer'
import printJS from 'print-js'

const loading = ref(false)
const submitLoading = ref(false)
const tableData = ref([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = ref(10)
const customerOptions = ref<any[]>([])

const queryForm = reactive({
  customer_name: '',
  product_name: ''
})

const showColumnSetting = ref(false)
const allColumns = [
  { prop: 'customer_name', label: '客户名称', minWidth: '150', sortable: true },
  { prop: 'customer_code', label: '客户编号', minWidth: '120', sortable: true },
  { prop: 'product_name', label: '产品名称', minWidth: '150', sortable: false },
  { prop: 'specification', label: '产品规格', minWidth: '150', sortable: false },
  { prop: 'unit_price', label: '产品单价', minWidth: '120', sortable: true, align: 'right' },
  { prop: 'remark', label: '备注', minWidth: '150', sortable: false }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const priceFormRef = ref<FormInstance>()
const priceForm = reactive({
  price_id: undefined,
  customer_id: undefined,
  customer_name: '',
  customer_code: '',
  product_name: '',
  specification: '',
  unit_price: 0,
  remark: ''
})

const rules = reactive<FormRules>({
  customer_id: [{ required: true, message: '请选择客户', trigger: 'change' }],
  product_name: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  unit_price: [{ required: true, message: '请输入产品单价', trigger: 'blur' }]
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await customerPriceList(queryForm)
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = tableData.value.length
    }
  } catch (error) {
    console.error('获取价格列表失败:', error)
  } finally {
    loading.value = false
  }
}

const fetchCustomers = async () => {
  try {
    const res = await getCustomerList()
    if (res.code === 200) {
      customerOptions.value = (res.data || []).map((c: any) => ({
        id: c.customer_id || c.id,
        name: c.customer_name,
        code: c.customer_code
      }))
    }
  } catch (error) {
    console.error('获取客户列表失败:', error)
  }
}

const handleQuery = () => {
  currentPage.value = 1
  fetchList()
}

const resetQuery = () => {
  queryForm.customer_name = ''
  queryForm.product_name = ''
  handleQuery()
}

const handleAdd = () => {
  dialogType.value = 'add'
  Object.assign(priceForm, {
    price_id: undefined,
    customer_id: undefined,
    customer_name: '',
    customer_code: '',
    product_name: '',
    specification: '',
    unit_price: 0,
    remark: ''
  })
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogType.value = 'edit'
  Object.assign(priceForm, {
    price_id: row.price_id,
    customer_id: row.customer_id,
    customer_name: row.customer_name || '',
    customer_code: row.customer_code || '',
    product_name: row.product_name || '',
    specification: row.specification || '',
    unit_price: Number(row.unit_price ?? 0),
    remark: row.remark || ''
  })
  dialogVisible.value = true
}

const handleCustomerChange = (val: number) => {
  const customer = customerOptions.value.find(c => c.id === val)
  if (customer) {
    priceForm.customer_name = customer.name
    priceForm.customer_code = customer.code
  }
}

const submitForm = async () => {
  if (!priceFormRef.value) return
  await priceFormRef.value.validate(async (valid) => {
    if (valid) {
      submitLoading.value = true
      try {
        const payload = {
          customer_id: priceForm.customer_id,
          customer_name: priceForm.customer_name,
          customer_code: priceForm.customer_code,
          product_name: priceForm.product_name,
          specification: priceForm.specification,
          unit_price: priceForm.unit_price,
          remark: priceForm.remark
        }
        if (dialogType.value === 'add') {
          await customerPriceCreate(payload)
          ElMessage.success('新增成功')
        } else {
          await customerPriceUpdate(priceForm.price_id!, payload)
          ElMessage.success('修改成功')
        }
        dialogVisible.value = false
        fetchList()
      } catch (error) {
        console.error('提交失败:', error)
      } finally {
        submitLoading.value = false
      }
    }
  })
}

const handleDelete = async (id: number) => {
  try {
    await customerPriceDelete(id)
    ElMessage.success('删除成功')
    fetchList()
  } catch (error) {
    console.error('删除失败:', error)
  }
}

const formatPrice = (price: number) => {
  return price.toFixed(2).replace(/\d(?=(\d{3})+\.)/g, '$&,')
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
}

const printTable = () => {
  if (tableData.value.length === 0) {
    ElMessage.warning('暂无数据可打印')
    return
  }

  const printColumns = allColumns.filter(col => visibleColumns.value.includes(col.prop))
  if (printColumns.length === 0) {
    ElMessage.warning('请至少选择一列打印')
    return
  }

  const printData = tableData.value.map((item: any) => {
    const row: any = {}
    printColumns.forEach(col => {
      if (col.prop === 'unit_price') {
        row[col.prop] = `¥ ${formatPrice(item.unit_price)}`
      } else {
        row[col.prop] = item[col.prop] || ''
      }
    })
    return row
  })

  printJS({
    printable: printData,
    properties: printColumns.map(col => ({
      field: col.prop,
      displayName: col.label
    })),
    type: 'json',
    header: '<h2 style="text-align:center;">客户价格明细表</h2>',
    gridHeaderStyle: 'border: 1px solid #000; padding: 8px; text-align: center; font-weight: bold; background-color: #f2f2f2;',
    gridStyle: 'border: 1px solid #000; padding: 8px; text-align: center;'
  })
}

onMounted(() => {
  fetchList()
  fetchCustomers()
})
</script>

<style scoped>
.customer-price-container {
  padding: 0;
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  gap: 15px;
}

.query-form {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 4px;
  margin-bottom: 20px;
}

.price-text {
  font-weight: bold;
  color: #f56c6c;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-table th.el-table__cell) {
  background-color: #f5f7fa;
  color: #333;
  font-weight: bold;
}
</style>
