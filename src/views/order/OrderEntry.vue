<template>
  <div class="order-entry-container">
    <el-card>
      <div class="form-wrapper">
        <div class="page-title">璁㈠崟褰曞叆</div>
        <el-form :model="orderForm" :rules="rules" ref="orderFormRef" label-width="120px" size="large" class="order-form">
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="鐢熶骇鍗曞彿" prop="orderNo">
                <el-input v-model="orderForm.orderNo" placeholder="请输入生产单号" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="瀹㈡埛鍚嶇О" prop="customerId">
                <el-select 
                  v-model="orderForm.customerId" 
                  placeholder="请选择或输入客户名称"
                  style="width: 100%" 
                  filterable 
                  allow-create 
                  default-first-option
                >
                  <el-option
                    v-for="item in customerOptions"
                    :key="item.id"
                    :label="item.name"
                    :value="item.id"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="浜у搧鍚嶇О" prop="productName">
                <el-select
                  v-model="orderForm.productId"
                  placeholder="璇烽€夋嫨浜у搧璧勬枡"
                  style="width: 100%"
                  filterable
                  clearable
                  @change="handleProductChange"
                >
                  <el-option
                    v-for="item in productOptions"
                    :key="item.product_id || item.id"
                    :label="`${item.product_name}${item.specification ? ` / ${item.specification}` : ''}`"
                    :value="item.product_id || item.id"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="瑙勬牸鍨嬪彿" prop="specification">
                <el-input v-model="orderForm.specification" placeholder="请输入规格型号" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="浜у搧绫诲瀷" prop="productType">
                <el-radio-group v-model="orderForm.productType">
                  <el-radio label="double_polished">双抛片</el-radio>
                  <el-radio label="single_polished">单抛片</el-radio>
                  <el-radio label="rough">毛坯片</el-radio>
                </el-radio-group>
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="宸ヨ壓娴佺▼" prop="processId">
                <el-select v-model="orderForm.processId" placeholder="璇烽€夋嫨宸ヨ壓娴佺▼" style="width: 100%" filterable>
                  <el-option
                    v-for="item in processCatalogOptions"
                    :key="item.catalog_id"
                    :label="`${item.process_code} ${item.remark ? '(' + item.remark + ')' : ''}`"
                    :value="item.process_code"
                  />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="鍗曚环">
                <el-input v-model.number="orderForm.unitPrice" type="number" placeholder="鑷姩寮曠敤瀹㈡埛浠锋牸锛屽彲鎵嬪姩淇敼" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="鎶ヤ环鏂囦欢">
                <el-upload :auto-upload="false" :show-file-list="false" accept=".csv,.json" :on-change="handlePriceFile">
                  <el-button>閫夋嫨鎶ヤ环鏂囦欢</el-button>
                </el-upload>
              </el-form-item>
            </el-col>
          </el-row>

          <el-row :gutter="100">
            <el-col :span="12">
              <el-form-item label="浜у搧鏁伴噺" prop="quantity">
                <el-input v-model.number="orderForm.quantity" type="number" placeholder="请输入数量" min="1" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <!-- 鍒嗘壒娆℃棩鏈?-->
              <el-form-item label="鍒嗘壒浜や粯鏃ユ湡" class="batch-date-group">
                <div class="batch-list-wrapper">
                  <div v-for="(_, index) in orderForm.batchDates" :key="index" class="batch-date-item">
                    <el-date-picker
                      v-model="orderForm.batchDates[index]"
                      type="date"
                      placeholder="閫夋嫨鏃ユ湡"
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
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <!-- 灏嗘寜閽粍鏀惧湪鍙充晶鍒?-->
              <el-form-item label=" ">
                <div class="right-actions-wrapper">
                  <el-button type="primary" plain @click="addBatchDate" :disabled="orderForm.batchDates.length >= 3" class="action-btn">
                    + 娣诲姞鎵规
                  </el-button>
                  <el-button type="primary" @click="submitForm(orderFormRef)" class="action-btn">鎻愪氦璁㈠崟</el-button>
                  <el-button @click="resetForm(orderFormRef)" class="action-btn">閲嶇疆琛ㄥ崟</el-button>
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
        <div class="page-title">鐢熶骇鏌ヨ琛ㄦ牸</div>
        <div>
          <el-button type="primary" size="large" @click="showQueryDialog = true">
            <el-icon><Search /></el-icon> 璁㈠崟鏌ヨ
          </el-button>
          <el-button type="success" plain size="large" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 閫夋嫨鎵撳嵃鍒?
          </el-button>
          <el-button type="primary" plain size="large" @click="printTable">
            <el-icon><Printer /></el-icon> 鎵撳嵃褰撳墠鍒?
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
        <!-- 鎿嶄綔鍒?-->
        <el-table-column label="鎿嶄綔" width="100" fixed="right">
          <template #default="scope">
            <el-popconfirm title="确定要删除这条订单吗？" @confirm="handleDelete(scope.row.order_id)">
              <template #reference>
                <el-button type="danger" size="small" :icon="Delete" plain>删除</el-button>
              </template>
            </el-popconfirm>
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

    <!-- 璁㈠崟鏌ヨ寮圭獥 -->
    <el-dialog v-model="showQueryDialog" title="璁㈠崟鏌ヨ" width="600px">
      <el-form :model="queryForm" label-width="100px" class="query-form-dialog">
        <el-form-item label="鐢熶骇鍗曞彿">
          <el-input v-model="queryForm.orderNo" placeholder="请输入生产单号" />
        </el-form-item>
        <el-form-item label="瀹㈡埛鍚嶇О">
          <el-input v-model="queryForm.customerName" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="涓嬪崟鏃ユ湡">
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
          <el-button @click="resetQuery">閲嶇疆</el-button>
          <el-button type="primary" :icon="Search" @click="handleQueryDialog">鏌ヨ</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Delete, Search, Printer, Setting } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { productionOrderCreate, productionOrderList, productionOrderDelete } from '@/api/production'
import { getCustomerList } from '@/api/customer'
import { customerPriceList } from '@/api/customerPrice'
import { processCatalogList } from '@/api/processCatalog'
import { getProductOptions } from '@/api/product'
import dayjs from 'dayjs'
import printJS from 'print-js'

interface OrderForm {
  orderNo: string
  customerId: number | string | undefined // 鍏佽鏄?string (鐢ㄦ埛鑷繁杈撳叆鐨勫鎴峰悕)
  productId: number | undefined
  productName: string
  specification: string
  productType: string
  processId: string
  unitPrice?: number | undefined
  quantity: number | undefined
  batchDates: string[]
}

const orderFormRef = ref<FormInstance>()
const orderForm = reactive<OrderForm>({
  orderNo: '',
  customerId: undefined,
  productId: undefined,
  productName: '',
  specification: '',
  productType: 'double_polished',
  processId: '',
  unitPrice: undefined,
  quantity: undefined,
  batchDates: ['']
})

const loading = ref(false)
const customerOptions = ref<any[]>([])
const productOptions = ref<any[]>([])
const processCatalogOptions = ref<any[]>([])
const priceDict = ref<Record<string, number>>({})

const rules = reactive<FormRules>({
  orderNo: [{ required: true, message: '请输入生产单号', trigger: 'blur' }],
  customerId: [{ required: true, message: '请选择客户名称', trigger: 'change' }],
  productName: [{ required: true, message: '请输入产品名称', trigger: 'blur' }],
  productType: [{ required: true, message: '请选择产品类型', trigger: 'change' }],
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
    console.error('鑾峰彇宸ヨ壓鐩綍澶辫触:', error)
  }
}

const fetchProductData = async () => {
  try {
    const res = await getProductOptions()
    if (res.code === 200) {
      productOptions.value = res.data || []
    }
  } catch (error) {
    console.error('鑾峰彇浜у搧鍒楄〃澶辫触:', error)
  }
}

const handleProductChange = (productId?: number) => {
  const selectedProduct = productOptions.value.find((item: any) => (item.product_id || item.id) === productId)
  if (!selectedProduct) {
    orderForm.productName = ''
    orderForm.specification = ''
    orderForm.productType = 'double_polished'
    orderForm.processId = ''
    return
  }

  orderForm.productName = selectedProduct.product_name || ''
  orderForm.specification = selectedProduct.specification || ''
  orderForm.productType = selectedProduct.product_type || 'double_polished'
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
          order_no: orderForm.orderNo,
          production_no: `PROD-${Date.now()}` ,
          customer_id: typeof orderForm.customerId === 'number' ? orderForm.customerId : 0,
          customer_name: customerName,
          customer_order_no: orderForm.customerOrderNo,
          product_id: orderForm.productId || 0,
          product_name: orderForm.productName,
          specification: orderForm.specification,
          quantity: orderForm.quantity || 1,
          delivery_date: orderForm.batchDates[0] ? dayjs(orderForm.batchDates[0]).format('YYYY-MM-DD') : dayjs().format('YYYY-MM-DD'),
          product_type: orderForm.productType,
          process_id: selectedProcess ? selectedProcess.catalog_id : 1,
          batch_dates: orderForm.batchDates.filter(d => d).map((d, idx) => ({
            batch_no: idx + 1,
            batch_date: dayjs(d).format('YYYY-MM-DD'),
            quantity: Math.floor((orderForm.quantity || 1) / orderForm.batchDates.filter(d => d).length) || 1
          }))
        }

        const res = await productionOrderCreate(payload)
        if (res.code === 200) {
          ElMessage.success('订单提交成功')
          if ((res as any).warning) {
            ElMessage.warning((res as any).warning)
          }
          resetForm(formEl)
          fetchList()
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
  orderForm.batchDates = ['']
  orderForm.quantity = undefined
  orderForm.customerId = undefined
  orderForm.customerOrderNo = ''
  orderForm.productId = undefined
}
const queryForm = reactive({
  orderNo: '',
  customerName: '',
  dateRange: [] as string[]
})

// 鎵撳嵃閰嶇疆
const allColumns = [
  { prop: 'orderNo', label: '鐢熶骇鍗曞彿', minWidth: '110', sortable: true },
  { prop: 'customerName', label: '瀹㈡埛鍚嶇О', minWidth: '90', sortable: true },
  { prop: 'productName', label: '浜у搧鍚嶇О', minWidth: '110', sortable: false },
  { prop: 'specification', label: '瑙勬牸鍨嬪彿', minWidth: '105', sortable: false },
  { prop: 'productType', label: '浜у搧绫诲瀷', minWidth: '75', sortable: false },
  { prop: 'processName', label: '宸ヨ壓娴佺▼', minWidth: '130', sortable: false },
  { prop: 'quantity', label: '鏁伴噺', minWidth: '100', sortable: false },
  { prop: 'batchInfo', label: '鍒嗘壒浜や粯', minWidth: '200', sortable: false },
  { prop: 'orderDate', label: '涓嬪崟鏃ユ湡', minWidth: '120', sortable: true },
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
      orderNo: queryForm.orderNo,
      customerName: queryForm.customerName
      // dateRange 濡傛灉鍚庣鏀寔鐨勮瘽鍙互鍔犱笂
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        ...item,
        orderNo: item.order_no,
        productName: item.product_name,
        productType: item.product_type,
        customerName: item.customer_name || item.customer?.customer_name || '未知客户',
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
        status: item.order_status === 'pending' ? '待排产' : (item.order_status === 'completed' ? '已完成' : '生产中')
      }))
      total.value = tableData.value.length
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
        name: c.customer_name || c.name // 鍏煎涓嶅悓鍚庣鐨勫瓧娈靛悕
      }))
    }
  } catch (error) {
    console.error('鑾峰彇瀹㈡埛鍒楄〃澶辫触:', error)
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
    console.error('鑾峰彇瀹㈡埛浠锋牸澶辫触:', error)
  }

  updatePriceFromFile()
}

const handlePriceFile = (file: any) => {
  const f = file.raw as File
  const reader = new FileReader()
  reader.onload = () => {
    try {
      const text = String(reader.result || '')
      if (f.name.endsWith('.json')) {
        const obj = JSON.parse(text)
        priceDict.value = obj || {}
      } else {
        const lines = text.split(/\r?\n/).filter(l => l.trim())
        if (lines.length === 0) {
          priceDict.value = {}
          return
        }
        const firstLine = lines[0]
        if (!firstLine) {
          priceDict.value = {}
          return
        }
        const header = firstLine.split(',').map(h => h.trim().toLowerCase())
        const idxC = header.indexOf('customer')
        const idxP = header.indexOf('product_name')
        const idxS = header.indexOf('specification')
        const idxPrice = header.indexOf('price')
        const dict: Record<string, number> = {}
        for (let i = 1; i < lines.length; i++) {
          const cols = (lines[i] || '').split(',')
          const c = (cols[idxC] || '').toLowerCase().trim()
          const p = (cols[idxP] || '').toLowerCase().trim()
          const s = (cols[idxS] || '').toLowerCase().trim()
          const key = `${c}|${p}|${s}`
          const price = Number(cols[idxPrice] || 0)
          if (key) dict[key] = price
        }
        priceDict.value = dict
      }
      updatePriceFromFile()
      ElMessage.success('报价文件已载入')
    } catch (e: any) {
      ElMessage.error('报价文件解析失败')
    }
  }
  reader.readAsText(f)
}

watch(() => [orderForm.customerId, orderForm.productId, orderForm.productName, orderForm.specification], () => {
  fetchCustomerUnitPrice()
})

const getProductTypeName = (type: string) => {
  const map: Record<string, string> = {
    'double_polished': '双抛片',
    'single_polished': '单抛片',
    'rough': '毛坯片'
  }
  return map[type] || type
}

const getStatusType = (status: string) => {
  if (status === '已完成') return 'success'
  if (status === '生产中') return 'primary'
  if (status === '待排产') return 'info'
  return undefined
}

const handleQuery = () => {
  currentPage.value = 1
  fetchList()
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
      ElMessage.success('鍒犻櫎鎴愬姛')
      fetchList() // 閲嶆柊鍔犺浇鍒楄〃
    } else {
      ElMessage.error(res.message || '鍒犻櫎澶辫触')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '鍒犻櫎鎶ラ敊')
  }
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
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
  /* 绉婚櫎灞€閮ㄨ儗鏅拰padding锛屼氦鐢卞叏灞€鎺у埗 */
}

.form-wrapper {
  max-width: 1000px; /* 闄愬埗涓€涓嬫渶澶у搴﹂槻姝㈠叏灞忔椂杈撳叆妗嗚繃闀?*/
  margin-left: 0;
  padding: 0px 0;
}

/* 绉婚櫎 OrderEntry.vue 閲屽師鏈鏍囬棰濆鐨勫鐞嗭紝瀹屽叏浜ょ粰鍏ㄥ眬鏍峰紡 */



.batch-date-group {
  margin-bottom: 0; /* 璁╂坊鍔犳壒娆℃寜閽拰涓嬫柟鎿嶄綔鍖虹殑闂磋窛鏇寸揣鍑?*/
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

.right-actions-wrapper {
  display: flex;
  flex-direction: row;
  justify-content: flex-end; /* 灏嗘寜閽潬鍙冲榻?*/
  gap: 20px;
  align-items: center;
  width: 100%;
}

.action-btn {
  /* 鍘绘帀 flex: 1锛屾仮澶嶅浐瀹氬搴︼紝璁╂寜閽ぇ灏忎繚鎸佷竴鑷?*/
  width: 120px;
  height: 40px;
  font-size: 14px;
}

.mt-2 {
  margin-top: 10px;
}

.ml-2 {
  margin-left: 10px;
}

/* ================= 璁㈠崟鏌ヨ閮ㄥ垎鏍峰紡 ================= */

.form-actions-inline {
  display: flex;
  justify-content: flex-start;
  align-items: center;
  gap: 15px;
  width: 100%;
}

/* 琛ㄦ牸澶撮儴鍜屽唴瀹瑰瓧浣撳姞澶у姞绮?*/
:deep(.el-table th.el-table__cell) {
  font-size: 16px;
  font-weight: bold;
  color: #333;
}
:deep(.el-table td.el-table__cell) {
  font-size: 15px;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
.column-checkbox {
  margin-bottom: 10px;
}
</style>
