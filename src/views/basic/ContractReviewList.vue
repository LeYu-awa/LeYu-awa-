<template>
  <div class="contract-review-list-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>合同评审列表</span>
          <div class="header-actions">
            <el-button type="primary" @click="handleAdd">
              <el-icon><Plus /></el-icon> 新增合同评审
            </el-button>
          </div>
        </div>
      </template>

      <!-- 搜索区 -->
      <div class="search-area">
        <el-form :inline="true" :model="searchForm" class="demo-form-inline">
          <el-form-item label="采购单号">
            <el-input v-model="searchForm.purchaseOrderNo" placeholder="请输入采购单号" clearable />
          </el-form-item>
          <el-form-item label="客户名称">
            <el-input v-model="searchForm.customerName" placeholder="请输入客户名称" clearable />
          </el-form-item>
          <el-form-item label="是否下达">
            <el-select v-model="searchForm.isIssued" placeholder="请选择" clearable style="width: 120px">
              <el-option label="是" value="是" />
              <el-option label="否" value="否" />
            </el-select>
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
        <el-table-column prop="customerName" label="客户名称" width="150" fixed />
        <el-table-column prop="purchaseOrderNo" label="采购单号" width="150" />
        <el-table-column prop="processCode" label="工艺编码" width="150" />
        <el-table-column prop="customerMaterialNo" label="客户物料号" width="150" />
        <el-table-column prop="productName" label="产品名称" width="150" />
        <el-table-column prop="productSpec" label="产品规格" width="150" />
        <el-table-column prop="qualityRequirement" label="品质要求" width="200" show-overflow-tooltip />
        <el-table-column prop="orderQuantity" label="订单数量" width="100" />
        <el-table-column prop="price" label="单价" width="100" />
        <el-table-column prop="deliveryDate" label="交期" width="120" />
        <el-table-column prop="isIssued" label="是否下达" width="120">
          <template #default="scope">
            <el-switch
              v-model="scope.row.isIssued"
              active-text="是"
              inactive-text="否"
              inline-prompt
              @change="handleStatusChange(scope.row)"
            />
          </template>
        </el-table-column>
        <el-table-column prop="productionOrderNo" label="生产单号" width="150" />
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="scope">
            <el-button type="primary" link size="small" @click="handleEdit(scope.row)">
              编辑
            </el-button>
            <el-button type="primary" link size="small" @click="handleView(scope.row)">
              查看
            </el-button>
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
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Plus, Search } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { contractReviewList, contractReviewIssue } from '@/api/contractReview'

const router = useRouter()

// 搜索表单
const searchForm = reactive({
  purchaseOrderNo: '',
  customerName: '',
  isIssued: ''
})

// 分页相关
const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const loading = ref(false)

// 表格数据
const tableData = ref([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await contractReviewList({
      purchaseOrderNo: searchForm.purchaseOrderNo || undefined,
      customerName: searchForm.customerName || undefined,
      isIssued: searchForm.isIssued || undefined,
      // 如果后端支持分页可以带上 page/size
    })
    if (res.code === 200) {
      tableData.value = res.data || []
      total.value = res.total || (res.data ? res.data.length : 0)
    } else {
      ElMessage.error(res.message || '获取列表失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '获取列表报错')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchList()
})

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleAdd = () => {
  router.push('/basic/contract-review')
}

const handleEdit = (row: any) => {
  router.push({
    path: '/basic/contract-review',
    query: { id: row.id } // 假设后端主键是 id
  })
}

const handleView = (row: any) => {
  router.push({
    path: '/basic/contract-review',
    query: { id: row.id, mode: 'view' }
  })
}

const handleStatusChange = async (row: any) => {
  try {
    const res = await contractReviewIssue(row.id, {
      isIssued: row.isIssued,
      productionOrderNo: row.productionOrderNo
    })
    if (res.code === 200) {
      ElMessage.success(`状态已更新为：${row.isIssued ? '是' : '否'}`)
    } else {
      row.isIssued = !row.isIssued // 恢复
      ElMessage.error(res.message || '状态更新失败')
    }
  } catch (error: any) {
    row.isIssued = !row.isIssued // 恢复
    ElMessage.error(error.message || '状态更新报错')
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  fetchList()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  fetchList()
}
</script>

<style scoped>
.contract-review-list-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.search-area {
  margin-bottom: 20px;
}
.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
