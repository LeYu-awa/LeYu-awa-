<template>
  <div class="contract-review-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">合同评审表</div>
        <div class="header-actions">
          <el-button @click="handleBack">
            返回列表
          </el-button>
          <el-button v-if="!isViewMode" type="primary" @click="handleSave">
            <el-icon><Check /></el-icon> 保存
          </el-button>
        </div>
      </div>

      <el-form :model="form" label-width="120px" class="review-form" :disabled="isViewMode">
        <!-- 顶部信息栏 -->
        <div class="section-container">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="客户采购单号">
                <el-select
                  v-model="form.purchaseOrderNo"
                  filterable
                  allow-create
                  default-first-option
                  placeholder="选择或输入采购单号"
                  style="width: 100%"
                  @change="handleOrderChange"
                >
                  <el-option
                    v-for="item in productionOrders"
                    :key="item.production_no"
                    :label="item.production_no"
                    :value="item.production_no"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="客户名称/代码">
                <el-select
                  v-model="form.customerName"
                  filterable
                  allow-create
                  default-first-option
                  placeholder="选择或输入客户"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in customers"
                    :key="item.customer_id"
                    :label="item.customer_name"
                    :value="item.customer_name"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="交期">
                <el-date-picker
                  v-model="form.deliveryDate"
                  type="date"
                  placeholder="选择交期"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="工艺编码">
                <el-select
                  v-model="form.processCode"
                  filterable
                  placeholder="请选择工艺编码"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in processCatalogs"
                    :key="item.catalog_id"
                    :label="item.process_code"
                    :value="item.process_code"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="数量">
                <el-input-number v-model="form.quantity" :min="1" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="单价">
                <el-input-number v-model="form.price" :min="0" :precision="2" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="16">
              <el-form-item label="品质要求">
                <el-input v-model="form.qualityRequirement" placeholder="请输入品质要求" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="生产单号">
                <el-input v-model="form.productionOrderNo" placeholder="自动生成或手动输入" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="24">
              <el-form-item label="备注">
                <el-input v-model="form.remark" placeholder="请输入备注" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <el-divider />

        <!-- 客户要求区域 & 生产管理部确认 -->
        <el-row :gutter="40">
          <!-- 左侧：产品要求 -->
          <el-col :span="12">
            <div class="section-title">客户要求</div>
            <div class="section-content">
              <el-form-item label="客户物料号">
                <el-input v-model="form.customerMaterialNo" />
              </el-form-item>
              <el-form-item label="产品资料">
                <el-select
                  v-model="form.productId"
                  filterable
                  clearable
                  placeholder="请选择产品资料"
                  style="width: 100%"
                  @change="handleProductChange"
                >
                  <el-option
                    v-for="item in productOptions"
                    :key="item.product_id || item.id"
                    :label="buildProductLabel(item)"
                    :value="item.product_id || item.id"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="产品编码">
                <el-input v-model="form.productCode" disabled placeholder="选择产品后自动带入" />
              </el-form-item>
              <el-form-item label="产品名称">
                <el-input v-model="form.productName" :readonly="Boolean(form.productId)" />
              </el-form-item>
              <el-form-item label="产品规格">
                <el-input v-model="form.productSpec" :readonly="Boolean(form.productId)" />
              </el-form-item>
              <el-form-item label="详细描述">
                <el-input
                  v-model="form.productDesc"
                  type="textarea"
                  :rows="6"
                  placeholder="请输入产品要求详细描述"
                />
              </el-form-item>
            </div>
          </el-col>
          
          <!-- 右侧：生产管理部确认 -->
          <el-col :span="12">
            <div class="section-title">生产管理部确认</div>
            <div class="section-content">
              <el-form-item label="确认人">
                <el-select
                  v-model="form.productionConfirmUser"
                  filterable
                  placeholder="选择确认人"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in employees"
                    :key="item.employee_id"
                    :label="item.employee_name"
                    :value="item.employee_name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="接单时间">
                <el-date-picker
                  v-model="form.receiveDate"
                  type="date"
                  placeholder="选择日期"
                  style="width: 100%"
                />
              </el-form-item>
              <el-form-item label="回签时间">
                <el-date-picker
                  v-model="form.signBackDate"
                  type="date"
                  placeholder="选择日期"
                  style="width: 100%"
                />
              </el-form-item>
              <el-form-item label="库存状态">
                <el-radio-group v-model="form.stockStatus">
                  <el-radio label="有库存">有库存</el-radio>
                  <el-radio label="无">无</el-radio>
                  <el-radio label="不足">不足</el-radio>
                </el-radio-group>
              </el-form-item>
              <el-form-item label="重新采购时间">
                <el-date-picker
                  v-model="form.repurchaseDate"
                  type="date"
                  placeholder="选择到货时间"
                  style="width: 100%"
                  :disabled="form.stockStatus === '有库存'"
                />
              </el-form-item>
            </div>
          </el-col>
        </el-row>

        <el-divider />

        <!-- 技术部 & 品质部 -->
        <el-row :gutter="40">
          <!-- 左侧：技术部 -->
          <el-col :span="12">
            <div class="section-title">技术部确认</div>
            <div class="section-content">
              <el-form-item label="工艺要求">
                <el-input
                  v-model="form.techRequirement"
                  type="textarea"
                  :rows="3"
                  placeholder="请输入工艺要求"
                />
              </el-form-item>
              <el-form-item label="确认人">
                <el-select
                  v-model="form.techConfirmUser"
                  filterable
                  placeholder="选择确认人"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in employees"
                    :key="item.employee_id"
                    :label="item.employee_name"
                    :value="item.employee_name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="确认日期">
                <el-date-picker
                  v-model="form.techConfirmDate"
                  type="date"
                  placeholder="选择日期"
                  style="width: 100%"
                />
              </el-form-item>
            </div>
          </el-col>

          <!-- 右侧：品质部 -->
          <el-col :span="12">
            <div class="section-title">品质部确认</div>
            <div class="section-content">
              <el-form-item label="确认人">
                <el-select
                  v-model="form.qualityConfirmUser"
                  filterable
                  placeholder="选择确认人"
                  style="width: 100%"
                >
                  <el-option
                    v-for="item in employees"
                    :key="item.employee_id"
                    :label="item.employee_name"
                    :value="item.employee_name"
                  />
                </el-select>
              </el-form-item>
              <el-form-item label="确认日期">
                <el-date-picker
                  v-model="form.qualityConfirmDate"
                  type="date"
                  placeholder="选择日期"
                  style="width: 100%"
                />
              </el-form-item>
            </div>
          </el-col>
        </el-row>

        <el-divider />

        <!-- 底部：总经理批准 -->
        <div class="approval-section">
          <div class="section-title">总经理批准</div>
          <el-form-item label="是否通过">
            <el-switch
              v-model="form.isApproved"
              active-text="通过"
              inactive-text="不通过"
              inline-prompt
              size="large"
            />
            <span class="approval-tip">（点击通过后生效，生产单号关联销售订单及后续加工）</span>
          </el-form-item>
        </div>

      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted, computed } from 'vue'
import { Check } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import { contractReviewCreate, contractReviewUpdate, contractReviewDetail, type ContractReviewPayload } from '@/api/contractReview'
import { productionOrderList } from '@/api/production'
import { getCustomerList } from '@/api/customer'
import { processCatalogList } from '@/api/processCatalog'
import { getEmployeeList } from '@/api/employee'
import { getProductOptions } from '@/api/product'

const route = useRoute()
const router = useRouter()
const loading = ref(false)
const reviewId = ref<string | null>(null)

const isViewMode = computed(() => route.query.mode === 'view')

// 下拉数据
const productionOrders = ref<any[]>([])
const customers = ref<any[]>([])
const processCatalogs = ref<any[]>([])
const employees = ref<any[]>([])
const productOptions = ref<any[]>([])

const form = reactive<ContractReviewPayload>({
  purchaseOrderNo: '',
  customerName: '',
  remark: '',
  processCode: '',
  quantity: 0,
  
  // 客户要求
  customerMaterialNo: '',
  productId: 0,
  productCode: '',
  productName: '',
  productSpec: '',
  productDesc: '',
  
  // 生产管理部
  productionConfirmUser: '',
  receiveDate: '',
  signBackDate: '',
  stockStatus: '',
  repurchaseDate: '',
  
  // 技术部
  techRequirement: '',
  techConfirmUser: '',
  techConfirmDate: '',
  
  // 品质部
  qualityConfirmUser: '',
  qualityConfirmDate: '',
  
  // 总经理批准
  isApproved: false,
  isIssued: false,
  productionOrderNo: '',
  qualityRequirement: '',
  orderQuantity: 0,
  price: 0,
  deliveryDate: ''
})

const fetchOptions = async () => {
  try {
    const [prodRes, custRes, procRes, empRes, productRes] = await Promise.all([
      productionOrderList(),
      getCustomerList(),
      processCatalogList(),
      getEmployeeList(),
      getProductOptions()
    ])
    
    if (prodRes.code === 200) productionOrders.value = prodRes.data || []
    if (custRes.code === 200) customers.value = custRes.data || []
    if (procRes.code === 200) processCatalogs.value = procRes.data || []
    if (empRes.code === 200) employees.value = empRes.data || []
    if (productRes.code === 200) productOptions.value = productRes.data || []
  } catch (error) {
    console.error('获取选项数据失败', error)
  }
}

const fetchDetail = async (id: string) => {
  loading.value = true
  try {
    const res = await contractReviewDetail(Number(id))
    if (res.code === 200) {
      Object.assign(form, res.data)
    }
  } catch (error: any) {
    ElMessage.error('获取详情失败: ' + error.message)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchOptions()
  const id = route.query.id as string
  if (id) {
    reviewId.value = id
    fetchDetail(id)
  }
})

const buildProductLabel = (item: any) => {
  const code = String(item.product_code || '').trim()
  const name = String(item.product_name || '').trim()
  const spec = String(item.specification || '').trim()
  const tail = spec ? ` / ${spec}` : ''
  return code ? `${code} - ${name}${tail}` : `${name}${tail}`
}

const handleProductChange = (productId?: number) => {
  const selectedProduct = productOptions.value.find((item: any) => (item.product_id || item.id) === productId)
  if (!selectedProduct) {
    form.productCode = ''
    if (!form.productId) {
      form.productName = ''
      form.productSpec = ''
    }
    return
  }

  form.productId = selectedProduct.product_id || selectedProduct.id || 0
  form.productCode = selectedProduct.product_code || ''
  form.productName = selectedProduct.product_name || ''
  form.productSpec = selectedProduct.specification || ''
}

const handleOrderChange = (val: string) => {
  const order = productionOrders.value.find(o => o.production_no === val)
  if (order) {
    form.customerName = order.customer_name
    form.productId = order.product_id || order.product?.product_id || 0
    form.productCode = order.product?.product_code || ''
    form.productName = order.product_name
    form.productSpec = order.specification
    form.quantity = order.quantity
    form.orderQuantity = order.quantity // 同步订单数量
    form.deliveryDate = order.delivery_date
    form.productionOrderNo = order.production_no // 同步生产单号
    // 如果有工艺ID，可以尝试匹配工艺编码
    if (order.process_catalog) {
      form.processCode = order.process_catalog.process_code
    }
    if (form.productId) {
      handleProductChange(form.productId)
    }
  }
}

const handleBack = () => {
  router.push('/basic/contract-review-list')
}

const handleSave = async () => {
  if (!form.purchaseOrderNo || !form.customerName) {
    ElMessage.warning('请填写客户采购单号和客户名称')
    return
  }
  
  // 确保 orderQuantity 与 quantity 同步
  form.orderQuantity = form.quantity
  
  loading.value = true
  try {
    let res
    if (reviewId.value) {
      res = await contractReviewUpdate(Number(reviewId.value), form)
    } else {
      res = await contractReviewCreate(form)
    }
    
    if (res.code === 200) {
      ElMessage.success('合同评审保存成功')
      router.push('/basic/contract-review-list')
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.contract-review-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.header-actions {
  display: flex;
  gap: 10px;
}
.section-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 20px;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
}
.input-with-button {
  display: flex;
  gap: 10px;
}
.approval-section {
  background-color: #f8f9fa;
  padding: 20px;
  border-radius: 4px;
}
.approval-tip {
  margin-left: 15px;
  color: #909399;
  font-size: 13px;
}
:deep(.el-divider--horizontal) {
  margin: 30px 0;
}
</style>
