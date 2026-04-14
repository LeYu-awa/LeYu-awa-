<template>
  <div class="process-flow-container">
    <el-card>
      <div class="page-title-container">
        <div class="page-title">生产工艺流程录入</div>
        <div class="header-actions">
          <el-button type="success" plain size="large" @click="showColumnSetting = true">
            <el-icon><Setting /></el-icon> 选择打印列
          </el-button>
          <el-button type="primary" plain size="large" @click="printTable">
            <el-icon><Printer /></el-icon> 打印当前列
          </el-button>
          <el-button type="primary" size="large" @click="handleAdd">
            <el-icon><Plus /></el-icon> 新增工艺流程
          </el-button>
        </div>
      </div>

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
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
      <!-- #606266 -->
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :fixed="col.fixed"
          />
        </template>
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

    <!-- 列设置弹窗 -->
    <el-dialog v-model="showColumnSetting" title="表格列设置" width="600px">
      <el-checkbox-group v-model="visibleColumns">
        <el-row :gutter="20">
          <el-col :span="8" v-for="col in allColumns" :key="col.prop" class="column-checkbox">
            <el-checkbox :label="col.prop">{{ col.label }}</el-checkbox>
          </el-col>
        </el-row>
      </el-checkbox-group>
    </el-dialog>

    <!-- 新增/编辑弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="900px"
      top="5vh"
    >
      <el-form :model="form" label-width="150px" class="dialog-form">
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
            <el-form-item label="产品名称">
              <el-input v-model="form.productName" placeholder="如 BF33双抛光片-样品A" />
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
          <el-button v-if="isEditMode" type="success" plain @click="handleSaveAs">另存为</el-button>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSave">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import { Plus, Search, Setting, Printer } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { processList, processCreate, processUpdate, processDelete } from '@/api/process'
import printJS from 'print-js'
import { paramTemplateReplace } from '@/api/processParams'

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
const total = ref(0)
const loading = ref(false)

const showColumnSetting = ref(false)

// 表格数据
const tableData = ref<any[]>([])

// 所有列定义
const allColumns = [
  { prop: 'processCode', label: '工艺编号', width: '120', fixed: 'left' },
  { prop: 'materialCode', label: '我司物料编码', width: '150' },
  { prop: 'productType', label: '产品类型', width: '150' },
  { prop: 'productName', label: '产品名称', width: '150' },
  { prop: 'customer', label: '客户', width: '100' },
  { prop: 'customerMaterialNo', label: '客户物料号', width: '150' },
  { prop: 'spec', label: '规格', width: '150' },
  { prop: 'supplier', label: '供应商', width: '100' },
  { prop: 'incomingSize', label: '来料尺寸', width: '100' },
  { prop: 'cutting', label: '开料', width: '100' },
  { prop: 'cuttingTolerance', label: '开料公差', width: '100' },
  { prop: 'shaping', label: '整形', width: '100' },
  { prop: 'shapingTolerance', label: '整形公差', width: '100' },
  { prop: 'rounding', label: '滚圆', width: '100' },
  { prop: 'roundingTolerance', label: '滚圆公差', width: '100' },
  { prop: 'carving', label: '精雕', width: '100' },
  { prop: 'carvingTolerance', label: '精雕公差', width: '100' },
  { prop: 'wireCuttingSpec', label: '线切割(投入)规格', width: '150' },
  { prop: 'grindingSpec', label: '研磨规格', width: '120' },
  { prop: 'grindingThickness', label: '研磨中心厚度', width: '120' },
  { prop: 'grindingTolerance', label: '研磨公差', width: '100' },
  { prop: 'roughPolishingSpec', label: '粗抛规格', width: '120' },
  { prop: 'polishingThickness', label: '抛光中心厚度', width: '120' },
  { prop: 'roughPolishingTolerance', label: '粗抛公差', width: '100' },
  { prop: 'finePolishingSpec', label: '精抛规格', width: '120' },
  { prop: 'finePolishingThickness', label: '精抛中心厚度', width: '120' },
  { prop: 'finePolishingTolerance', label: '精抛公差', width: '100' }
]

const visibleColumns = ref(allColumns.map(c => c.prop))

const columns = computed(() => {
  return allColumns.map(col => ({
    ...col,
    visible: visibleColumns.value.includes(col.prop)
  }))
})

const fetchList = async () => {
  loading.value = true
  try {
    const res = await processList({
      process_code: queryForm.processCode,
      material_code: queryForm.materialCode,
      product_type: queryForm.productType,
      customer: queryForm.customer,
      specification: queryForm.spec
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map((item: any) => ({
        id: item.process_id,
        processCode: item.process_code || '',
        materialCode: item.material_code || '',
        productType: item.product_type || '',
        productName: item.product_name || '',
        customer: item.customer || '',
        customerMaterialNo: item.customer_material_no || '',
        spec: item.specification || '',
        supplier: item.supplier || '',
        incomingSize: item.incoming_size || '',
        cutting: item.cutting || '',
        cuttingTolerance: item.cutting_tolerance || '',
        shaping: item.shaping || '',
        shapingTolerance: item.shaping_tolerance || '',
        rounding: item.rounding || '',
        roundingTolerance: item.rounding_tolerance || '',
        carving: item.engraving || '',
        carvingTolerance: item.engraving_tolerance || '',
        wireCuttingSpec: item.wire_cut_spec || '',
        grindingSpec: item.grinding_spec || '',
        grindingThickness: item.grinding_center_thickness || '',
        grindingTolerance: item.grinding_tolerance || '',
        roughPolishingSpec: item.rough_polish_spec || '',
        polishingThickness: item.polishing_center_thickness || '',
        roughPolishingTolerance: item.rough_polish_tolerance || '',
        finePolishingSpec: item.fine_polish_spec || '',
        finePolishingThickness: item.fine_polish_center_thickness || '',
        finePolishingTolerance: item.fine_polish_tolerance || ''
      }))
      total.value = tableData.value.length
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

// 弹窗相关
const dialogVisible = ref(false)
const dialogTitle = ref('新增工艺流程')
const originalProcessCode = ref('')
const form = reactive({
  id: null as number | null,
  processCode: '',
  materialCode: '',
  productType: '',
  productName: '',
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
const isEditMode = computed(() => typeof form.id === 'number' && form.id > 0)

const resetForm = () => {
  Object.keys(form).forEach(key => (form as any)[key] = '')
  form.id = null
  originalProcessCode.value = ''
}

const buildPayload = () => ({
  process_code: form.processCode,
  material_code: form.materialCode,
  product_name: form.productName,
  product_type: form.productType,
  customer: form.customer,
  customer_material_no: form.customerMaterialNo,
  specification: form.spec,
  supplier: form.supplier,
  incoming_size: form.incomingSize,
  cutting: form.cutting,
  cutting_tolerance: form.cuttingTolerance,
  shaping: form.shaping,
  shaping_tolerance: form.shapingTolerance,
  rounding: form.rounding,
  rounding_tolerance: form.roundingTolerance,
  engraving: form.carving,
  engraving_tolerance: form.carvingTolerance,
  wire_cut_spec: form.wireCuttingSpec,
  grinding_spec: form.grindingSpec,
  grinding_center_thickness: form.grindingThickness,
  grinding_tolerance: form.grindingTolerance,
  rough_polish_spec: form.roughPolishingSpec,
  polishing_center_thickness: form.polishingThickness,
  rough_polish_tolerance: form.roughPolishingTolerance,
  fine_polish_spec: form.finePolishingSpec,
  fine_polish_center_thickness: form.finePolishingThickness,
  fine_polish_tolerance: form.finePolishingTolerance
})

const handleSearch = () => {
  currentPage.value = 1
  fetchList()
}

const handleAdd = () => {
  dialogTitle.value = '新增工艺流程'
  resetForm()
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogTitle.value = '编辑工艺流程'
  Object.assign(form, row)
  originalProcessCode.value = row.processCode || ''
  dialogVisible.value = true
}

const handleDelete = (row: any) => {
  ElMessageBox.confirm('确认删除该工艺流程吗？', '提示', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      const res = await processDelete(row.id)
      if (res.code === 200) {
        ElMessage.success('删除成功')
        fetchList()
      } else {
        ElMessage.error(res.message || '删除失败')
      }
    } catch (error: any) {
      ElMessage.error(error.message || '删除报错')
    }
  })
}

const handleSave = async () => {
  if (!form.processCode || !form.materialCode) {
    ElMessage.warning('工艺编码和物料编码为必填项')
    return
  }
  
  const payload = {
    process_code: form.processCode,
    material_code: form.materialCode,
    product_name: form.productName,
    product_type: form.productType,
    customer: form.customer,
    customer_material_no: form.customerMaterialNo,
    specification: form.spec,
    supplier: form.supplier,
    incoming_size: form.incomingSize,
    cutting: form.cutting,
    cutting_tolerance: form.cuttingTolerance,
    shaping: form.shaping,
    shaping_tolerance: form.shapingTolerance,
    rounding: form.rounding,
    rounding_tolerance: form.roundingTolerance,
    engraving: form.carving,
    engraving_tolerance: form.carvingTolerance,
    wire_cut_spec: form.wireCuttingSpec,
    grinding_spec: form.grindingSpec,
    grinding_center_thickness: form.grindingThickness,
    grinding_tolerance: form.grindingTolerance,
    rough_polish_spec: form.roughPolishingSpec,
    polishing_center_thickness: form.polishingThickness,
    rough_polish_tolerance: form.roughPolishingTolerance,
    fine_polish_spec: form.finePolishingSpec,
    fine_polish_center_thickness: form.finePolishingThickness,
    fine_polish_tolerance: form.finePolishingTolerance
  }

  try {
    let res: any
    if (form.id) {
      res = await processUpdate(form.id, payload)
    } else {
      res = await processCreate(payload)
    }
    
    if (res.code === 200) {
      ElMessage.success('保存成功')
      dialogVisible.value = false
      try {
        const templates = buildParamTemplatesFromForm()
        if (templates.length > 0) {
          await paramTemplateReplace({ process_code: form.processCode, templates })
        }
      } catch (_) {}
      fetchList()
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  }
}

const handleSaveAs = async () => {
  if (!isEditMode.value) {
    ElMessage.warning('当前只有编辑已有工艺流程时才能另存为')
    return
  }

  if (!form.processCode || !form.materialCode) {
    ElMessage.warning('请填写工艺编号和我司物料编码')
    return
  }

  if (form.processCode === originalProcessCode.value) {
    ElMessage.warning('另存为前请先修改工艺编号，避免覆盖原工艺流程')
    return
  }

  try {
    const payload = buildPayload()
    const res: any = await processCreate(payload)
    if (res.code === 200) {
      ElMessage.success('另存成功')
      dialogVisible.value = false
      try {
        const templates = buildParamTemplatesFromForm()
        if (templates.length > 0) {
          await paramTemplateReplace({ process_code: form.processCode, templates })
        }
      } catch (_) {}
      fetchList()
    } else {
      ElMessage.error(res.message || '另存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '另存失败')
  }
}

const printTable = () => {
  const properties = columns.value.filter(col => col.visible).map(col => ({
    field: col.prop,
    displayName: col.label
  }))

  if (properties.length === 0) {
    ElMessage.warning('请至少选择一列进行打印')
    return
  }

  if (tableData.value.length === 0) {
    ElMessage.warning('没有可打印的数据')
    return
  }

  printJS({
    printable: tableData.value,
    properties: properties,
    type: 'json',
    header: '<h2 style="text-align:center;">生产工艺流程表</h2>',
    gridHeaderStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center; background-color: #f8f8f8;',
    gridStyle: 'border: 1px solid #ccc; padding: 8px; text-align: center;'
  })
}

const handleSizeChange = (val: number) => {
  pageSize.value = val
  fetchList()
}

const handleCurrentChange = (val: number) => {
  currentPage.value = val
  fetchList()
}

const buildParamTemplatesFromForm = () => {
  const t: Array<{ step_name: string; param_name: string; param_field: string; param_type: string; param_unit?: string; is_required?: boolean; sort_order?: number; default_value?: string }> = []
  let order = 1
  const add = (step: string, name: string, field: string, type: string, unit?: string, def?: string, req?: boolean) => {
    t.push({ step_name: step, param_name: name, param_field: field, param_type: type, param_unit: unit || '', is_required: req ?? true, sort_order: order++, default_value: def || '' })
  }
  // 开料
  add('开料', '开料公差', 'cutting_tolerance', 'text', 'mm', form.cuttingTolerance || '')
  add('开料', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('开料', '光洁度', 'glossiness', 'text', '', '')
  // 整形
  add('整形', '整形公差', 'shaping_tolerance', 'text', 'mm', form.shapingTolerance || '')
  add('整形', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('整形', '光洁度', 'glossiness', 'text', '', '')
  // 滚圆
  add('滚圆', '滚圆公差', 'rounding_tolerance', 'text', 'mm', form.roundingTolerance || '')
  add('滚圆', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('滚圆', '光洁度', 'glossiness', 'text', '', '')
  // 精雕
  add('精雕', '精雕公差', 'engraving_tolerance', 'text', 'mm', form.carvingTolerance || '')
  add('精雕', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('精雕', '光洁度', 'glossiness', 'text', '', '')
  // 线切割
  add('线切割', '线切割(投入)规格', 'wire_cut_spec', 'text', 'mm', form.wireCuttingSpec || '')
  add('线切割', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('线切割', '光洁度', 'glossiness', 'text', '', '')
  // 研磨
  add('研磨', '研磨规格', 'grinding_spec', 'text', 'mm', form.grindingSpec || '')
  add('研磨', '中心厚度', 'grinding_center_thickness', 'number', 'mm', form.grindingThickness || '')
  add('研磨', '研磨公差', 'grinding_tolerance', 'text', 'mm', form.grindingTolerance || '')
  add('研磨', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('研磨', '光洁度', 'glossiness', 'text', '', '')
  // 粗抛
  add('粗抛', '粗抛规格', 'rough_polish_spec', 'text', 'mm', form.roughPolishingSpec || '')
  add('粗抛', '粗抛公差', 'rough_polish_tolerance', 'text', 'mm', form.roughPolishingTolerance || '')
  add('粗抛', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('粗抛', '光洁度', 'glossiness', 'text', '', '')
  // 精抛
  add('精抛', '精抛规格', 'fine_polish_spec', 'text', 'mm', form.finePolishingSpec || '')
  add('精抛', '精抛中心厚度', 'fine_polish_center_thickness', 'number', 'mm', form.finePolishingThickness || '')
  add('精抛', '精抛公差', 'fine_polish_tolerance', 'text', 'mm', form.finePolishingTolerance || '')
  add('精抛', '粗糙度', 'roughness', 'text', 'Ra', '')
  add('精抛', '光洁度', 'glossiness', 'text', '', '')
  return t
}
</script>

<style scoped>
.process-flow-container {
  /* 移除局部 padding/margin，交由全局控制 */
}
.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}
.page-title {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  padding-left: 12px;
  border-left: 4px solid #409EFF;
}
.header-actions {
  display: flex;
  gap: 12px;
}
.query-area {
  background-color: #f8f9fa;
  padding: 24px;
  border-radius: 8px;
  margin-bottom: 24px;
  box-shadow: 0 2px 12px 0 rgba(0,0,0,0.05);
}
:deep(.el-form-item__label) {
  font-weight: bold;
  font-size: 15px;
}
:deep(.el-table) {
  font-size: 15px;
}
:deep(.el-table .cell) {
  line-height: 28px;
}
.pagination-container {
  margin-top: 24px;
  display: flex;
  justify-content: flex-end;
}
.ml-10 {
  margin-left: 10px;
}
.column-checkbox {
  margin-bottom: 10px;
}
:deep(.dialog-form .el-form-item) {
  margin-bottom: 18px;
}
:deep(.dialog-form .el-form-item__label) {
  white-space: nowrap;
  word-break: keep-all;
  padding-right: 16px;
}
:deep(.dialog-form .el-form-item__content) {
  min-width: 0;
}
</style>
