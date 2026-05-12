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
            <el-icon><Plus /></el-icon> 一体化新增工艺编码
          </el-button>
        </div>
      </div>

      <div class="process-integrated-banner">
        <div class="banner-title">双抛片工艺一页录入</div>
        <div class="banner-desc">适合相近产线快速复用：先复制已有工艺，再微调少量路线和参数，最后保存或另存为新工艺。</div>
        <div class="banner-steps">
          <div class="banner-step">1 选择相近工艺</div>
          <div class="banner-step">2 微调路线/参数</div>
          <div class="banner-step">3 保存或另存</div>
        </div>
      </div>

      <div class="quick-action-panel">
        <el-button type="primary" size="large" @click="handleAdd">新建空白工艺</el-button>
        <el-button type="warning" size="large" plain @click="handleQuickReuse">复用相近工艺</el-button>
        <el-button type="success" size="large" plain @click="handleQuickImport">批量导入路线</el-button>
        <span class="quick-tip">操作建议：复用相近工艺 → 微调路线/参数 → 另存为新工艺</span>
      </div>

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
      width="1180px"
      top="5vh"
    >
      <el-tabs v-model="activeTab" class="process-tabs">
        <el-tab-pane label="1 基础信息" name="base">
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
        </el-tab-pane>
        <el-tab-pane label="2 工艺路线" name="route">
          <div class="route-guide-box">
            <div class="route-guide-title">路线多、相近工艺多时，推荐先引用已有工艺路线，再微调后保存或另存。</div>
            <div class="route-copy-row">
              <el-input v-model="routeCopyForm.sourceProcessCode" placeholder="输入相近的源工艺编码" style="width: 260px" />
              <el-button type="warning" plain @click="loadRouteFromProcess">引用相近工艺</el-button>
              <el-switch v-model="routeCopyForm.copyParams" active-text="同时引用参数" inactive-text="只引用路线" />
            </div>
          </div>
          <div class="tab-toolbar route-toolbar">
            <el-button type="primary" plain @click="generateRoutesFromBase">从基础参数生成路线</el-button>
            <el-button type="primary" @click="addRouteRow">添加工序</el-button>
            <el-upload
              ref="routeImportUploadRef"
              accept=".xlsx,.xls"
              :auto-upload="false"
              :show-file-list="false"
              :on-change="handleRouteImportFileChange"
            >
              <el-button type="success" plain :loading="routeImporting">Excel导入路线</el-button>
            </el-upload>
            <el-button plain @click="downloadRouteImportTemplate">下载路线模板</el-button>
          </div>
          <el-table :data="routeRows" border style="width: 100%">
            <el-table-column label="工序序号" width="130">
              <template #default="scope">
                <el-input v-model.number="scope.row.stepNo" type="number" />
              </template>
            </el-table-column>
            <el-table-column label="工序名称" min-width="180">
              <template #default="scope">
                <el-input v-model="scope.row.stepName" />
              </template>
            </el-table-column>
            <el-table-column label="工序组" min-width="180">
              <template #default="scope">
                <el-select v-model="scope.row.stepGroup" filterable allow-create default-first-option style="width: 100%">
                  <el-option v-for="g in stepGroupOptions" :key="g" :label="g" :value="g" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="100">
              <template #default="scope">
                <el-button type="danger" link @click="deleteRouteRow(scope.$index)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-tab-pane>
        <el-tab-pane label="3 工艺参数" name="param">
          <div class="param-guide-box">
            <div class="route-guide-title">先从路线生成参数模板，再按工序填写关键参数；复杂参数可在下方明细表微调。</div>
          </div>
          <div class="tab-toolbar">
            <el-button type="primary" plain @click="generateTemplatesFromBase">从基础参数生成模板</el-button>
            <el-button type="success" plain @click="generateTemplatesFromRoute">按当前路线生成参数</el-button>
            <el-button type="primary" @click="addParamTemplateRow">添加参数</el-button>
          </div>
          <div v-if="groupedParamTemplates.length" class="param-group-panel">
            <div v-for="group in groupedParamTemplates" :key="group.stepName" class="param-step-card">
              <div class="param-step-title">{{ group.stepName }}</div>
              <el-row :gutter="12">
                <el-col v-for="tpl in group.templates" :key="`${tpl.step_name}:${tpl.param_field}`" :span="8">
                  <el-form-item :label="tpl.param_name" label-width="110px">
                    <el-input
                      v-if="tpl.param_type !== 'select'"
                      v-model="paramValueMap[getParamKey(tpl)]"
                      :type="tpl.param_type === 'number' ? 'number' : 'text'"
                      :placeholder="tpl.param_unit || ''"
                    />
                    <el-select v-else v-model="paramValueMap[getParamKey(tpl)]" filterable allow-create default-first-option style="width: 100%">
                      <el-option v-for="opt in parseParamOptions(tpl.options)" :key="opt" :label="opt" :value="opt" />
                    </el-select>
                  </el-form-item>
                </el-col>
              </el-row>
            </div>
          </div>
          <el-empty v-else description="暂无参数，请先生成或添加参数" />
          <el-collapse class="param-detail-collapse">
            <el-collapse-item title="高级设置：参数模板明细维护" name="detail">
              <el-table :data="paramTemplates" border style="width: 100%">
            <el-table-column label="工序" width="150">
              <template #default="scope">
                <el-select v-model="scope.row.step_name" filterable allow-create default-first-option style="width: 100%">
                  <el-option v-for="step in routeStepOptions" :key="step" :label="step" :value="step" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="参数名称" min-width="150">
              <template #default="scope">
                <el-input v-model="scope.row.param_name" />
              </template>
            </el-table-column>
            <el-table-column label="参数字段" min-width="150">
              <template #default="scope">
                <el-input v-model="scope.row.param_field" />
              </template>
            </el-table-column>
            <el-table-column label="类型" width="120">
              <template #default="scope">
                <el-select v-model="scope.row.param_type" style="width: 100%">
                  <el-option label="文本" value="text" />
                  <el-option label="数字" value="number" />
                  <el-option label="下拉" value="select" />
                </el-select>
              </template>
            </el-table-column>
            <el-table-column label="单位" width="100">
              <template #default="scope">
                <el-input v-model="scope.row.param_unit" />
              </template>
            </el-table-column>
            <el-table-column label="默认值" width="130">
              <template #default="scope">
                <el-input v-model="scope.row.default_value" />
              </template>
            </el-table-column>
            <el-table-column label="实际值" width="150">
              <template #default="scope">
                <el-input v-model="paramValueMap[getParamKey(scope.row)]" />
              </template>
            </el-table-column>
            <el-table-column label="必填" width="80">
              <template #default="scope">
                <el-switch v-model="scope.row.is_required" />
              </template>
            </el-table-column>
            <el-table-column label="操作" width="90">
              <template #default="scope">
                <el-button type="danger" link @click="deleteParamTemplateRow(scope.$index)">删除</el-button>
              </template>
            </el-table-column>
              </el-table>
            </el-collapse-item>
          </el-collapse>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <span class="dialog-footer">
          <el-button v-if="isEditMode" type="success" plain @click="handleSaveAs">另存为新工艺</el-button>
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="handleSave">保存当前工艺</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import type { UploadInstance, UploadRawFile } from 'element-plus'
import { Plus, Search, Setting, Printer } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { processList, processCreate, processUpdate, processDelete } from '@/api/process'
import { processStepsList } from '@/api/processRoute'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'
import printJS from 'print-js'

type RouteRow = { stepNo: number; stepName: string; stepGroup: string }
type ParamTemplateRow = {
  step_name: string
  param_name: string
  param_field: string
  param_type: string
  param_unit?: string
  is_required?: boolean
  sort_order?: number
  default_value?: string
  options?: string
}
type ParamValueRow = { step_name: string; param_field: string; param_value: string; param_unit?: string }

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
        finePolishingTolerance: item.fine_polish_tolerance || '',
        routes: item.routes || [],
        param_templates: item.param_templates || [],
        param_values: item.param_values || []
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
const activeTab = ref('base')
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
const routeRows = ref<RouteRow[]>([])
const paramTemplates = ref<ParamTemplateRow[]>([])
const paramValueMap = reactive<Record<string, string>>({})
const routeImportUploadRef = ref<UploadInstance>()
const routeImporting = ref(false)
const routeCopyForm = reactive({ sourceProcessCode: '', copyParams: true })
const stepGroupOptions = ref<string[]>(['开料组', '整形组', '滚圆组', '精雕组', '线切割组', '研磨组', '抛光组', '清洗组'])

const routeStepOptions = computed(() => routeRows.value.map(row => row.stepName).filter(Boolean))

const getParamKey = (item: Pick<ParamTemplateRow, 'step_name' | 'param_field'>) => `${item.step_name}::${item.param_field}`

const fillParamData = (templates: any[], values: any[] = []) => {
  paramTemplates.value = Array.isArray(templates)
    ? templates.map((item: any, index: number) => ({
        step_name: item.step_name || '',
        param_name: item.param_name || '',
        param_field: item.param_field || '',
        param_type: item.param_type || 'text',
        param_unit: item.param_unit || '',
        is_required: item.is_required ?? true,
        sort_order: item.sort_order || index + 1,
        default_value: item.default_value || '',
        options: item.options || ''
      }))
    : []
  Object.keys(paramValueMap).forEach(key => delete paramValueMap[key])
  paramTemplates.value.forEach(item => {
    paramValueMap[getParamKey(item)] = item.default_value || ''
  })
  if (Array.isArray(values)) {
    values.forEach((item: any) => {
      const key = `${item.step_name || item.stepName || ''}::${item.param_field || item.paramField || ''}`
      paramValueMap[key] = item.param_value || item.paramValue || ''
    })
  }
}

const groupedParamTemplates = computed(() => {
  const map = new Map<string, ParamTemplateRow[]>()
  paramTemplates.value.forEach(item => {
    const step = item.step_name || '未分组'
    if (!map.has(step)) map.set(step, [])
    map.get(step)!.push(item)
  })
  return Array.from(map.entries()).map(([stepName, templates]) => ({ stepName, templates }))
})

const buildParamValues = (): ParamValueRow[] => {
  return paramTemplates.value
    .filter(item => item.step_name && item.param_field)
    .map(item => ({
      step_name: item.step_name,
      param_field: item.param_field,
      param_value: paramValueMap[getParamKey(item)] ?? item.default_value ?? '',
      param_unit: item.param_unit || ''
    }))
}

const addRouteRow = () => {
  routeRows.value.push({ stepNo: routeRows.value.length + 1, stepName: '', stepGroup: '' })
}

const deleteRouteRow = (index: number) => {
  routeRows.value.splice(index, 1)
}

const applyRouteRows = (routes: any[]) => {
  routeRows.value = routes
    .map((item: any, index: number) => ({
      stepNo: Number(item.sequence ?? item.stepNo ?? index + 1),
      stepName: String(item.step_name ?? item.stepName ?? '').trim(),
      stepGroup: String(item.step_group ?? item.stepGroup ?? '').trim()
    }))
    .filter(item => item.stepNo > 0 && item.stepName)
  routeRows.value.forEach(row => {
    if (row.stepGroup && !stepGroupOptions.value.includes(row.stepGroup)) {
      stepGroupOptions.value.push(row.stepGroup)
    }
  })
}

const loadRouteFromProcess = async () => {
  if (!routeCopyForm.sourceProcessCode) {
    ElMessage.warning('请输入要引用的源工艺编码')
    return
  }
  try {
    const res: any = await processStepsList(routeCopyForm.sourceProcessCode)
    if (res.code === 200 && Array.isArray(res.data) && res.data.length > 0) {
      applyRouteRows(res.data)
      if (routeCopyForm.copyParams) {
        const source = tableData.value.find(item => item.processCode === routeCopyForm.sourceProcessCode)
        if (source) {
          fillParamData(source.param_templates || [], source.param_values || [])
        }
      }
      ElMessage.success('已引用相近工艺，可在当前页面微调后保存或另存')
    } else {
      ElMessage.warning('未找到该工艺编码的路线')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '引用路线失败')
  }
}

const downloadRouteImportTemplate = async () => {
  const workbook = new ExcelJS.Workbook()
  const routeSheet = workbook.addWorksheet('路线')
  routeSheet.columns = [
    { header: '工序序号', key: 'sequence', width: 12 },
    { header: '工序名称', key: 'step_name', width: 20 },
    { header: '工序组', key: 'step_group', width: 20 }
  ]
  routeSheet.addRows([
    { sequence: 1, step_name: '开料', step_group: '开料组' },
    { sequence: 2, step_name: '研磨', step_group: '研磨组' },
    { sequence: 3, step_name: '粗抛', step_group: '抛光组' },
    { sequence: 4, step_name: '精抛', step_group: '抛光组' },
    { sequence: 5, step_name: '清洗', step_group: '清洗组' }
  ])
  routeSheet.getRow(1).font = { bold: true }

  const paramSheet = workbook.addWorksheet('参数')
  paramSheet.columns = [
    { header: '工序名称', key: 'step_name', width: 20 },
    { header: '参数名称', key: 'param_name', width: 20 },
    { header: '参数字段', key: 'param_field', width: 24 },
    { header: '参数类型', key: 'param_type', width: 12 },
    { header: '单位', key: 'param_unit', width: 10 },
    { header: '默认值', key: 'default_value', width: 16 },
    { header: '实际值', key: 'param_value', width: 16 },
    { header: '是否必填', key: 'is_required', width: 12 }
  ]
  paramSheet.addRows([
    { step_name: '研磨', param_name: '研磨规格', param_field: 'grinding_spec', param_type: 'text', param_unit: 'mm', default_value: '', param_value: '', is_required: '是' },
    { step_name: '研磨', param_name: '中心厚度', param_field: 'grinding_center_thickness', param_type: 'number', param_unit: 'mm', default_value: '', param_value: '', is_required: '是' },
    { step_name: '粗抛', param_name: '粗抛规格', param_field: 'rough_polish_spec', param_type: 'text', param_unit: 'mm', default_value: '', param_value: '', is_required: '是' },
    { step_name: '精抛', param_name: '精抛规格', param_field: 'fine_polish_spec', param_type: 'text', param_unit: 'mm', default_value: '', param_value: '', is_required: '是' }
  ])
  paramSheet.getRow(1).font = { bold: true }
  const buffer = await workbook.xlsx.writeBuffer()
  saveAs(new Blob([buffer]), '双抛片工艺路线参数导入模板.xlsx')
}

const readSheetRows = (sheet: ExcelJS.Worksheet | undefined) => {
  if (!sheet) return []
  const headers = sheet.getRow(1).values as Array<string | undefined>
  const rows: Record<string, any>[] = []
  sheet.eachRow((row, rowNumber) => {
    if (rowNumber === 1) return
    const record: Record<string, any> = {}
    row.eachCell((cell, colNumber) => {
      const header = String(headers[colNumber] || '').trim()
      if (header) record[header] = cell.text || cell.value || ''
    })
    rows.push(record)
  })
  return rows
}

const handleRouteImportFileChange = async (uploadFile: any) => {
  const rawFile = uploadFile?.raw as UploadRawFile | undefined
  if (!rawFile) return
  routeImporting.value = true
  try {
    const workbook = new ExcelJS.Workbook()
    await workbook.xlsx.load(await rawFile.arrayBuffer())
    const routeSheet = workbook.getWorksheet('路线') || workbook.worksheets[0]
    const routeRowsFromExcel = readSheetRows(routeSheet)
    const importedRoutes = routeRowsFromExcel
      .map(row => ({
        sequence: Number(row['工序序号'] || row.sequence || 0),
        step_name: String(row['工序名称'] || row.step_name || '').trim(),
        step_group: String(row['工序组'] || row.step_group || '').trim()
      }))
      .filter(item => item.sequence > 0 && item.step_name)
    if (!importedRoutes.length) {
      ElMessage.warning('未解析到有效路线，请检查“路线”工作表列名')
      return
    }
    applyRouteRows(importedRoutes)

    const paramSheet = workbook.getWorksheet('参数')
    const paramRows = readSheetRows(paramSheet)
    if (paramRows.length) {
      const templates: ParamTemplateRow[] = paramRows
        .map((row, index) => ({
          step_name: String(row['工序名称'] || row.step_name || '').trim(),
          param_name: String(row['参数名称'] || row.param_name || '').trim(),
          param_field: String(row['参数字段'] || row.param_field || '').trim(),
          param_type: String(row['参数类型'] || row.param_type || 'text').trim(),
          param_unit: String(row['单位'] || row.param_unit || '').trim(),
          is_required: String(row['是否必填'] || row.is_required || '是').trim() !== '否',
          sort_order: index + 1,
          default_value: String(row['默认值'] || row.default_value || '').trim(),
          options: ''
        }))
        .filter(item => item.step_name && item.param_name && item.param_field)
      const values = paramRows
        .map(row => ({
          step_name: String(row['工序名称'] || row.step_name || '').trim(),
          param_field: String(row['参数字段'] || row.param_field || '').trim(),
          param_value: String(row['实际值'] || row.param_value || '').trim(),
          param_unit: String(row['单位'] || row.param_unit || '').trim()
        }))
        .filter(item => item.step_name && item.param_field)
      if (templates.length) {
        fillParamData(templates, values)
      }
    }

    ElMessage.success(`已导入 ${importedRoutes.length} 条路线${paramRows.length ? '，并同步导入参数' : ''}，可继续微调后保存`)
  } catch (error: any) {
    ElMessage.error(error.message || '导入失败，请检查Excel格式')
  } finally {
    routeImporting.value = false
    routeImportUploadRef.value?.clearFiles()
  }
}

const generateRoutesFromBase = () => {
  const baseSteps = [
    { value: form.cutting, name: '开料', group: '开料组' },
    { value: form.shaping, name: '整形', group: '整形组' },
    { value: form.rounding, name: '滚圆', group: '滚圆组' },
    { value: form.carving, name: '精雕', group: '精雕组' },
    { value: form.wireCuttingSpec, name: '线切割', group: '线切割组' },
    { value: form.grindingSpec || form.grindingThickness || form.grindingTolerance, name: '研磨', group: '研磨组' },
    { value: form.roughPolishingSpec || form.polishingThickness || form.roughPolishingTolerance, name: '粗抛', group: '抛光组' },
    { value: form.finePolishingSpec || form.finePolishingThickness || form.finePolishingTolerance, name: '精抛', group: '抛光组' }
  ]
  routeRows.value = baseSteps
    .filter(item => item.value)
    .map((item, index) => ({ stepNo: index + 1, stepName: item.name, stepGroup: item.group }))
}

const addParamTemplateRow = () => {
  const stepName = routeStepOptions.value[0] || ''
  paramTemplates.value.push({
    step_name: stepName,
    param_name: '',
    param_field: '',
    param_type: 'text',
    param_unit: '',
    is_required: true,
    sort_order: paramTemplates.value.length + 1,
    default_value: '',
    options: ''
  })
}

const deleteParamTemplateRow = (index: number) => {
  const row = paramTemplates.value[index]
  if (row) {
    delete paramValueMap[getParamKey(row)]
  }
  paramTemplates.value.splice(index, 1)
}

const generateTemplatesFromBase = () => {
  paramTemplates.value = buildParamTemplatesFromForm()
  Object.keys(paramValueMap).forEach(key => delete paramValueMap[key])
  paramTemplates.value.forEach(item => {
    paramValueMap[getParamKey(item)] = item.default_value || ''
  })
}

const defaultTemplatesForStep = (step: string, orderStart: number): ParamTemplateRow[] => {
  const stepName = step || '工序'
  if (stepName.includes('研磨')) {
    return [
      { step_name: stepName, param_name: '研磨规格', param_field: 'grinding_spec', param_type: 'text', param_unit: 'mm', is_required: true, sort_order: orderStart, default_value: form.grindingSpec || '' },
      { step_name: stepName, param_name: '中心厚度', param_field: 'grinding_center_thickness', param_type: 'number', param_unit: 'mm', is_required: true, sort_order: orderStart + 1, default_value: form.grindingThickness || '' },
      { step_name: stepName, param_name: '研磨公差', param_field: 'grinding_tolerance', param_type: 'text', param_unit: 'mm', is_required: true, sort_order: orderStart + 2, default_value: form.grindingTolerance || '' }
    ]
  }
  if (stepName.includes('抛') || stepName.includes('抛光')) {
    return [
      { step_name: stepName, param_name: '规格', param_field: `${stepName}_spec`, param_type: 'text', param_unit: 'mm', is_required: true, sort_order: orderStart, default_value: '' },
      { step_name: stepName, param_name: '中心厚度', param_field: `${stepName}_thickness`, param_type: 'number', param_unit: 'mm', is_required: true, sort_order: orderStart + 1, default_value: '' },
      { step_name: stepName, param_name: '公差', param_field: `${stepName}_tolerance`, param_type: 'text', param_unit: 'mm', is_required: true, sort_order: orderStart + 2, default_value: '' }
    ]
  }
  if (stepName.includes('清洗')) {
    return [
      { step_name: stepName, param_name: '清洗时间', param_field: 'cleaning_time', param_type: 'number', param_unit: '分钟', is_required: false, sort_order: orderStart, default_value: '' },
      { step_name: stepName, param_name: '清洗温度', param_field: 'cleaning_temperature', param_type: 'number', param_unit: '℃', is_required: false, sort_order: orderStart + 1, default_value: '' }
    ]
  }
  return [
    { step_name: stepName, param_name: '规格', param_field: `${stepName}_spec`, param_type: 'text', param_unit: 'mm', is_required: true, sort_order: orderStart, default_value: '' },
    { step_name: stepName, param_name: '公差', param_field: `${stepName}_tolerance`, param_type: 'text', param_unit: 'mm', is_required: false, sort_order: orderStart + 1, default_value: '' }
  ]
}

const generateTemplatesFromRoute = () => {
  if (!routeRows.value.length) {
    ElMessage.warning('请先维护工艺路线')
    return
  }
  let order = 1
  const templates: ParamTemplateRow[] = []
  routeRows.value.forEach(row => {
    const list = defaultTemplatesForStep(row.stepName, order)
    templates.push(...list)
    order += list.length
  })
  fillParamData(templates, [])
  ElMessage.success('已按当前路线生成参数，可继续微调')
}

const parseParamOptions = (value?: string) => {
  if (!value) return []
  try {
    const arr = JSON.parse(value)
    if (Array.isArray(arr)) return arr.map(item => String(item))
  } catch (_) {}
  return value.split(',').map(item => item.trim()).filter(Boolean)
}

const resetForm = () => {
  Object.keys(form).forEach(key => (form as any)[key] = '')
  form.id = null
  originalProcessCode.value = ''
  activeTab.value = 'base'
  routeRows.value = []
  paramTemplates.value = []
  Object.keys(paramValueMap).forEach(key => delete paramValueMap[key])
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
  fine_polish_tolerance: form.finePolishingTolerance,
  routes: routeRows.value
    .filter(row => row.stepNo > 0 && row.stepName)
    .map(row => ({
      sequence: row.stepNo,
      step_name: row.stepName,
      step_group: row.stepGroup
    })),
  param_templates: paramTemplates.value
    .filter(item => item.step_name && item.param_field)
    .map((item, index) => ({
      step_name: item.step_name,
      param_name: item.param_name,
      param_field: item.param_field,
      param_type: item.param_type || 'text',
      param_unit: item.param_unit || '',
      is_required: item.is_required ?? true,
      sort_order: item.sort_order || index + 1,
      default_value: item.default_value || '',
      options: item.options || ''
    })),
  param_values: buildParamValues()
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

const handleQuickReuse = () => {
  dialogTitle.value = '复用相近工艺生成新工艺'
  resetForm()
  activeTab.value = 'route'
  routeCopyForm.copyParams = true
  dialogVisible.value = true
}

const handleQuickImport = () => {
  dialogTitle.value = '导入路线生成新工艺'
  resetForm()
  activeTab.value = 'route'
  dialogVisible.value = true
}

const handleEdit = (row: any) => {
  dialogTitle.value = '编辑工艺流程'
  Object.assign(form, row)
  originalProcessCode.value = row.processCode || ''
  activeTab.value = 'base'
  routeRows.value = Array.isArray(row.routes)
    ? row.routes.map((item: any) => ({
        stepNo: item.sequence || item.stepNo || 0,
        stepName: item.step_name || item.stepName || '',
        stepGroup: item.step_group || item.stepGroup || ''
      }))
    : []
  fillParamData(row.param_templates || [], row.param_values || [])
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
  
  const payload = buildPayload()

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
.header-actions {
  display: flex;
  gap: 12px;
}
.query-area {
  background: linear-gradient(135deg, #f8fafc 0%, #f0f5fa 100%);
  padding: 20px 24px;
  border-radius: 10px;
  margin-bottom: 24px;
  border: 1px solid rgba(80, 121, 158, 0.06);
}
.process-integrated-banner {
  margin-bottom: 20px;
  padding: 20px 24px;
  border-radius: 14px;
  background: linear-gradient(135deg, #233448 0%, #50799e 100%);
  color: #fff;
  box-shadow: 0 8px 22px rgba(35, 52, 72, 0.16);
}
.banner-title {
  font-size: 20px;
  font-weight: 700;
  margin-bottom: 6px;
}
.banner-desc {
  font-size: 15px;
  opacity: 0.92;
  margin-bottom: 14px;
}
.banner-steps {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.banner-step {
  padding: 8px 14px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.16);
  border: 1px solid rgba(255, 255, 255, 0.22);
  font-size: 15px;
  font-weight: 600;
}
.route-guide-box,
.param-guide-box {
  padding: 14px 16px;
  margin-bottom: 14px;
  background: #f6fbff;
  border: 1px solid #d8e9f7;
  border-radius: 10px;
}
.route-guide-title {
  font-size: 15px;
  font-weight: 700;
  color: #233448;
  margin-bottom: 10px;
}
.route-copy-row,
.route-toolbar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.param-group-panel {
  margin-bottom: 16px;
}
.param-step-card {
  margin-bottom: 12px;
  padding: 14px 16px 4px;
  background: #fff;
  border: 1px solid #ebeef5;
  border-radius: 10px;
}
.param-step-title {
  margin-bottom: 12px;
  padding-left: 8px;
  border-left: 4px solid #409eff;
  font-size: 16px;
  font-weight: 700;
  color: #303133;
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
  padding: 4px 0;
  border-radius: 6px;
  transition: background-color 0.2s ease;
}
.column-checkbox:hover {
  background-color: #f5f7fa;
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
