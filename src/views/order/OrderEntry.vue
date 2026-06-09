<template>
  <div class="order-entry-container">
    <el-card>
      <div ref="formWrapperRef" class="form-wrapper">
        <div class="page-title">订单录入</div>
        <el-alert
          v-if="isEditMode"
          class="edit-mode-alert"
          type="info"
          show-icon
          :closable="false"
          :title="'\u6b63\u5728\u4fee\u6539\u751f\u4ea7\u5355\uff1a' + (orderForm.orderNo || '-')"
        />
        <el-form :model="orderForm" :rules="rules" ref="orderFormRef" label-width="120px" size="large" class="order-form">
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="生产单号" prop="orderNo">
                <el-input v-model="orderForm.orderNo" placeholder="请输入生产单号" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="客户名称" prop="customerId">
                <QuickCreateSelect 
                  v-model="orderForm.customerId" 
                  :options="customerSelectOptions"
                  placeholder="请选择或输入客户名称"
                  add-dialog-title="新增客户"
                  add-dialog-message="请输入客户名称"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="客户单号">
                <el-input v-model="orderForm.customerOrderNo" placeholder="请输入客户单号" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="客户物料号">
                <el-input v-model="orderForm.customerMaterialNo" placeholder="请输入客户物料号" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="产品名称" prop="productName">
                <QuickCreateSelect
                  v-model="orderForm.productName"
                  :options="productSelectOptions"
                  placeholder="请选择或输入产品名称"
                  add-dialog-title="新增产品"
                  add-dialog-message="请输入产品名称"
                  @change="handleProductNameChange"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="规格型号" prop="specification">
                <el-input v-model="orderForm.specification" placeholder="请输入规格型号" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="材料名称" prop="productType">
                <QuickCreateSelect
                  v-model="orderForm.productType"
                  :options="materialNameOptions"
                  placeholder="请选择或输入材料名称"
                  add-dialog-title="新增材料名称"
                  add-dialog-message="请输入材料名称"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="工艺流程" prop="processId">
                <div class="inline-action-field">
                  <el-select v-model="orderForm.processId" placeholder="请选择工艺流程" filterable>
                    <el-option
                      v-for="item in processCatalogOptions"
                      :key="item.catalog_id"
                      :label="`${item.process_code} ${item.remark ? '(' + item.remark + ')' : ''}`"
                      :value="item.process_code"
                    />
                  </el-select>
                  <el-button type="primary" plain :icon="Plus" @click="goToProcessFlowEntry">录入</el-button>
                </div>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="单价">
                <el-input v-model.number="orderForm.unitPrice" type="number" placeholder="自动引用客户价格，可手动修改" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="良率(%)">
                <el-input v-model.number="orderForm.yieldRate" type="number" placeholder="默认 85" />
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="品质要求">
                <el-input v-model="orderForm.qualityRequirement" type="textarea" :rows="3" placeholder="请输入品质要求" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="报价文件">
                <div class="inline-action-field">
                  <el-upload :auto-upload="false" :show-file-list="false" accept=".csv,.json,.xlsx,.xls" :on-change="handlePriceFile">
                    <el-button>选择报价文件</el-button>
                  </el-upload>
                  <el-button type="info" plain :icon="QuestionFilled" @click="showPriceFileHelp = true">说明</el-button>
                </div>
                <div v-if="priceFileName" class="selected-file-name">已选择：{{ priceFileName }}</div>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="产品数量" prop="quantity">
                <el-input v-model.number="orderForm.quantity" type="number" placeholder="请输入数量" min="1" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="开始日期" prop="startDate">
                <el-date-picker
                  v-model="orderForm.startDate"
                  type="date"
                  placeholder="请选择开始日期"
                  value-format="YYYY-MM-DD"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="客户要求日期" class="batch-date-group">
                <div class="date-split-field">
                  <div class="date-split-title">销售承诺给客户的日期，不作为生产死命令</div>
                  <div class="batch-list-wrapper">
                    <div v-for="(_, index) in orderForm.batchDates" :key="index" class="batch-date-item">
                      <el-date-picker
                        v-model="orderForm.batchDates[index]"
                        type="date"
                        placeholder="选择客户要求日期"
                        value-format="YYYY-MM-DD"
                        style="width: 100%"
                      />
                      <el-button 
                        type="danger" 
                        :icon="Delete" 
                        circle 
                        plain
                        class="ml-2"
                        @click="removeBatchDate(index)" 
                        v-if="orderForm.batchDates.length > 1" 
                      />
                    </div>
                  </div>
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label=" ">
                <div class="right-actions-wrapper">
                  <el-button type="primary" plain @click="addBatchDate" :disabled="orderForm.batchDates.length >= 3" class="action-btn">
                    + 添加批次
                  </el-button>
                  <el-button type="primary" @click="submitForm(orderFormRef)" class="action-btn">{{ isEditMode ? '保存修改' : '提交订单' }}</el-button>
                  <el-button @click="resetForm(orderFormRef)" class="action-btn">重置表单</el-button>
                </div>
              </el-form-item>
            </el-col>
          </el-row>
        </el-form>
      </div>
    </el-card>

    <!-- 璁㈠崟鏁版嵁灞曠ず鍖哄煙 -->
    <el-card style="margin-top: 20px;">
      <div class="page-title-container">
        <div class="page-title">订单查询表格</div>
        <div>
          <el-button type="primary" size="large" @click="showQueryDialog = true">
            <el-icon><Search /></el-icon> 订单查询
          </el-button>
          <el-button type="success" plain size="large" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="large" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
        </div>
      </div>

      <!-- 缁撴灉琛ㄦ牸 -->
      <el-table :data="tableData" border style="width: 100%">
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :min-width="col.minWidth"
            :sortable="col.sortable"
          >
            <template v-if="col.prop === 'productType'" #default="scope">
              <el-tag>{{ getProductTypeName(scope.row.productType) }}</el-tag>
            </template>
            <template v-if="col.prop === 'status'" #default="scope">
              <el-tag :type="getStatusType(scope.row.status)">{{ scope.row.status }}</el-tag>
            </template>
            <template v-if="col.prop === 'batchInfo'" #default="scope">
              <div style="display: flex; flex-wrap: wrap; gap: 6px;">
                <el-tag v-for="t in scope.row.batchTags" :key="t" type="info" size="small" effect="plain">{{ t }}</el-tag>
              </div>
            </template>
          </el-table-column>
        </template>
        <!-- 操作列 -->
        <el-table-column label="操作" width="340" fixed="right">
          <template #default="scope">
            <div class="table-actions">
              <el-button type="primary" size="small" :icon="Edit" plain @click="handleEdit(scope.row)">修改</el-button>
              <el-button type="warning" size="small" :icon="Edit" plain @click="handleEditStatus(scope.row)">改状态</el-button>
              <el-button type="primary" size="small" :icon="Calendar" plain @click="handleSchedule(scope.row)">排产</el-button>
              <el-popconfirm title="确定要删除这条订单吗？" @confirm="handleDelete(scope.row.order_id || scope.row.id)">
                <template #reference>
                  <el-button type="danger" size="small" :icon="Delete" plain>删除</el-button>
                </template>
              </el-popconfirm>
            </div>
          </template>
        </el-table-column>
      </el-table>

      <!-- 鍒嗛〉 -->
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

    <!-- 鍒楄缃脊绐?-->
    <el-dialog v-model="showColumnSetting" title="表格列设置" width="400px">
      <el-checkbox-group v-model="visibleColumns">
        <div v-for="col in allColumns" :key="col.prop" class="column-checkbox">
          <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
        </div>
      </el-checkbox-group>
    </el-dialog>

    <!-- 订单查询寮圭獥 -->
    <el-dialog v-model="showQueryDialog" title="订单查询" width="600px">
      <el-form :model="queryForm" label-width="100px" class="query-form-dialog">
        <el-form-item label="生产单号">
          <el-input v-model="queryForm.orderNo" placeholder="请输入生产单号" />
        </el-form-item>
        <el-form-item label="客户名称">
          <el-input v-model="queryForm.customerName" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="下单日期">
          <el-date-picker
            v-model="queryForm.dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
            style="width: 100%"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="resetQuery">重置</el-button>
          <el-button type="primary" :icon="Search" @click="handleQueryDialog">查询</el-button>
        </div>
      </template>
    </el-dialog>
    <el-dialog v-model="showPriceFileHelp" title="报价文件使用说明" width="560px">
      <div class="price-file-help">
        <p>支持上传 CSV、JSON、Excel（.xlsx、.xls）格式的报价文件。</p>
        <p>系统会按客户名称、材料名称、规格型号匹配当前订单，并自动填入单价。</p>
        <p>CSV 和 Excel 文件建议包含表头：customer 或 客户名称、product_name 或 材料名称、specification 或 规格型号、price 或 单价。</p>
        <p>JSON 文件支持对象格式，例如键名为“客户|产品|规格”，键值为单价；也支持数组格式，字段与 CSV 表头一致。</p>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button type="primary" @click="showPriceFileHelp = false">知道了</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 修改状态弹窗 -->
    <el-dialog v-model="showStatusDialog" title="修改订单状态" width="400px">
      <el-form label-width="100px">
        <el-form-item label="订单状态">
          <el-select v-model="currentEditStatus" placeholder="请选择状态" style="width: 100%">
            <el-option label="待排产" value="pending" />
            <el-option label="待料" value="pending_material" />
            <el-option label="生产中" value="in_production" />
            <el-option label="已完成" value="completed" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="showStatusDialog = false">取消</el-button>
          <el-button type="primary" @click="confirmStatusUpdate">确定</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import type { FormInstance, FormRules, UploadFile } from 'element-plus'
import { Delete, Edit, Search, Printer, Setting, Plus, QuestionFilled, Calendar } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productionOrderCreate, productionOrderDelete, productionOrderList, productionOrderUpdate } from '@/api/production'
import { getCustomerList } from '@/api/customer'
import { customerPriceList } from '@/api/customerPrice'
import { processCatalogList } from '@/api/processCatalog'
import { getProductOptions } from '@/api/product'
import dayjs from 'dayjs'
import printJS from 'print-js'
import { parsePriceFile } from '@/utils/priceFile'

const generateProductionNo = (orders: any[] = []) => {
  const prefix = `PN${dayjs().format('YYYYMM')}`
  const sequenceList = orders
    .map((item: any) => String(item.production_no || item.orderNo || item.order_no || ''))
    .filter(orderNo => orderNo.startsWith(prefix))
    .map(orderNo => Number(orderNo.slice(prefix.length)))
    .filter(sequence => Number.isFinite(sequence))
  const nextSequence = sequenceList.length > 0 ? Math.max(...sequenceList) + 1 : 1
  return `${prefix}${String(nextSequence).padStart(3, '0')}`
}

interface OrderForm {
  orderNo: string
  customerId: number | string | undefined
  customerOrderNo: string
  customerMaterialNo: string
  productId: number | undefined
  productName: string
  specification: string
  productType: string
  processId: string
  unitPrice?: number | undefined
  yieldRate?: number | undefined
  qualityRequirement: string
  quantity: number | undefined
  startDate: string
  batchDates: string[]
}

const router = useRouter()
const orderFormRef = ref<FormInstance>()
const formWrapperRef = ref<HTMLElement>()
const isEditMode = ref(false)
const editingOrderId = ref<number | null>(null)
const autoGeneratedOrderNo = ref(generateProductionNo())
const orderForm = reactive<OrderForm>({
  orderNo: autoGeneratedOrderNo.value,
  customerId: undefined,
  customerOrderNo: '',
  customerMaterialNo: '',
  productId: undefined,
  productName: '',
  specification: '',
  productType: '',
  processId: '',
  unitPrice: undefined,
  yieldRate: 85,
  qualityRequirement: '',
  quantity: undefined,
  startDate: '',
  batchDates: ['']
})

const loading = ref(false)
const customerOptions = ref<any[]>([])
const customerSelectOptions = computed(() => {
  return customerOptions.value.map((item: any) => ({
    label: item.name || item.customer_name,
    value: item.id || item.customer_id
  }))
})
const productOptions = ref<any[]>([])
const productSelectOptions = computed(() => {
  const options = productOptions.value.map((item: any) => ({
    label: item.product_name,
    value: item.product_name
  }))
  const defaults = ['双抛片', '单抛片', '毛坯片', '研磨片'].map(name => ({ label: name, value: name }))
  const seen = new Set<string>()
  return [...options, ...defaults].filter(item => {
    const key = String(item.value)
    if (seen.has(key)) return false
    seen.add(key)
    return true
  })
})
const materialNameOptions = [
  { label: '石英', value: '石英' },
  { label: 'BF33', value: 'BF33' },
  { label: '高硼硅', value: '高硼硅' }
]
const processCatalogOptions = ref<any[]>([])
const priceDict = ref<Record<string, number>>({})
const priceFileName = ref('')
const showPriceFileHelp = ref(false)

const goToProcessFlowEntry = () => {
  router.push({ name: 'ProcessFlowEntry' })
}

const rules = reactive<FormRules>({
  orderNo: [{ required: true, message: '请输入生产单号', trigger: 'blur' }],
  customerId: [{ required: true, message: '请选择客户名称', trigger: 'change' }],
  productName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  productType: [{ required: true, message: '请选择材料名称', trigger: 'change' }],
  processId: [{ required: true, message: '请选择工艺流程', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入产品数量', trigger: 'blur' }]
})

const fetchProcessCatalog = async () => {
  try {
    const res = await processCatalogList()
    if (res.code === 200) {
      processCatalogOptions.value = res.data || []
    }
  } catch (error) {
    console.error('获取工艺目录失败:', error)
  }
}

const fetchProductData = async () => {
  try {
    const res = await getProductOptions()
    if (res.code === 200) {
      productOptions.value = res.data || []
    }
  } catch (error) {
    console.error('获取产品列表失败:', error)
  }
}

const handleProductNameChange = (productName: string | number) => {
  const name = String(productName)
  const selectedProduct = productOptions.value.find((item: any) => item.product_name === name)
  if (!selectedProduct) {
    orderForm.specification = ''
    orderForm.processId = ''
    return
  }

  orderForm.productId = selectedProduct.product_id || selectedProduct.id
  orderForm.productName = selectedProduct.product_name || ''
  orderForm.specification = selectedProduct.specification || ''
  orderForm.productType = selectedProduct.product_type || ''
  if (selectedProduct.default_process_code) {
    orderForm.processId = selectedProduct.default_process_code
  }
}

const addBatchDate = () => {
  if (orderForm.batchDates.length < 3) {
    orderForm.batchDates.push('')
  }
}

const removeBatchDate = (index: number) => {
  orderForm.batchDates.splice(index, 1)
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate(async (valid, fields) => {
    if (valid) {
      loading.value = true
      try {
        const selectedProcess = processCatalogOptions.value.find(p => p.process_code === orderForm.processId)
        const customerName = getCustomerName().trim()
        const payload = {
          order_no: orderForm.customerOrderNo || orderForm.orderNo,
          production_no: orderForm.orderNo,
          customer_id: typeof orderForm.customerId === 'number' ? orderForm.customerId : 0,
          customer_name: customerName,
          customer_order_no: orderForm.customerOrderNo,
          customer_material_no: orderForm.customerMaterialNo,
          product_id: orderForm.productId || 0,
          product_name: orderForm.productName,
          specification: orderForm.specification,
          quality_requirement: orderForm.qualityRequirement,
          quantity: orderForm.quantity || 1,
          plan_quantity: orderForm.quantity || 1,
          price: Number(orderForm.unitPrice || 0),
          yield_rate: Number(orderForm.yieldRate || 85),
          start_date: orderForm.startDate || dayjs().format('YYYY-MM-DD'),
          delivery_date: orderForm.batchDates[0] ? dayjs(orderForm.batchDates[0]).format('YYYY-MM-DD') : dayjs().format('YYYY-MM-DD'),
          production_plan_date: orderForm.startDate || (orderForm.batchDates[0] ? dayjs(orderForm.batchDates[0]).format('YYYY-MM-DD') : dayjs().format('YYYY-MM-DD')),
          product_type: orderForm.productType,
          process_id: selectedProcess ? selectedProcess.catalog_id : 1,
          batch_dates: orderForm.batchDates.filter(d => d).map((d, idx) => ({
            batch_no: idx + 1,
            batch_date: dayjs(d).format('YYYY-MM-DD'),
            quantity: Math.floor((orderForm.quantity || 1) / orderForm.batchDates.filter(d => d).length) || 1
          }))
        }

        const res = isEditMode.value && editingOrderId.value
          ? await productionOrderUpdate(editingOrderId.value, payload)
          : await productionOrderCreate(payload)
        if (res.code === 200) {
          ElMessage.success(isEditMode.value ? '订单修改成功' : '订单提交成功')
          if ((res as any).warning) {
            ElMessage.warning((res as any).warning)
          }
          await fetchList()
          resetForm(formEl)
        } else {
          ElMessage.error(res.message || '提交失败')
        }
      } catch (error: any) {
        ElMessage.error(error.message || '提交报错')
      } finally {
        loading.value = false
      }
    } else {
      console.log('error submit!', fields)
    }
  })
}

const resetForm = (formEl: FormInstance | undefined) => {
  if (!formEl) return
  formEl.resetFields()
  isEditMode.value = false
  editingOrderId.value = null
  autoGeneratedOrderNo.value = generateProductionNo(tableData.value)
  orderForm.orderNo = autoGeneratedOrderNo.value
  orderForm.batchDates = ['']
  orderForm.quantity = undefined
  orderForm.startDate = ''
  orderForm.customerId = undefined
  orderForm.customerOrderNo = ''
  orderForm.customerMaterialNo = ''
  orderForm.yieldRate = 85
  orderForm.qualityRequirement = ''
  orderForm.productId = undefined
  orderForm.processId = ''
  orderForm.unitPrice = undefined
}
const queryForm = reactive({
  orderNo: '',
  customerName: '',
  dateRange: [] as string[]
})

// 打印配置
const allColumns = [
  { prop: 'orderNo', label: '生产单号', minWidth: '110', sortable: true },
  { prop: 'customerName', label: '客户名称', minWidth: '90', sortable: true },
  { prop: 'customerOrderNo', label: '客户单号', minWidth: '100', sortable: false },
  { prop: 'productName', label: '产品名称', minWidth: '110', sortable: false },
  { prop: 'specification', label: '规格型号', minWidth: '105', sortable: false },
  { prop: 'productType', label: '材料名称', minWidth: '75', sortable: false },
  { prop: 'processName', label: '工艺流程', minWidth: '130', sortable: false },
  { prop: 'quantity', label: '数量', minWidth: '100', sortable: false },
  { prop: 'batchInfo', label: '分批交付', minWidth: '200', sortable: false },
  { prop: 'orderDate', label: '下单日期', minWidth: '120', sortable: true },
  { prop: 'status', label: '状态', minWidth: '100', sortable: false }
]
const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const currentPage = ref(1)
const pageSize = ref(10)
const total = ref(0)
const showColumnSetting = ref(false)
const showQueryDialog = ref(false)

// 琛ㄦ牸鏁版嵁
const tableData = ref<any[]>([])

const fetchList = async () => {
  loading.value = true
  try {
    const res = await productionOrderList({
      page: currentPage.value,
      pageSize: pageSize.value,
      productionNo: queryForm.orderNo,
      customerName: queryForm.customerName,
      startDate: queryForm.dateRange[0] || '',
      endDate: queryForm.dateRange[1] || ''
    })
    if (res.code === 200) {
      const list = res.data || []
      tableData.value = list.map((item: any) => ({
        ...item,
        orderNo: item.production_no || item.order_no,
        customerName: item.customer_name || item.customer?.customer_name || '未知客户',
        customerOrderNo: item.customer_order_no || '',
        customerId: item.customer_id || item.customer?.customer_id || 0,
        customerMaterialNo: item.customer_material_no || '',
        productName: item.product_name,
        productId: item.product_id || item.product?.product_id || 0,
        startDate: item.start_date ? dayjs(item.start_date).format('YYYY-MM-DD') : '',
        productType: item.product_type,
        processCode: item.process_catalog?.process_code || item.process?.process_code || '',
        unitPrice: Number(item.price || 0),
        yieldRate: Number(item.yield_rate || 85),
        qualityRequirement: item.quality_requirement || '',
        processName: item.process_catalog?.process_code || item.process?.process_code || item.process?.process_name || '暂无工艺',
        orderDate: dayjs(item.entry_time || item.CreatedAt).format('YYYY-MM-DD'),
        batchInfo: (() => {
          const batches = (item.batch_dates || item.BatchDates || []).map((b: any) => {
            const dt = b.batch_date || b.BatchDate
            const qty = b.quantity || b.Quantity
            const dateStr = dt ? dayjs(dt).format('YYYY-MM-DD') : ''
            return qty ? `${dateStr}(${qty})` : dateStr
          })
          return batches.join('、')
        })(),
        batchTags: (() => {
          const batches = (item.batch_dates || item.BatchDates || []).map((b: any) => {
            const dt = b.batch_date || b.BatchDate
            const qty = b.quantity || b.Quantity
            const dateStr = dt ? dayjs(dt).format('YYYY-MM-DD') : ''
            return qty ? `${dateStr}(${qty})` : dateStr
          })
          return batches
        })(),
        status: item.order_status === 'pending' ? '待排产' : (item.order_status === 'pending_material' ? '待料' : (item.order_status === 'completed' ? '已完成' : '生产中'))
      }))
      total.value = Number(res.total || 0)
      if (!isEditMode.value && orderForm.orderNo === autoGeneratedOrderNo.value) {
        autoGeneratedOrderNo.value = generateProductionNo(list)
        orderForm.orderNo = autoGeneratedOrderNo.value
      }
    } else {
      ElMessage.error(res.message || '查询失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '查询报错')
  } finally {
    loading.value = false
  }
}

const fetchCustomerData = async () => {
  try {
    const res = await getCustomerList()
    if (res.code === 200) {
      customerOptions.value = (res.data || []).map((c: any) => ({
        id: c.customer_id || c.id,
        name: c.customer_name || c.name // 兼容不同后端的字段名
      }))
    }
  } catch (error) {
    console.error('鑾峰彇瀹㈡埛鍒楄〃失败:', error)
  }
}

onMounted(() => {
  fetchList()
  fetchCustomerData()
  fetchProcessCatalog()
  fetchProductData()
})

const getCustomerName = () => {
  if (typeof orderForm.customerId === 'number') {
    const it = customerOptions.value.find((i: any) => i.id === orderForm.customerId)
    return it ? it.name : ''
  }
  if (typeof orderForm.customerId === 'string') return orderForm.customerId
  return ''
}

const dictKey = () => {
  const c = getCustomerName().toLowerCase().trim()
  const p = (orderForm.productName || '').toLowerCase().trim()
  const s = (orderForm.specification || '').toLowerCase().trim()
  return `${c}|${p}|${s}`
}

const updatePriceFromFile = () => {
  const key = dictKey()
  if (key && priceDict.value[key] != null) {
    orderForm.unitPrice = Number(priceDict.value[key])
  }
}

const fetchCustomerUnitPrice = async () => {
  const customerName = getCustomerName().trim()
  if (!customerName || !orderForm.productName.trim()) {
    updatePriceFromFile()
    return
  }

  try {
    const res = await customerPriceList({
      customer_name: customerName,
      product_name: orderForm.productName.trim()
    })
    if (res.code === 200) {
      const list = Array.isArray(res.data) ? res.data : []
      const exactItem =
        list.find((item: any) => {
          const sameProductId = Number(item.product_id || 0) > 0 && Number(item.product_id) === Number(orderForm.productId || 0)
          const sameSpec = String(item.specification || '').trim() === orderForm.specification.trim()
          return sameProductId || sameSpec
        }) ||
        list.find((item: any) => String(item.specification || '').trim() === orderForm.specification.trim()) ||
        list[0]

      if (exactItem && exactItem.unit_price != null) {
        orderForm.unitPrice = Number(exactItem.unit_price)
        return
      }
    }
  } catch (error) {
    console.error('鑾峰彇瀹㈡埛获取客户价格失败:', error)
  }

  updatePriceFromFile()
}

const handlePriceFile = async (file: UploadFile) => {
  const f = file.raw
  if (!f) {
    ElMessage.error('未获取到报价文件')
    return
  }

  try {
    const dict = await parsePriceFile(f)
    const count = Object.keys(dict).length
    if (count === 0) {
      priceDict.value = {}
      priceFileName.value = ''
      ElMessage.warning('报价文件中未解析到可用价格，请检查表头和内容')
      return
    }

    priceDict.value = dict
    priceFileName.value = f.name
    updatePriceFromFile()
    ElMessage.success(`报价文件已载入，共 ${count} 条价格`)
  } catch (error: any) {
    priceDict.value = {}
    priceFileName.value = ''
    ElMessage.error(error.message || '报价文件解析失败')
  }
}

watch(() => [orderForm.customerId, orderForm.productId, orderForm.productName, orderForm.specification], () => {
  fetchCustomerUnitPrice()
})

import { useDict, getDictLabel } from '@/utils/dict'

const materialNameOptionsFromDict = useDict('product_type')

const getProductTypeName = (type: string) => {
  return getDictLabel(materialNameOptionsFromDict.value, type, type)
}

const getStatusType = (status: string) => {
  if (status === '已完成') return 'success'
  if (status === '生产中') return 'primary'
  if (status === '待排产') return 'info'
  if (status === '待料') return 'warning'
  return undefined
}

const handleQuery = () => {
  currentPage.value = 1
  fetchList()
}

const handleEdit = (row: any) => {
  isEditMode.value = true
  editingOrderId.value = Number(row.order_id || row.id || 0) || null
  autoGeneratedOrderNo.value = ''

  const batchDates = (row.batch_dates || row.BatchDates || [])
    .map((item: any) => item.batch_date || item.BatchDate || '')
    .filter(Boolean)
    .map((dateText: string) => dayjs(dateText).format('YYYY-MM-DD'))

  Object.assign(orderForm, {
    orderNo: row.production_no || row.orderNo || '',
    customerId: row.customerId || row.customer_name || row.customerName || undefined,
    customerOrderNo: row.customer_order_no || row.customerOrderNo || '',
    customerMaterialNo: row.customer_material_no || row.customerMaterialNo || '',
    productId: row.productId || row.product_id || undefined,
    productName: row.product_name || row.productName || '',
    specification: row.specification || '',
    productType: row.product_type || row.productType || '',
    processId: row.processCode || '',
    unitPrice: Number(row.unitPrice || row.price || 0) || undefined,
    yieldRate: Number(row.yieldRate || row.yield_rate || 85),
    qualityRequirement: row.qualityRequirement || row.quality_requirement || '',
    quantity: Number(row.quantity || 0) || undefined,
    startDate: row.startDate || (row.start_date ? dayjs(row.start_date).format('YYYY-MM-DD') : ''),
    batchDates: batchDates.length > 0
      ? batchDates
      : [row.delivery_date ? dayjs(row.delivery_date).format('YYYY-MM-DD') : '']
  })

  orderFormRef.value?.clearValidate()
  ElMessage.success('已加载到编辑状态：' + (orderForm.orderNo || row.orderNo || ''))
  nextTick(() => {
    formWrapperRef.value?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  })
}

const handleSchedule = (row: any) => {
  const orderNo = row.orderNo || row.production_no || row.order_no
  if (!orderNo) {
    ElMessage.warning('订单号缺失，无法排产')
    return
  }
  router.push({
    name: 'ProductionPlan',
    query: { orderNo }
  })
}

const showStatusDialog = ref(false)
const currentEditId = ref<number | null>(null)
const currentEditStatus = ref('')

const handleEditStatus = (row: any) => {
  if (!row.order_id && !row.id) {
    ElMessage.warning('订单号缺失，无法修改')
    return
  }
  currentEditId.value = row.order_id || row.id
  currentEditStatus.value = row.order_status || 'pending'
  showStatusDialog.value = true
}

const confirmStatusUpdate = async () => {
  if (!currentEditId.value) return
  try {
    const res = await productionOrderUpdate(currentEditId.value, {
      order_status: currentEditStatus.value
    })
    if (res.code === 200) {
      ElMessage.success('状态修改成功')
      showStatusDialog.value = false
      fetchList()
    } else {
      ElMessage.error(res.message || '修改失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '修改报错')
  }
}

const handleQueryDialog = () => {
  handleQuery()
  showQueryDialog.value = false
}

const resetQuery = () => {
  queryForm.orderNo = ''
  queryForm.customerName = ''
  queryForm.dateRange = []
  handleQuery()
}

const handleDelete = async (id: number) => {
  if (!id) return
  try {
    const res = await productionOrderDelete(id)
    if (res.code === 200) {
      ElMessage.success('删除成功')
      fetchList() // 閲嶆柊鍔犺浇鍒楄〃
    } else {
      ElMessage.error(res.message || '删除失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '删除出错')
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  currentPage.value = 1
  fetchList()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  fetchList()
}

const printTable = () => {
  const properties = columns.value.filter(col => col.visible).map(col => ({
    field: col.prop,
    displayName: col.label
  }))

  if (properties.length === 0) {
    ElMessage.warning('请至少选择一列打印')
    return
  }
  
  if (tableData.value.length === 0) {
    ElMessage.warning('娌℃湁鍙墦鍗扮殑鏁版嵁')
    return
  }

  const printData = tableData.value.map(row => {
    const newRow: any = { ...row }
    newRow.productType = getProductTypeName(row.productType)
    newRow.status = row.status
    return newRow
  })

  printJS({
    printable: printData,
    properties: properties,
    type: 'json',
    header: '<h2 style="text-align:center;">订单查询表</h2>',
    gridHeaderStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center; background-color: #f8f8f8;',
    gridStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center;'
  })
}
</script>

<style scoped>
.order-entry-container {
  position: relative;
}

.order-entry-container::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, #50799E 0%, #7da1c2 50%, #50799E 100%);
  border-radius: var(--card-radius, 10px) var(--card-radius, 10px) 0 0;
  opacity: 0;
}

.form-wrapper {
  max-width: 1000px;
  margin-left: 0;
  padding: 0;
}

:deep(.el-card) {
  position: relative;
  overflow: visible;
  border: 1px solid rgba(80, 121, 158, 0.08) !important;
  transition: box-shadow 0.3s ease, border-color 0.3s ease;
}

:deep(.el-card:hover) {
  box-shadow: 0 4px 20px rgba(80, 121, 158, 0.1), 0 1px 4px rgba(0, 0, 0, 0.04) !important;
  border-color: rgba(80, 121, 158, 0.15) !important;
}

:deep(.el-card__body) {
  padding: 28px 32px;
}

.order-entry-container :deep(.page-title) {
  font-size: 20px;
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 24px;
  padding-left: 14px;
  border-left: 4px solid #50799E;
  letter-spacing: 1px;
  position: relative;
}

:deep(.el-form-item__label) {
  font-weight: 600 !important;
  color: #3a4a5c !important;
  font-size: 14px !important;
  letter-spacing: 0.3px;
}

:deep(.el-input__wrapper) {
  border-radius: 8px !important;
  box-shadow: 0 0 0 1px #dcdfe6 inset !important;
  transition: all 0.25s ease !important;
  padding: 4px 12px !important;
}

:deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px #a0c4e8 inset !important;
}

:deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px #50799E inset, 0 0 0 3px rgba(80, 121, 158, 0.1) inset !important;
}

:deep(.el-select .el-input__wrapper) {
  border-radius: 8px !important;
}

:deep(.el-radio__input.is-checked .el-radio__inner) {
  border-color: #50799E;
  background-color: #50799E;
}

:deep(.el-radio__input.is-checked + .el-radio__label) {
  color: #50799E;
  font-weight: 500;
}

:deep(.el-date-editor.el-input__wrapper) {
  border-radius: 8px !important;
}

.batch-date-group {
  margin-bottom: 0;
}

.date-split-field {
  width: 100%;
  padding: 10px;
  border: 1px solid #f5c2c7;
  border-radius: 8px;
  background: #fff5f5;
}

.date-split-title {
  margin-bottom: 8px;
  color: #b42318;
  font-size: 12px;
  font-weight: 600;
}

.batch-list-wrapper {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  width: 100%;
}

.batch-date-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
  width: 100%;
}

.inline-action-field {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
}

.inline-action-field .el-select {
  flex: 1;
}

.inline-action-field :deep(.el-upload) {
  display: flex;
}

.selected-file-name {
  margin-top: 8px;
  color: #606266;
  font-size: 13px;
  line-height: 1.4;
}

.edit-mode-alert {
  margin-bottom: 20px;
}

.price-file-help {
  color: #3a4a5c;
  font-size: 14px;
  line-height: 1.8;
}

.price-file-help p {
  margin: 0 0 10px;
}

.right-actions-wrapper {
  display: flex;
  flex-direction: row;
  justify-content: flex-end;
  gap: 16px;
  align-items: center;
  width: 100%;
}

.action-btn {
  min-width: 110px;
  height: 40px;
  font-size: 14px;
  font-weight: 500;
  border-radius: 8px;
  letter-spacing: 0.5px;
  transition: all 0.25s ease;
}

:deep(.el-button--primary.action-btn) {
  background: linear-gradient(135deg, #50799E 0%, #6a93b8 100%);
  border: none;
  box-shadow: 0 2px 8px rgba(80, 121, 158, 0.3);
}

:deep(.el-button--primary.action-btn:hover) {
  background: linear-gradient(135deg, #4a6f92 0%, #5f88ad 100%);
  box-shadow: 0 4px 14px rgba(80, 121, 158, 0.4);
  transform: translateY(-1px);
}

:deep(.el-button--primary.action-btn:active) {
  transform: translateY(0);
  box-shadow: 0 1px 4px rgba(80, 121, 158, 0.3);
}

:deep(.el-button--primary.is-plain.action-btn) {
  background: rgba(80, 121, 158, 0.06);
  color: #50799E;
  border: 1px solid rgba(80, 121, 158, 0.3);
  box-shadow: none;
}

:deep(.el-button--primary.is-plain.action-btn:hover) {
  background: rgba(80, 121, 158, 0.12);
  color: #4a6f92;
  border-color: #50799E;
}

:deep(.el-button.action-btn:not(.el-button--primary)) {
  color: #606266;
  border-color: #d4d7de;
}

:deep(.el-button.action-btn:not(.el-button--primary):hover) {
  color: #50799E;
  border-color: #a0c4e8;
  background: rgba(80, 121, 158, 0.04);
}

.mt-2 {
  margin-top: 10px;
}

.ml-2 {
  margin-left: 10px;
}

:deep(.el-button--danger.is-circle) {
  transition: all 0.2s ease;
}

:deep(.el-button--danger.is-circle:hover) {
  transform: scale(1.1);
}

.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-title-container :deep(.page-title) {
  margin-bottom: 0;
}

.page-title-container :deep(.el-button) {
  border-radius: 8px;
  font-weight: 500;
  letter-spacing: 0.3px;
  transition: all 0.25s ease;
}

.page-title-container :deep(.el-button--primary) {
  background: linear-gradient(135deg, #50799E 0%, #6a93b8 100%);
  border: none;
  box-shadow: 0 2px 8px rgba(80, 121, 158, 0.25);
}

.page-title-container :deep(.el-button--primary:hover) {
  box-shadow: 0 4px 14px rgba(80, 121, 158, 0.35);
  transform: translateY(-1px);
}

.page-title-container :deep(.el-button--primary.is-plain) {
  background: rgba(80, 121, 158, 0.06);
  color: #50799E;
  border: 1px solid rgba(80, 121, 158, 0.3);
  box-shadow: none;
}

.page-title-container :deep(.el-button--primary.is-plain:hover) {
  background: rgba(80, 121, 158, 0.12);
  border-color: #50799E;
}

.page-title-container :deep(.el-button--success.is-plain) {
  color: #67c23a;
  border-color: rgba(103, 194, 58, 0.4);
  background: rgba(103, 194, 58, 0.06);
}

.page-title-container :deep(.el-button--success.is-plain:hover) {
  background: rgba(103, 194, 58, 0.12);
  border-color: #67c23a;
}

:deep(.el-table) {
  border-radius: 10px;
  overflow: hidden;
  border: 1px solid #ebeef5;
}

:deep(.el-table th.el-table__cell) {
  font-size: 14px;
  font-weight: 600;
  color: #3a4a5c;
  background-color: linear-gradient(180deg, #f8fafc, #f2f5f8) !important;
  background: linear-gradient(180deg, #f8fafc, #f2f5f8) !important;
  border-bottom: 2px solid #e4e7ed;
  letter-spacing: 0.3px;
}

:deep(.el-table td.el-table__cell) {
  font-size: 14px;
  color: #4e5969;
  transition: background-color 0.2s ease;
}

:deep(.el-table--border .el-table__cell) {
  border-right: 1px solid #ebeef5;
}

:deep(.el-table--enable-row-hover .el-table__body tr:hover > td.el-table__cell) {
  background-color: #f0f7ff;
}

:deep(.el-table .el-table__row:hover > td) {
  background-color: #f0f7ff !important;
}

:deep(.el-tag) {
  border-radius: 6px;
  font-weight: 500;
}

:deep(.el-tag--info) {
  color: #606266;
}

:deep(.el-tag--primary) {
  color: #3a5c7a;
}

:deep(.el-tag--success) {
  color: #4a8c2a;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-pagination .el-pager li.is-active) {
  background-color: #50799E;
  color: #fff;
}

:deep(.el-pagination .el-pager li:hover) {
  color: #50799E;
}

:deep(.el-pagination button:hover) {
  color: #50799E;
}

.column-checkbox {
  margin-bottom: 12px;
  padding: 4px 0;
  transition: background-color 0.2s ease;
  border-radius: 6px;
}

.column-checkbox:hover {
  background-color: #f5f7fa;
}

:deep(.el-dialog) {
  border-radius: 12px !important;
}

:deep(.el-dialog__header) {
  border-bottom: 1px solid #f0f0f0;
  padding: 16px 24px !important;
  margin-right: 0;
}

:deep(.el-dialog__title) {
  font-size: 16px;
  font-weight: 600;
  color: #1d2129;
}

:deep(.el-dialog__body) {
  padding: 24px !important;
}

:deep(.dialog-footer) {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

:deep(.dialog-footer .el-button--primary) {
  background: linear-gradient(135deg, #50799E 0%, #6a93b8 100%);
  border: none;
  border-radius: 8px;
}

:deep(.dialog-footer .el-button) {
  border-radius: 8px;
}
</style>
