<template>
  <div class="process-flow-container">
    <div class="process-layout-shell">
      <section class="process-hero-card">
        <div class="hero-content">
          <div class="hero-eyebrow">工艺资料中心</div>
          <div class="page-title">生产工艺流程录入</div>
          <div class="banner-desc">按“选相近工艺、调路线参数、保存成新工艺”的方式录入，减少重复维护。</div>
        </div>
        <div class="hero-actions">
          <el-button plain size="large" @click="showUsageGuide = true">
            <el-icon><QuestionFilled /></el-icon> 使用说明
          </el-button>
          <el-button type="primary" size="large" @click="handleAdd">
            <el-icon><Plus /></el-icon> 新建工艺
          </el-button>
        </div>
      </section>

      <section class="quick-button-bar">
        <el-button type="warning" plain @click="handleQuickReuse">复用相近工艺</el-button>
        <el-button type="primary" plain @click="handleAdd">空白新增</el-button>
        <el-upload
          ref="processTableImportUploadRef"
          accept=".xlsx,.xls"
          :auto-upload="false"
          :show-file-list="false"
          :on-change="handleProcessTableImportFileChange"
        >
          <el-button type="success" plain :loading="processTableImporting">Excel批量导入工艺</el-button>
        </el-upload>
        <el-button type="success" plain @click="handleQuickImport">Excel导入路线</el-button>
        <el-button plain @click="showRouteImportGuide = true">
          <el-icon><QuestionFilled /></el-icon> 导入说明
        </el-button>
      </section>

      <section class="content-card filter-card">
        <div class="section-title-row">
          <div>
            <div class="section-title">筛选工艺</div>
            <div class="section-subtitle">支持按工艺编号、物料、客户和规格快速定位</div>
          </div>
        </div>
        <el-form :model="queryForm" class="query-grid-form">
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
          <el-form-item class="query-actions">
            <el-button type="primary" @click="handleSearch">
              <el-icon><Search /></el-icon> 查询
            </el-button>
            <el-button plain @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </section>

      <section class="process-overview-grid">
        <div class="overview-card">
          <div class="overview-label">工艺总数</div>
          <div class="overview-value">{{ processStats.total }}</div>
          <div class="overview-tip">当前筛选结果</div>
        </div>
        <div class="overview-card warning-card">
          <div class="overview-label">可复用工艺</div>
          <div class="overview-value">{{ processStats.reusable }}</div>
          <div class="overview-tip">已维护路线或参数</div>
        </div>
        <div class="overview-card success-card">
          <div class="overview-label">路线完整率</div>
          <div class="overview-value">{{ processStats.routeRate }}%</div>
          <div class="overview-tip">有路线的工艺占比</div>
        </div>
        <div class="overview-card info-card">
          <div class="overview-label">产品类型</div>
          <div class="overview-value">{{ processStats.productTypes }}</div>
          <div class="overview-tip">便于横向复用</div>
        </div>
      </section>

      <section class="content-card table-card">
        <div class="section-title-row table-title-row">
          <div>
            <div class="section-title">工艺列表</div>
            <div class="section-subtitle">建议优先从相近工艺点“复用”，再另存为新工艺</div>
          </div>
          <el-button type="primary" plain @click="fetchList">刷新列表</el-button>
        </div>
        <el-table
        v-loading="loading"
        :data="tableData"
        border
        stripe
        style="width: 100%"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold', textAlign: 'center' }"
        :cell-style="{ textAlign: 'center' }"
      >
        <template v-for="col in columns" :key="col.prop">
          <el-table-column
            v-if="col.visible"
            :prop="col.prop"
            :label="col.label"
            :width="col.width"
            :fixed="col.fixed"
          />
        </template>
        <el-table-column label="操作" width="230" fixed="right">
          <template #default="scope">
            <el-button class="table-action reuse-action" link size="small" @click="startQuickReuseFromRow(scope.row)">复用</el-button>
            <el-button class="table-action edit-action" link size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button class="table-action delete-action" link size="small" @click="handleDelete(scope.row)">删除</el-button>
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
      </section>
    </div>

    <el-dialog v-model="showUsageGuide" title="工艺流程录入使用说明" width="760px" top="8vh" class="usage-guide-dialog">
      <div class="usage-guide-panel">
        <div class="usage-guide-intro">
          这个页面不是单纯做资料备案，而是把车间后续生产要用到的标准工艺资料提前整理好。车间组长在这里把基础信息、工艺路线、工艺参数和保存确认四步补齐后，生产排程计划才能知道这张订单应该按哪条路线走、每道工序要按什么标准做。
        </div>
        <div class="usage-guide-section">
          <div class="usage-guide-title">为什么要四步都填写？</div>
          <div class="usage-guide-item"><span>1</span>基础信息用于识别产品、客户、规格和物料编码，避免后续排程时选错工艺。</div>
          <div class="usage-guide-item"><span>2</span>工艺路线用于告诉系统生产顺序，例如开料、整形、研磨、抛光等工序应该怎么流转。</div>
          <div class="usage-guide-item"><span>3</span>工艺参数用于告诉每道工序的加工标准，例如尺寸、公差、厚度、光洁度等关键要求。</div>
          <div class="usage-guide-item"><span>4</span>确认保存用于让车间组长最后检查资料是否完整，保存后才方便后续复用和排程引用。</div>
        </div>
        <div class="usage-guide-section">
          <div class="usage-guide-title">为什么工艺参数要在这里填好？</div>
          <div class="usage-guide-text">
            工艺参数是生产执行的依据。如果只录入路线、不录入参数，排程只能知道产品要经过哪些工序，但不知道每道工序的控制标准。提前在这里维护好参数，后续派工、报工、质检和异常追溯时才能统一按同一套标准执行。
          </div>
        </div>
        <div class="usage-guide-section relation-section">
          <div class="usage-guide-title">它和生产排程计划怎么联系？</div>
          <div class="relation-flow">
            <div>工艺流程录入</div>
            <div>形成标准路线和参数</div>
            <div>生产排程计划引用</div>
            <div>生成车间执行任务</div>
          </div>
          <div class="usage-guide-text">
            排程计划安排订单时，会根据产品、物料编码、客户和规格找到对应工艺。系统再按这里维护的工艺路线拆分生产环节，并把工艺参数带到对应工序里，帮助车间组长判断先排哪道工序、需要哪些工序标准、后续报工时按什么要求执行。
          </div>
        </div>
        <div class="usage-guide-tip">
          给车间组长的使用建议：新增产品时先找相近工艺复用，再调整路线和参数；确认无误后保存成新工艺。这样后续同类订单进入生产排程时，可以直接引用，减少重复录入和现场沟通成本。
        </div>
      </div>
    </el-dialog>

    <el-dialog v-model="showRouteImportGuide" title="Excel导入路线说明" width="760px" top="8vh" class="usage-guide-dialog">
      <div class="usage-guide-panel">
        <div class="usage-guide-intro">
          当前导入用于把工艺路线和工艺参数从 Excel 带入工艺录入弹窗。适合已有标准路线、历史工艺表或同类产品路线较多时使用，导入后仍需要车间组长检查路线顺序和关键参数，再保存当前工艺。
        </div>
        <div class="usage-guide-section">
          <div class="usage-guide-title">支持的文件格式</div>
          <div class="usage-guide-item"><span>1</span>支持 .xlsx 和 .xls 文件，推荐使用系统下载的“路线模板”。</div>
          <div class="usage-guide-item"><span>2</span>Excel 第一行必须是表头，数据从第二行开始填写。</div>
          <div class="usage-guide-item"><span>3</span>可以只导入“路线”工作表；如果文件中有“参数”工作表，系统会同时导入参数模板和实际值。</div>
        </div>
        <div class="usage-guide-section">
          <div class="usage-guide-title">路线工作表需要的列</div>
          <div class="usage-guide-text">必填列：工序序号、工序名称。建议同时填写工序组。系统也兼容英文列名 sequence、step_name、step_group。</div>
        </div>
        <div class="usage-guide-section">
          <div class="usage-guide-title">参数工作表需要的列</div>
          <div class="usage-guide-text">可填写：工序名称、参数名称、参数字段、参数类型、单位、默认值、实际值、是否必填。参数字段建议使用英文或下划线命名，方便后续系统识别和复用。</div>
        </div>
        <div class="usage-guide-tip">导入后不会直接替你保存数据库，需要在弹窗中检查基础信息、路线和参数，确认无误后点击“保存当前工艺”。</div>
      </div>
    </el-dialog>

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
      <div class="dialog-progress-panel">
        <div class="progress-info">
          <div class="progress-title">录入完整度 {{ completionInfo.percent }}%</div>
          <div class="progress-desc">{{ completionInfo.desc }}</div>
        </div>
        <el-progress :percentage="completionInfo.percent" :status="completionInfo.percent >= 80 ? 'success' : undefined" />
      </div>
      <div class="wizard-panel">
        <el-steps :active="activeStepIndex" finish-status="success" align-center>
          <el-step title="基础信息" description="编号、物料、客户" />
          <el-step title="工艺路线" description="复用或维护工序" />
          <el-step title="工艺参数" description="生成并填写参数" />
          <el-step title="确认保存" description="检查后提交" />
        </el-steps>
      </div>
      <el-tabs v-model="activeTab" class="process-tabs wizard-tabs">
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
            <el-form-item label="材料名称">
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
          <el-col :span="6">
            <el-form-item label="粗抛规格">
              <el-input v-model="form.roughPolishingSpec" />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="抛光中心厚度">
              <el-input v-model="form.polishingThickness" />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="粗抛公差">
              <el-input v-model="form.roughPolishingTolerance" />
            </el-form-item>
          </el-col>
          <el-col :span="6">
            <el-form-item label="粗糙度">
              <el-input v-model="form.roughness" placeholder="文字表述，不参与计算" />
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
              <el-button type="warning" plain :loading="routeCopyLoading" @click="loadRouteFromProcess">引用相近工艺</el-button>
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
            <el-button plain @click="showRouteImportGuide = true">
              <el-icon><QuestionFilled /></el-icon> 导入说明
            </el-button>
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
            <el-table-column label="操作" width="180">
              <template #default="scope">
                <el-button type="primary" link @click="moveRouteRow(scope.$index, -1)">上移</el-button>
                <el-button type="primary" link @click="moveRouteRow(scope.$index, 1)">下移</el-button>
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
            <el-button type="warning" plain @click="syncParamValuesToDefaults">同步当前值为默认值</el-button>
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
        <el-tab-pane label="4 确认保存" name="confirm">
          <div class="confirm-panel">
            <div class="confirm-main-card">
              <div class="confirm-title">保存前检查</div>
              <div class="confirm-desc">请确认工艺编号、路线和参数已完整。若从相近工艺复用，请务必修改成新工艺编号后再另存。</div>
              <el-descriptions :column="2" border>
                <el-descriptions-item label="工艺编号">{{ form.processCode || '未填写' }}</el-descriptions-item>
                <el-descriptions-item label="物料编码">{{ form.materialCode || '未填写' }}</el-descriptions-item>
                <el-descriptions-item label="产品类型">{{ form.productType || '未填写' }}</el-descriptions-item>
                <el-descriptions-item label="客户">{{ form.customer || '未填写' }}</el-descriptions-item>
                <el-descriptions-item label="规格">{{ form.spec || '未填写' }}</el-descriptions-item>
                <el-descriptions-item label="路线数量">{{ routeRows.length }} 条</el-descriptions-item>
                <el-descriptions-item label="参数数量">{{ paramTemplates.length }} 个</el-descriptions-item>
                <el-descriptions-item label="完整度">{{ completionInfo.percent }}%</el-descriptions-item>
              </el-descriptions>
            </div>
            <div class="confirm-side-card">
              <div class="confirm-title">系统建议</div>
              <div v-for="item in saveSuggestions" :key="item" class="suggestion-item">{{ item }}</div>
            </div>
          </div>
        </el-tab-pane>
      </el-tabs>
      <template #footer>
        <div class="wizard-footer">
          <div class="wizard-footer-tip">{{ currentStepTip }}</div>
          <div class="wizard-footer-actions">
            <el-button @click="dialogVisible = false">取消</el-button>
            <el-button :disabled="activeStepIndex === 0" @click="goPrevStep">上一步</el-button>
            <el-button v-if="activeTab !== 'confirm'" type="primary" @click="goNextStep">下一步</el-button>
            <el-button v-if="isEditMode" type="success" plain :loading="saving" @click="handleSaveAs">另存为新工艺</el-button>
            <el-button type="primary" :loading="saving" @click="handleSave">保存当前工艺</el-button>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed } from 'vue'
import type { UploadInstance, UploadRawFile } from 'element-plus'
import { Plus, QuestionFilled, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { processList, processCreate, processUpdate, processDelete, processDetailByCode } from '@/api/process'
import { processStepsList } from '@/api/processRoute'
import ExcelJS from 'exceljs'
import { saveAs } from 'file-saver'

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
type ProcessTableImportItem = {
  processCode: string
  materialCode: string
  productName: string
  productType: string
  spec: string
  incomingSize: string
  grindingSpec: string
  grindingThickness: string
  grindingTolerance: string
  roughPolishingSpec: string
  polishingThickness: string
  roughPolishingTolerance: string
  roughness: string
  finePolishingSpec: string
  finePolishingThickness: string
  finePolishingTolerance: string
}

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
const showUsageGuide = ref(false)
const showRouteImportGuide = ref(false)

// 表格数据
const tableData = ref<any[]>([])
const saving = ref(false)

const processStats = computed(() => {
  const currentCount = tableData.value.length
  const reusableCount = tableData.value.filter(item => item.routes?.length || item.param_templates?.length).length
  const routeCount = tableData.value.filter(item => item.routes?.length).length
  const productTypeCount = new Set(tableData.value.map(item => item.productType).filter(Boolean)).size
  return {
    total: total.value,
    reusable: reusableCount,
    routeRate: currentCount ? Math.round((routeCount / currentCount) * 100) : 0,
    productTypes: productTypeCount
  }
})

const completionInfo = computed(() => {
  const baseFields = [form.processCode, form.materialCode, form.productType, form.productName]
  const baseScore = baseFields.filter(Boolean).length
  const routeScore = routeRows.value.length > 0 ? 2 : 0
  const paramScore = paramTemplates.value.length > 0 ? 2 : 0
  const percent = Math.round(((baseScore + routeScore + paramScore) / 8) * 100)
  const missing = []
  if (baseScore < baseFields.length) missing.push('基础必填信息')
  if (!routeScore) missing.push('工艺路线')
  if (!paramScore) missing.push('工艺参数')
  return {
    percent,
    desc: missing.length ? `建议补充：${missing.join('、')}` : '基础信息、路线和参数已较完整，可以保存或另存'
  }
})

const saveSuggestions = computed(() => {
  const tips: string[] = []
  if (!form.processCode) tips.push('工艺编号未填写，保存前必须补充。')
  if (!form.materialCode) tips.push('我司物料编码未填写，后续筛选和追溯会受影响。')
  if (!form.productType) tips.push('建议填写产品类型，方便后续按相近产品复用。')
  if (!routeRows.value.length) tips.push('当前没有工艺路线，建议先复用或生成路线。')
  if (!paramTemplates.value.length) tips.push('当前没有工艺参数，建议按路线生成参数模板。')
  if (isEditMode.value && form.processCode === originalProcessCode.value) tips.push('如果要复用成新工艺，请先修改工艺编号后点击另存。')
  if (!tips.length) tips.push('资料已比较完整，可以保存当前工艺。')
  return tips
})

const allColumns = [
  { prop: 'processCode', label: '工艺编号', width: '120', fixed: 'left' },
  { prop: 'materialCode', label: '我司物料编码', width: '150' },
  { prop: 'productType', label: '产品类型', width: '150' },
  { prop: 'productName', label: '材料名称', width: '150' },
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
  { prop: 'roughness', label: '粗糙度', width: '100' },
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

const pickProcessValue = (item: any, ...keys: string[]) => {
  for (const key of keys) {
    const value = item?.[key]
    if (value !== undefined && value !== null && String(value).trim() !== '') return value
  }
  return ''
}

const pickProcessArray = (item: any, ...keys: string[]) => {
  for (const key of keys) {
    const value = item?.[key]
    if (Array.isArray(value)) return value
  }
  return []
}

const toProcessRow = (item: any) => ({
  id: pickProcessValue(item, 'process_id', 'processId', 'id'),
  processCode: pickProcessValue(item, 'process_code', 'processCode'),
  materialCode: pickProcessValue(item, 'material_code', 'materialCode'),
  productType: pickProcessValue(item, 'product_type', 'productType'),
  productName: pickProcessValue(item, 'product_name', 'productName'),
  customer: pickProcessValue(item, 'customer'),
  customerMaterialNo: pickProcessValue(item, 'customer_material_no', 'customerMaterialNo'),
  spec: pickProcessValue(item, 'specification', 'spec'),
  supplier: pickProcessValue(item, 'supplier'),
  incomingSize: pickProcessValue(item, 'incoming_size', 'incomingSize'),
  cutting: pickProcessValue(item, 'cutting'),
  cuttingTolerance: pickProcessValue(item, 'cutting_tolerance', 'cuttingTolerance'),
  shaping: pickProcessValue(item, 'shaping'),
  shapingTolerance: pickProcessValue(item, 'shaping_tolerance', 'shapingTolerance'),
  rounding: pickProcessValue(item, 'rounding'),
  roundingTolerance: pickProcessValue(item, 'rounding_tolerance', 'roundingTolerance'),
  carving: pickProcessValue(item, 'engraving', 'carving'),
  carvingTolerance: pickProcessValue(item, 'engraving_tolerance', 'carvingTolerance'),
  wireCuttingSpec: pickProcessValue(item, 'wire_cut_spec', 'wireCuttingSpec'),
  grindingSpec: pickProcessValue(item, 'grinding_spec', 'grindingSpec'),
  grindingThickness: pickProcessValue(item, 'grinding_center_thickness', 'grindingThickness'),
  grindingTolerance: pickProcessValue(item, 'grinding_tolerance', 'grindingTolerance'),
  roughPolishingSpec: pickProcessValue(item, 'rough_polish_spec', 'roughPolishingSpec'),
  polishingThickness: pickProcessValue(item, 'polishing_center_thickness', 'polishingThickness'),
  roughPolishingTolerance: pickProcessValue(item, 'rough_polish_tolerance', 'roughPolishingTolerance'),
  roughness: pickProcessValue(item, 'roughness'),
  finePolishingSpec: pickProcessValue(item, 'fine_polish_spec', 'finePolishingSpec'),
  finePolishingThickness: pickProcessValue(item, 'fine_polish_center_thickness', 'finePolishingThickness'),
  finePolishingTolerance: pickProcessValue(item, 'fine_polish_tolerance', 'finePolishingTolerance'),
  routes: pickProcessArray(item, 'routes', 'Routes'),
  param_templates: pickProcessArray(item, 'param_templates', 'paramTemplates', 'ParamTemplates'),
  param_values: pickProcessArray(item, 'param_values', 'paramValues', 'ParamValues')
})

const normalizeProcessCode = (value: string) => String(value || '').trim().toLowerCase()

const mergeProcessRow = (base: any, detail: any) => {
  if (!base) return detail
  if (!detail) return base
  return {
    ...base,
    ...detail,
    routes: detail.routes?.length ? detail.routes : base.routes || [],
    param_templates: detail.param_templates?.length ? detail.param_templates : base.param_templates || [],
    param_values: detail.param_values?.length ? detail.param_values : base.param_values || []
  }
}

const fetchProcessByCode = async (processCode: string) => {
  const normalized = normalizeProcessCode(processCode)
  const existed = tableData.value.find(item => normalizeProcessCode(item.processCode) === normalized)
  try {
    const detailRes: any = await processDetailByCode(processCode)
    if (detailRes.code === 200 && detailRes.data) {
      return mergeProcessRow(existed, toProcessRow(detailRes.data))
    }
  } catch (error) {
    if (!existed) throw error
  }
  return existed || null
}

const fetchList = async () => {
  loading.value = true
  try {
    const res = await processList({
      process_code: queryForm.processCode,
      material_code: queryForm.materialCode,
      product_type: queryForm.productType,
      customer: queryForm.customer,
      specification: queryForm.spec,
      page: currentPage.value,
      page_size: pageSize.value
    })
    if (res.code === 200) {
      tableData.value = (res.data || []).map(toProcessRow)
      total.value = Number(res.total || tableData.value.length)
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
const wizardTabs = ['base', 'route', 'param', 'confirm']
const stepTips: Record<string, string> = {
  base: '先把工艺编号、物料编码、产品类型等基础资料填完整。',
  route: '可以引用相近工艺，也可以从基础参数生成路线后再调整顺序。',
  param: '建议先按路线生成参数，再填写实际值并同步默认值。',
  confirm: '最后检查关键信息，确认无误后保存或另存为新工艺。'
}
const activeStepIndex = computed(() => Math.max(wizardTabs.indexOf(activeTab.value), 0))
const currentStepTip = computed(() => stepTips[activeTab.value] || '')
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
  roughness: '',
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
const processTableImportUploadRef = ref<UploadInstance>()
const processTableImporting = ref(false)
const routeCopyForm = reactive({ sourceProcessCode: '', copyParams: true })
const routeCopyLoading = ref(false)
const stepGroupOptions = ref<string[]>(['开料组', '整形组', '滚圆组', '精雕组', '线切割组', '研磨组', '抛光组', '清洗组'])

const routeStepOptions = computed(() => routeRows.value.map(row => row.stepName).filter(Boolean))

const getParamKey = (item: Pick<ParamTemplateRow, 'step_name' | 'param_field'>) => `${item.step_name}::${item.param_field}`

const baseReuseFields = [
  'materialCode',
  'productType',
  'productName',
  'customer',
  'customerMaterialNo',
  'spec',
  'supplier',
  'incomingSize',
  'cutting',
  'cuttingTolerance',
  'shaping',
  'shapingTolerance',
  'rounding',
  'roundingTolerance',
  'carving',
  'carvingTolerance',
  'wireCuttingSpec',
  'grindingSpec',
  'grindingThickness',
  'grindingTolerance',
  'roughPolishingSpec',
  'polishingThickness',
  'roughPolishingTolerance',
  'roughness',
  'finePolishingSpec',
  'finePolishingThickness',
  'finePolishingTolerance'
] as const

const paramFieldToBaseField: Record<string, (typeof baseReuseFields)[number]> = {
  incoming_size: 'incomingSize',
  cutting: 'cutting',
  cutting_tolerance: 'cuttingTolerance',
  shaping: 'shaping',
  shaping_tolerance: 'shapingTolerance',
  rounding: 'rounding',
  rounding_tolerance: 'roundingTolerance',
  engraving: 'carving',
  engraving_tolerance: 'carvingTolerance',
  carving: 'carving',
  carving_tolerance: 'carvingTolerance',
  wire_cut_spec: 'wireCuttingSpec',
  grinding_spec: 'grindingSpec',
  grinding_center_thickness: 'grindingThickness',
  grinding_thickness: 'grindingThickness',
  grinding_tolerance: 'grindingTolerance',
  rough_polish_spec: 'roughPolishingSpec',
  rough_polishing_spec: 'roughPolishingSpec',
  polishing_center_thickness: 'polishingThickness',
  rough_polish_tolerance: 'roughPolishingTolerance',
  rough_polishing_tolerance: 'roughPolishingTolerance',
  roughness: 'roughness',
  fine_polish_spec: 'finePolishingSpec',
  fine_polishing_spec: 'finePolishingSpec',
  fine_polish_center_thickness: 'finePolishingThickness',
  fine_polishing_thickness: 'finePolishingThickness',
  fine_polish_tolerance: 'finePolishingTolerance',
  fine_polishing_tolerance: 'finePolishingTolerance'
}

const fillEmptyBaseField = (field: (typeof baseReuseFields)[number], value: any) => {
  const normalized = String(value ?? '').trim()
  if (!normalized || String(form[field] || '').trim()) return false
  form[field] = normalized
  return true
}

const syncBaseFieldsFromReuse = (source: any = {}) => {
  let count = 0
  baseReuseFields.forEach(field => {
    if (fillEmptyBaseField(field, source?.[field])) count += 1
  })

  paramTemplates.value.forEach(item => {
    const field = paramFieldToBaseField[item.param_field]
    if (!field) return
    const value = paramValueMap[getParamKey(item)] ?? item.default_value
    if (fillEmptyBaseField(field, value)) count += 1
  })

  return count
}

const fillParamData = (templates: any[], values: any[] = []) => {
  const sourceTemplates = Array.isArray(templates) && templates.length
    ? templates
    : Array.isArray(values)
      ? values.map((item: any, index: number) => ({
          ...item,
          param_name: pickProcessValue(item, 'param_name', 'paramName', 'param_field', 'paramField') || `参数${index + 1}`,
          param_type: pickProcessValue(item, 'param_type', 'paramType') || 'text',
          is_required: item.is_required ?? item.isRequired ?? true,
          sort_order: item.sort_order ?? item.sortOrder ?? index + 1,
          default_value: pickProcessValue(item, 'default_value', 'defaultValue', 'param_value', 'paramValue')
        }))
      : []
  paramTemplates.value = sourceTemplates.map((item: any, index: number) => ({
    step_name: String(pickProcessValue(item, 'step_name', 'stepName')).trim(),
    param_name: String(pickProcessValue(item, 'param_name', 'paramName')).trim(),
    param_field: String(pickProcessValue(item, 'param_field', 'paramField')).trim(),
    param_type: String(pickProcessValue(item, 'param_type', 'paramType') || 'text').trim(),
    param_unit: String(pickProcessValue(item, 'param_unit', 'paramUnit')).trim(),
    is_required: item.is_required ?? item.isRequired ?? true,
    sort_order: Number(pickProcessValue(item, 'sort_order', 'sortOrder') || index + 1),
    default_value: String(pickProcessValue(item, 'default_value', 'defaultValue')).trim(),
    options: String(pickProcessValue(item, 'options')).trim()
  }))
  Object.keys(paramValueMap).forEach(key => delete paramValueMap[key])
  paramTemplates.value.forEach(item => {
    paramValueMap[getParamKey(item)] = item.default_value || ''
  })
  if (Array.isArray(values)) {
    values.forEach((item: any) => {
      const stepName = String(pickProcessValue(item, 'step_name', 'stepName')).trim()
      const paramField = String(pickProcessValue(item, 'param_field', 'paramField')).trim()
      if (!stepName || !paramField) return
      const key = `${stepName}::${paramField}`
      paramValueMap[key] = String(pickProcessValue(item, 'param_value', 'paramValue', 'value', 'default_value', 'defaultValue')).trim()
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
  normalizeRouteRows()
}

const normalizeRouteRows = () => {
  routeRows.value = routeRows.value
    .filter(row => row.stepName || row.stepGroup)
    .sort((a, b) => Number(a.stepNo || 0) - Number(b.stepNo || 0))
    .map((row, index) => ({ ...row, stepNo: index + 1 }))
}

const moveRouteRow = (index: number, direction: number) => {
  const targetIndex = index + direction
  if (targetIndex < 0 || targetIndex >= routeRows.value.length) return
  const rows = [...routeRows.value]
  const current = rows[index]
  const target = rows[targetIndex]
  if (!current || !target) return
  rows[index] = target
  rows[targetIndex] = current
  routeRows.value = rows.map((row, rowIndex) => ({ ...row, stepNo: rowIndex + 1 }))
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
  const sourceProcessCode = routeCopyForm.sourceProcessCode.trim()
  if (!sourceProcessCode) {
    ElMessage.warning('请输入要引用的源工艺编码')
    return
  }
  routeCopyLoading.value = true
  try {
    const source = await fetchProcessByCode(sourceProcessCode)
    const routes = Array.isArray(source?.routes) && source.routes.length > 0
      ? source.routes
      : []
    if (!routes.length) {
      const stepRes: any = await processStepsList(sourceProcessCode)
      if (stepRes.code === 200 && Array.isArray(stepRes.data)) {
        routes.push(...stepRes.data)
      }
    }
    if (!routes.length) {
      ElMessage.warning('未找到该工艺编码的路线，请检查编码是否正确或先维护路线')
      return
    }
    applyRouteRows(routes)
    Object.assign(form, {
      ...source,
      id: null,
      processCode: form.processCode,
      materialCode: form.materialCode
    })
    let syncedBaseCount = syncBaseFieldsFromReuse(source)
    if (routeCopyForm.copyParams) {
      if (source?.param_templates?.length || source?.param_values?.length) {
        fillParamData(source.param_templates || [], source.param_values || [])
        syncedBaseCount = syncBaseFieldsFromReuse(source)
      } else {
        ElMessage.warning('已引用路线，但该工艺暂无可引用参数')
      }
    }
    const routeCount = routeRows.value.length
    const paramCount = routeCopyForm.copyParams ? paramTemplates.value.length : 0
    ElMessage.success(`已引用 ${routeCount} 条路线${routeCopyForm.copyParams ? `、${paramCount} 个参数` : ''}${syncedBaseCount ? `，并反填 ${syncedBaseCount} 个基础字段` : ''}，可微调后保存或另存`)
  } catch (error: any) {
    const msg = error.response?.data?.message || error.message || '引用相近工艺失败'
    ElMessage.error(msg)
  } finally {
    routeCopyLoading.value = false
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

const readSheetRows = (sheet: ExcelJS.Worksheet | undefined, headerRowNumber = 1) => {
  if (!sheet) return []
  const headers = sheet.getRow(headerRowNumber).values as Array<string | undefined>
  const rows: Record<string, any>[] = []
  sheet.eachRow((row, rowNumber) => {
    if (rowNumber <= headerRowNumber) return
    const record: Record<string, any> = {}
    row.eachCell((cell, colNumber) => {
      const header = String(headers[colNumber] || '').trim()
      if (header) record[header] = cell.text || cell.value || ''
    })
    rows.push(record)
  })
  return rows
}

const getImportedValue = (row: Record<string, any>, aliases: string[]) => {
  for (const alias of aliases) {
    const value = row[alias]
    if (value !== undefined && value !== null && String(value).trim() !== '') {
      return String(value).trim()
    }
  }
  return ''
}

const buildImportedRouteRows = (item: ProcessTableImportItem) => {
  const routes = [
    { value: item.grindingSpec || item.grindingThickness || item.grindingTolerance, stepName: '研磨', stepGroup: '研磨组' },
    { value: item.roughPolishingSpec || item.polishingThickness || item.roughPolishingTolerance, stepName: '粗抛', stepGroup: '抛光组' },
    { value: item.finePolishingSpec || item.finePolishingThickness || item.finePolishingTolerance, stepName: '精抛', stepGroup: '抛光组' }
  ]
  return routes
    .filter(route => route.value)
    .map((route, index) => ({ stepNo: index + 1, stepName: route.stepName, stepGroup: route.stepGroup }))
}

const buildImportedParamTemplates = (item: ProcessTableImportItem): ParamTemplateRow[] => {
  const templates: ParamTemplateRow[] = []
  let order = 1
  const add = (stepName: string, paramName: string, paramField: string, paramType: string, paramUnit: string, defaultValue: string) => {
    if (!defaultValue) return
    templates.push({
      step_name: stepName,
      param_name: paramName,
      param_field: paramField,
      param_type: paramType,
      param_unit: paramUnit,
      is_required: true,
      sort_order: order++,
      default_value: defaultValue,
      options: ''
    })
  }
  add('研磨', '研磨规格', 'grinding_spec', 'text', 'mm', item.grindingSpec)
  add('研磨', '研磨中心厚度', 'grinding_center_thickness', 'number', 'mm', item.grindingThickness)
  add('研磨', '研磨公差', 'grinding_tolerance', 'text', 'mm', item.grindingTolerance)
  add('粗抛', '粗抛规格', 'rough_polish_spec', 'text', 'mm', item.roughPolishingSpec)
  add('粗抛', '抛光中心厚度', 'polishing_center_thickness', 'number', 'mm', item.polishingThickness)
  add('粗抛', '粗抛公差', 'rough_polish_tolerance', 'text', 'mm', item.roughPolishingTolerance)
  add('精抛', '精抛规格', 'fine_polish_spec', 'text', 'mm', item.finePolishingSpec)
  add('精抛', '精抛中心厚度', 'fine_polish_center_thickness', 'number', 'mm', item.finePolishingThickness)
  add('精抛', '精抛公差', 'fine_polish_tolerance', 'text', 'mm', item.finePolishingTolerance)
  return templates
}

const buildImportedParamValues = (templates: ParamTemplateRow[]) => templates.map(item => ({
  step_name: item.step_name,
  param_field: item.param_field,
  param_value: item.default_value || '',
  param_unit: item.param_unit || ''
}))

const mapProcessTableRows = (rows: Record<string, any>[]) => rows
  .map(row => ({
    id: null as number | null,
    processCode: getImportedValue(row, ['工艺编号', 'process_code', 'processCode']),
    materialCode: getImportedValue(row, ['物料编码', '我司物料编码', 'material_code', 'materialCode']),
    productName: getImportedValue(row, ['材料名称', '产品名称', 'product_name', 'productName']),
    productType: getImportedValue(row, ['产品类型', 'product_type', 'productType', '材料名称', '产品名称', 'product_name', 'productName']),
    spec: getImportedValue(row, ['规格', 'specification', 'spec']),
    incomingSize: getImportedValue(row, ['投料厚度mm', '投料厚度', '来料尺寸', 'incoming_size', 'incomingSize']),
    grindingSpec: getImportedValue(row, ['研磨规格', 'grinding_spec', 'grindingSpec']),
    grindingThickness: getImportedValue(row, ['研磨中心厚度', 'grinding_center_thickness', 'grindingThickness']),
    grindingTolerance: getImportedValue(row, ['研磨公差', 'grinding_tolerance', 'grindingTolerance']),
    roughPolishingSpec: getImportedValue(row, ['粗抛规格', 'rough_polish_spec', 'roughPolishingSpec']),
    polishingThickness: getImportedValue(row, ['抛光中心厚度', 'polishing_center_thickness', 'polishingThickness']),
    roughPolishingTolerance: getImportedValue(row, ['粗抛公差', 'rough_polish_tolerance', 'roughPolishingTolerance']),
    roughness: getImportedValue(row, ['粗糙度', '粗糙', 'roughness']),
    finePolishingSpec: getImportedValue(row, ['精抛规格', 'fine_polish_spec', 'finePolishingSpec']),
    finePolishingThickness: getImportedValue(row, ['精抛中心厚度', 'fine_polish_center_thickness', 'finePolishingThickness']),
    finePolishingTolerance: getImportedValue(row, ['精抛公差', 'fine_polish_tolerance', 'finePolishingTolerance'])
  }))
  .filter(item => item.processCode && item.materialCode)

const buildProcessPayloadFromImportItem = (item: ProcessTableImportItem) => {
  const paramTemplates = buildImportedParamTemplates(item)
  return {
    process_code: item.processCode,
    material_code: item.materialCode,
    product_name: item.productName || item.processCode,
    product_type: item.productType || item.productName || '未分类',
    specification: item.spec,
    incoming_size: item.incomingSize,
    grinding_spec: item.grindingSpec,
    grinding_center_thickness: item.grindingThickness,
    grinding_tolerance: item.grindingTolerance,
    rough_polish_spec: item.roughPolishingSpec,
    polishing_center_thickness: item.polishingThickness,
    rough_polish_tolerance: item.roughPolishingTolerance,
    roughness: item.roughness,
    fine_polish_spec: item.finePolishingSpec,
    fine_polish_center_thickness: item.finePolishingThickness,
    fine_polish_tolerance: item.finePolishingTolerance,
    routes: buildImportedRouteRows(item).map(row => ({
      sequence: row.stepNo,
      step_name: row.stepName,
      step_group: row.stepGroup
    })),
    param_templates: paramTemplates,
    param_values: buildImportedParamValues(paramTemplates)
  }
}

const handleProcessTableImportFileChange = async (uploadFile: any) => {
  const rawFile = uploadFile?.raw as UploadRawFile | undefined
  if (!rawFile) return
  processTableImporting.value = true
  try {
    const workbook = new ExcelJS.Workbook()
    await workbook.xlsx.load(await rawFile.arrayBuffer())
    const sheet = workbook.getWorksheet('工艺流程') || workbook.worksheets[0]
    const rows = readSheetRows(sheet, 2)
    const items = mapProcessTableRows(rows)
    if (!items.length) {
      ElMessage.warning('未解析到有效工艺数据，请检查第2行表头是否包含工艺编号和物料编码')
      return
    }
    const result = await ElMessageBox.confirm(`本次将导入 ${items.length} 条工艺数据，已存在的工艺编码会自动覆盖更新，是否继续？`, '确认批量导入', {
      confirmButtonText: '继续导入',
      cancelButtonText: '取消',
      type: 'warning'
    }).catch(() => false)
    if (!result) return
    let createdCount = 0
    let updatedCount = 0
    let failedCount = 0
    for (const item of items) {
      try {
        const payload = buildProcessPayloadFromImportItem(item)
        const lookupRes: any = await processList({ process_code: item.processCode, page: 1, page_size: 1 })
        const existed = lookupRes.code === 200 ? (lookupRes.data || []).map(toProcessRow).find((row: any) => normalizeProcessCode(row.processCode) === normalizeProcessCode(item.processCode)) : null
        const existedId = existed?.id
        const res: any = existedId
          ? await processUpdate(existedId, payload)
          : await processCreate(payload)
        if (res.code === 200) {
          if (existedId) updatedCount += 1
          else createdCount += 1
        } else {
          failedCount += 1
        }
      } catch (_) {
        failedCount += 1
      }
    }
    ElMessage.success(`导入完成：新增 ${createdCount} 条，更新 ${updatedCount} 条，失败 ${failedCount} 条`)
    fetchList()
  } catch (error: any) {
    ElMessage.error(error.message || '导入失败，请检查Excel格式')
  } finally {
    processTableImporting.value = false
    processTableImportUploadRef.value?.clearFiles()
  }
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
  if (!routeRows.value.length) {
    ElMessage.warning('请先填写开料、研磨、抛光等基础工艺参数')
    return
  }
  ElMessage.success(`已生成 ${routeRows.value.length} 条路线`)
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
  ElMessage.success(`已生成 ${paramTemplates.value.length} 个基础参数`)
}

const syncParamValuesToDefaults = () => {
  let count = 0
  paramTemplates.value.forEach(item => {
    const key = getParamKey(item)
    const value = paramValueMap[key]
    if (value !== undefined && value !== '') {
      item.default_value = value
      count += 1
    }
  })
  ElMessage.success(`已同步 ${count} 个参数默认值`)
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
  const existedValues = buildParamValues()
  let order = 1
  const templates: ParamTemplateRow[] = []
  routeRows.value.forEach(row => {
    const list = defaultTemplatesForStep(row.stepName, order)
    templates.push(...list)
    order += list.length
  })
  fillParamData(templates, existedValues)
  ElMessage.success('已按当前路线生成参数，并保留已填写参数值')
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
  roughness: form.roughness,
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

const resetSearch = () => {
  queryForm.processCode = ''
  queryForm.materialCode = ''
  queryForm.productType = ''
  queryForm.customer = ''
  queryForm.spec = ''
  currentPage.value = 1
  fetchList()
}

const startQuickReuseFromRow = (row: any) => {
  dialogTitle.value = '复用相近工艺生成新工艺'
  resetForm()
  routeCopyForm.sourceProcessCode = row.processCode || ''
  routeCopyForm.copyParams = true
  activeTab.value = 'route'
  dialogVisible.value = true
  loadRouteFromProcess()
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

const handleEdit = async (row: any) => {
  try {
    loading.value = true
    const detail = await fetchProcessByCode(row.processCode)
    const current = detail || row
    dialogTitle.value = '编辑工艺流程'
    Object.assign(form, current)
    originalProcessCode.value = current.processCode || ''
    activeTab.value = 'base'
    routeRows.value = Array.isArray(current.routes)
      ? current.routes.map((item: any) => ({
          stepNo: item.sequence || item.stepNo || 0,
          stepName: item.step_name || item.stepName || '',
          stepGroup: item.step_group || item.stepGroup || ''
        }))
      : []
    fillParamData(current.param_templates || [], current.param_values || [])
    dialogVisible.value = true
  } catch (error: any) {
    ElMessage.error(error.message || '获取工艺详情失败')
  } finally {
    loading.value = false
  }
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

const validateBeforeSave = (saveAs = false) => {
  if (!form.processCode || !form.materialCode) {
    activeTab.value = 'base'
    ElMessage.warning('工艺编码和物料编码为必填项')
    return false
  }
  if (saveAs && form.processCode === originalProcessCode.value) {
    activeTab.value = 'base'
    ElMessage.warning('另存为前请先修改工艺编号，避免覆盖原工艺流程')
    return false
  }
  const validRoutes = routeRows.value.filter(row => row.stepName)
  if (!validRoutes.length) {
    activeTab.value = 'route'
    ElMessage.warning('请至少维护一条工艺路线')
    return false
  }
  const incompleteParams = paramTemplates.value.filter(item => item.is_required && (!item.step_name || !item.param_name || !item.param_field))
  if (incompleteParams.length) {
    activeTab.value = 'param'
    ElMessage.warning('请补全必填参数的工序、名称和字段')
    return false
  }
  normalizeRouteRows()
  return true
}

const validateCurrentStep = () => {
  if (activeTab.value === 'base') {
    if (!form.processCode || !form.materialCode) {
      ElMessage.warning('请先填写工艺编号和我司物料编码')
      return false
    }
  }
  if (activeTab.value === 'route') {
    if (!routeRows.value.length) {
      ElMessage.warning('请先维护至少一条工艺路线')
      return false
    }
    normalizeRouteRows()
  }
  if (activeTab.value === 'param') {
    const incompleteParams = paramTemplates.value.filter(item => item.is_required && (!item.step_name || !item.param_name || !item.param_field))
    if (incompleteParams.length) {
      ElMessage.warning('请补全必填参数的工序、名称和字段')
      return false
    }
  }
  return true
}

const goPrevStep = () => {
  const index = activeStepIndex.value
  const prevTab = wizardTabs[index - 1]
  if (index > 0 && prevTab) {
    activeTab.value = prevTab
  }
}

const goNextStep = () => {
  if (!validateCurrentStep()) {
    return
  }
  const index = activeStepIndex.value
  const nextTab = wizardTabs[index + 1]
  if (index < wizardTabs.length - 1 && nextTab) {
    activeTab.value = nextTab
  }
}

const handleSave = async () => {
  if (!validateBeforeSave()) {
    return
  }
  
  const payload = buildPayload()

  try {
    saving.value = true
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
  } finally {
    saving.value = false
  }
}

const handleSaveAs = async () => {
  if (!isEditMode.value) {
    ElMessage.warning('当前只有编辑已有工艺流程时才能另存为')
    return
  }

  if (!validateBeforeSave(true)) {
    return
  }

  try {
    saving.value = true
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
  } finally {
    saving.value = false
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
  add('粗抛', '粗糙', 'roughness', 'text', '', form.roughness || '')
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
  --page-bg: #eef3f8;
  --card-bg: rgba(255, 255, 255, 0.78);
  --primary: #648DB2;
  --primary-dark: #648DB2;
  --primary-soft: #f2f6fa;
  --accent: #0f766e;
  --accent-soft: #ecfdf5;
  --warning: #b45309;
  --warning-soft: #fffbeb;
  --danger: #dc2626;
  --danger-soft: #fef2f2;
  --text-main: #111827;
  --text-sub: #4b5563;
  --text-muted: #6b7280;
  --border: #d8e2ec;
  --shadow: 0 18px 42px rgba(68, 90, 116, 0.14);
  --inner-shadow: 0 8px 22px rgba(68, 90, 116, 0.06);
  padding: 20px;
  background: linear-gradient(135deg, #eef3f8 0%, #f7f9fc 48%, #edf4f7 100%);
  min-height: calc(100vh - 84px);
}
.process-layout-shell {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 22px;
  border-radius: 24px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92) 0%, rgba(248, 251, 253, 0.9) 100%);
  border: 1px solid rgba(216, 226, 236, 0.95);
  box-shadow: var(--shadow);
}
.process-hero-card {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 24px;
  padding: 26px 28px;
  border-radius: 18px;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.92) 0%, rgba(242, 246, 250, 0.86) 100%);
  color: var(--text-main);
  border: 1px solid rgba(219, 234, 254, 0.9);
  box-shadow: var(--inner-shadow);
}
.hero-content {
  min-width: 0;
}
.hero-eyebrow {
  display: inline-flex;
  margin-bottom: 10px;
  padding: 5px 12px;
  border-radius: 999px;
  background: #dbeafe;
  color: var(--primary-dark);
  font-size: 14px;
  font-weight: 800;
}
.hero-actions {
  display: flex;
  gap: 12px;
  flex-shrink: 0;
  flex-wrap: wrap;
  justify-content: flex-end;
}
.usage-guide-panel {
  color: var(--text-main);
}
.usage-guide-intro {
  padding: 16px 18px;
  border-radius: 14px;
  background: linear-gradient(135deg, #f2f6fa 0%, #eef6ff 100%);
  border: 1px solid #dbeafe;
  color: var(--text-sub);
  line-height: 1.8;
  font-size: 15px;
  font-weight: 700;
}
.usage-guide-section {
  margin-top: 16px;
  padding: 16px 18px;
  border-radius: 14px;
  background: #ffffff;
  border: 1px solid var(--border);
}
.usage-guide-title {
  margin-bottom: 12px;
  font-size: 17px;
  font-weight: 800;
  color: var(--text-main);
}
.usage-guide-item {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 9px 0;
  color: var(--text-sub);
  line-height: 1.7;
  border-bottom: 1px dashed #dbeafe;
}
.usage-guide-item:last-child {
  border-bottom: 0;
}
.usage-guide-item span {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  margin-top: 2px;
  flex-shrink: 0;
  border-radius: 999px;
  background: var(--primary);
  color: #ffffff;
  font-size: 13px;
  font-weight: 800;
}
.usage-guide-text {
  color: var(--text-sub);
  line-height: 1.8;
  font-size: 15px;
}
.relation-section {
  background: #fbfdff;
}
.relation-flow {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 14px;
}
.relation-flow div {
  position: relative;
  padding: 12px 10px;
  border-radius: 12px;
  background: var(--primary-soft);
  border: 1px solid #bfdbfe;
  text-align: center;
  color: var(--primary-dark);
  font-weight: 800;
}
.usage-guide-tip {
  margin-top: 16px;
  padding: 14px 16px;
  border-radius: 14px;
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #92400e;
  line-height: 1.8;
  font-weight: 700;
}
:deep(.usage-guide-dialog .el-dialog) {
  border-radius: 18px;
  overflow: hidden;
}
:deep(.usage-guide-dialog .el-dialog__header) {
  padding: 20px 24px 12px;
  margin-right: 0;
}
:deep(.usage-guide-dialog .el-dialog__title) {
  font-size: 20px;
  font-weight: 800;
}
.page-title {
  font-size: 28px;
  font-weight: 800;
  color: var(--text-main);
  line-height: 1.2;
  margin-bottom: 8px;
}
.quick-button-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 4px 4px;
  border-radius: 0;
  background: transparent;
  border: 0;
  box-shadow: none;
}
.content-card {
  padding: 20px 22px;
  border-radius: 18px;
  background: var(--card-bg);
  border: 1px solid rgba(216, 226, 236, 0.86);
  box-shadow: var(--inner-shadow);
  backdrop-filter: blur(8px);
}
.section-title-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}
.section-title {
  font-size: 18px;
  font-weight: 800;
  color: var(--text-main);
}
.section-subtitle {
  margin-top: 4px;
  font-size: 14px;
  color: var(--text-muted);
}
.query-grid-form {
  display: grid;
  grid-template-columns: repeat(3, minmax(220px, 1fr));
  gap: 10px 18px;
}
.query-grid-form :deep(.el-form-item) {
  margin-bottom: 0;
}
.query-actions :deep(.el-form-item__content) {
  align-items: flex-end;
}
.table-card {
  overflow: hidden;
}
.table-title-row {
  align-items: flex-start;
}
.banner-desc {
  font-size: 15px;
  color: var(--text-sub);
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
  background: #ffffff;
  border: 1px solid #bfdbfe;
  color: var(--primary-dark);
  font-size: 15px;
  font-weight: 700;
}
.process-overview-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 0;
}
.overview-card {
  padding: 18px 20px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.62);
  border: 1px solid rgba(216, 226, 236, 0.74);
  box-shadow: none;
}
.overview-card.warning-card,
.overview-card.success-card,
.overview-card.info-card {
  background: rgba(255, 255, 255, 0.62);
}
.overview-label {
  font-size: 15px;
  font-weight: 700;
  color: var(--text-sub);
  margin-bottom: 8px;
}
.overview-value {
  font-size: 32px;
  line-height: 1;
  font-weight: 800;
  color: var(--text-main);
  margin-bottom: 8px;
}
.overview-tip {
  font-size: 14px;
  color: var(--text-muted);
}
.dialog-progress-panel {
  padding: 14px 18px;
  margin-bottom: 14px;
  border-radius: 12px;
  background: var(--primary-soft);
  border: 1px solid #bfdbfe;
}
.progress-info {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 10px;
}
.progress-title {
  font-size: 16px;
  font-weight: 800;
  color: var(--text-main);
}
.progress-desc {
  font-size: 14px;
  color: var(--text-sub);
}
.wizard-panel {
  padding: 16px 18px;
  margin-bottom: 14px;
  border-radius: 12px;
  background: var(--card-bg);
  border: 1px solid var(--border);
}
.wizard-tabs :deep(.el-tabs__header) {
  margin-bottom: 18px;
}
.confirm-panel {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 320px;
  gap: 18px;
}
.confirm-main-card,
.confirm-side-card {
  padding: 18px;
  border-radius: 14px;
  background: var(--card-bg);
  border: 1px solid var(--border);
}
.confirm-side-card {
  background: var(--primary-soft);
  border-color: #bfdbfe;
}
.confirm-title {
  font-size: 17px;
  font-weight: 800;
  color: var(--text-main);
  margin-bottom: 8px;
}
.confirm-desc {
  color: var(--text-sub);
  line-height: 1.7;
  margin-bottom: 16px;
}
.suggestion-item {
  position: relative;
  padding: 10px 0 10px 18px;
  color: var(--text-sub);
  line-height: 1.6;
  border-bottom: 1px dashed #bfdbfe;
}
.suggestion-item::before {
  content: '';
  position: absolute;
  left: 0;
  top: 19px;
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--primary);
}
.suggestion-item:last-child {
  border-bottom: 0;
}
.wizard-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}
.wizard-footer-tip {
  color: var(--text-sub);
  font-size: 14px;
  text-align: left;
}
.wizard-footer-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  flex-wrap: wrap;
}
.route-guide-box,
.param-guide-box {
  padding: 14px 16px;
  margin-bottom: 14px;
  background: var(--primary-soft);
  border: 1px solid #bfdbfe;
  border-radius: 10px;
}
.route-guide-title {
  font-size: 15px;
  font-weight: 800;
  color: var(--text-main);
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
  background: var(--card-bg);
  border: 1px solid var(--border);
  border-radius: 10px;
}
.param-step-title {
  margin-bottom: 12px;
  padding-left: 8px;
  border-left: 4px solid var(--primary);
  font-size: 16px;
  font-weight: 800;
  color: var(--text-main);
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
  display: block;
  margin-bottom: 10px;
  padding: 4px 0;
  border-radius: 6px;
}
.column-checkbox:hover {
  background-color: transparent;
}
.table-action {
  font-weight: 700;
}
.reuse-action {
  color: var(--warning);
}
.reuse-action:hover,
.reuse-action:focus {
  color: #92400e;
}
.edit-action {
  color: var(--primary);
}
.edit-action:hover,
.edit-action:focus {
  color: var(--primary-dark);
}
.delete-action {
  color: var(--danger);
}
.delete-action:hover,
.delete-action:focus {
  color: #991b1b;
}
:deep(.process-flow-container .el-button--primary),
:deep(.process-flow-container .el-button--success),
:deep(.process-flow-container .el-button--warning) {
  color: #ffffff;
  font-weight: 700;
}
:deep(.process-flow-container .el-button--primary) {
  background-color: #648DB2;
  border-color: #648DB2;
}
:deep(.process-flow-container .el-button--primary:hover),
:deep(.process-flow-container .el-button--primary:focus) {
  background-color: #648DB2;
  border-color: #648DB2;
}
:deep(.process-flow-container .el-button.is-plain) {
  background: #ffffff;
  color: var(--primary-dark);
  border-color: #bfdbfe;
}
:deep(.process-flow-container .el-button.is-plain:hover),
:deep(.process-flow-container .el-button.is-plain:focus) {
  background: var(--primary-soft);
  color: var(--primary-dark);
  border-color: #93c5fd;
}
:deep(.process-flow-container .el-table th.el-table__cell) {
  background: #f8fafc !important;
  color: var(--text-main) !important;
}
:deep(.process-flow-container .el-tabs__item.is-active) {
  color: inherit;
  font-weight: inherit;
}
:deep(.process-flow-container .el-tabs__active-bar) {
  display: none;
}
:deep(.process-flow-container .el-step__title.is-process),
:deep(.process-flow-container .el-step__title.is-success) {
  color: var(--primary-dark);
}
:deep(.process-flow-container .el-step__head.is-process),
:deep(.process-flow-container .el-step__head.is-success) {
  color: var(--primary);
  border-color: var(--primary);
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
@media (max-width: 1200px) {
  .process-guide-grid,
  .query-grid-form {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .process-overview-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 768px) {
  .process-flow-container {
    padding: 12px;
  }
  .process-layout-shell {
    gap: 12px;
    padding: 14px;
    border-radius: 18px;
  }
  .process-hero-card {
    flex-direction: column;
  }
  .hero-actions {
    width: 100%;
    flex-direction: column;
  }
  .quick-button-bar,
  .query-grid-form,
  .process-overview-grid,
  .confirm-panel,
  .relation-flow {
    grid-template-columns: 1fr;
  }
  .quick-button-bar {
    align-items: stretch;
    flex-direction: column;
  }
  .section-title-row {
    flex-direction: column;
    align-items: flex-start;
  }
  .progress-info {
    flex-direction: column;
  }
}
</style>
