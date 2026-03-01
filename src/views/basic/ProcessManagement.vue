<template>
  <div class="process-management-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>工艺流程管理</span>
          <el-button type="primary" @click="handleAdd">新增工艺</el-button>
        </div>
      </template>

      <!-- 筛选栏 -->
      <div class="filter-bar">
        <el-form :inline="true" :model="searchForm">
          <el-form-item label="工艺名称">
            <el-input v-model="searchForm.name" placeholder="请输入工艺名称" />
          </el-form-item>
          <el-form-item label="产品类型">
            <el-select v-model="searchForm.type" placeholder="全部类型" clearable>
              <el-option label="双抛片" value="double_polished" />
              <el-option label="单抛片" value="single_polished" />
              <el-option label="毛坯片" value="raw" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
            <el-button @click="resetSearch">重置</el-button>
          </el-form-item>
        </el-form>
      </div>

      <!-- 工艺列表表格 -->
      <el-table :data="tableData" border style="width: 100%">
        <el-table-column prop="code" label="工艺编号" width="150" sortable />
        <el-table-column prop="name" label="工艺名称" min-width="180" />
        <el-table-column prop="productType" label="适用产品" width="120">
           <template #default="scope">
             <el-tag>{{ getProductTypeName(scope.row.productType) }}</el-tag>
           </template>
        </el-table-column>
        <el-table-column prop="version" label="版本号" width="100" align="center" />
        <el-table-column prop="creator" label="创建人" width="120" />
        <el-table-column prop="createDate" label="创建日期" width="180" sortable />
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="scope">
            <el-button size="small" @click="handleEdit(scope.row)">编辑</el-button>
            <el-button
              size="small"
              type="danger"
              @click="handleDelete(scope.row)"
            >删除</el-button>
             <el-button size="small" type="success" @click="handleCopy(scope.row)">复制</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <!-- 新增/编辑工艺弹窗 (宽屏) -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogType === 'add' ? '新增工艺流程' : '编辑工艺流程'"
      width="80%"
      top="5vh"
    >
      <el-form
        ref="processFormRef"
        :model="processForm"
        :rules="rules"
        label-width="120px"
        class="process-form"
      >
        <el-tabs v-model="activeTab">
          <!-- 分组1: 基础信息 -->
          <el-tab-pane label="基础信息" name="basic">
            <div class="form-section">
              <el-row :gutter="20">
                <el-col :span="8">
                  <el-form-item label="工艺名称" prop="name">
                    <el-input v-model="processForm.name" placeholder="请输入工艺名称" />
                  </el-form-item>
                </el-col>
                <el-col :span="8">
                  <el-form-item label="工艺编号" prop="code">
                    <el-input v-model="processForm.code" placeholder="自动生成/手动输入" />
                  </el-form-item>
                </el-col>
                <el-col :span="8">
                  <el-form-item label="适用产品" prop="productType">
                    <el-select v-model="processForm.productType" placeholder="请选择" style="width: 100%">
                      <el-option label="双抛片" value="double_polished" />
                      <el-option label="单抛片" value="single_polished" />
                      <el-option label="毛坯片" value="raw" />
                    </el-select>
                  </el-form-item>
                </el-col>
                <el-col :span="8">
                  <el-form-item label="版本号" prop="version">
                    <el-input v-model="processForm.version" placeholder="v1.0" />
                  </el-form-item>
                </el-col>
                <el-col :span="8">
                  <el-form-item label="创建人" prop="creator">
                    <el-input v-model="processForm.creator" />
                  </el-form-item>
                </el-col>
                 <el-col :span="8">
                  <el-form-item label="生效日期" prop="effectiveDate">
                    <el-date-picker v-model="processForm.effectiveDate" type="date" placeholder="选择日期" style="width: 100%" />
                  </el-form-item>
                </el-col>
                <el-col :span="24">
                  <el-form-item label="备注说明">
                    <el-input v-model="processForm.remark" type="textarea" :rows="3" />
                  </el-form-item>
                </el-col>
              </el-row>
            </div>
          </el-tab-pane>

          <!-- 分组2: 核心参数 (模拟26个参数的一部分) -->
          <el-tab-pane label="核心参数" name="params">
             <div class="form-section-title">加工参数</div>
             <el-row :gutter="20">
                <el-col :span="6" v-for="i in 8" :key="`p1-${i}`">
                  <el-form-item :label="`加工参数 ${i}`">
                    <el-input v-model="processForm.params[`p1_${i}`]" placeholder="数值/单位" />
                  </el-form-item>
                </el-col>
             </el-row>

             <el-divider />

             <div class="form-section-title">环境参数</div>
             <el-row :gutter="20">
                <el-col :span="6" v-for="i in 8" :key="`p2-${i}`">
                  <el-form-item :label="`环境参数 ${i}`">
                    <el-input v-model="processForm.params[`p2_${i}`]" placeholder="温度/湿度等" />
                  </el-form-item>
                </el-col>
             </el-row>

             <el-divider />

             <div class="form-section-title">设备设定</div>
             <el-row :gutter="20">
                <el-col :span="6" v-for="i in 4" :key="`p3-${i}`">
                  <el-form-item :label="`设备参数 ${i}`">
                     <el-input v-model="processForm.params[`p3_${i}`]" />
                  </el-form-item>
                </el-col>
             </el-row>
          </el-tab-pane>

          <!-- 分组3: 工序流程自定义 -->
          <el-tab-pane label="工序流程" name="steps">
            <div class="steps-config-container">
              <el-row :gutter="20">
                <!-- 左侧：可选工序 -->
                <el-col :span="10">
                  <el-card shadow="never" header="可选工序库">
                    <div class="step-list source-list">
                      <div
                        v-for="step in availableSteps"
                        :key="step.id"
                        class="step-item"
                        @click="addStep(step)"
                      >
                        {{ step.name }}
                        <el-icon><Plus /></el-icon>
                      </div>
                    </div>
                  </el-card>
                </el-col>

                <!-- 中间：操作 -->
                <el-col :span="4" class="step-actions">
                   <div style="text-align: center; color: #909399;">
                     <p>点击左侧添加</p>
                     <p>拖拽右侧排序</p>
                     <p>(暂未实现拖拽，请用按钮)</p>
                   </div>
                </el-col>

                <!-- 右侧：已选工序 -->
                <el-col :span="10">
                  <el-card shadow="never" header="当前流程 (按顺序执行)">
                     <div class="step-list target-list">
                      <div
                        v-for="(step, index) in processForm.steps"
                        :key="index"
                        class="step-item selected"
                      >
                        <span class="step-index">{{ index + 1 }}</span>
                        {{ step.name }}
                        <div class="item-actions">
                          <el-button link size="small" @click="moveStep(index, -1)" :disabled="index === 0">
                            <el-icon><Top /></el-icon>
                          </el-button>
                          <el-button link size="small" @click="moveStep(index, 1)" :disabled="index === processForm.steps.length - 1">
                            <el-icon><Bottom /></el-icon>
                          </el-button>
                          <el-button link type="danger" size="small" @click="removeStep(index)">
                            <el-icon><Close /></el-icon>
                          </el-button>
                        </div>
                      </div>
                      <div v-if="processForm.steps.length === 0" class="empty-tip">
                        暂无工序，请从左侧添加
                      </div>
                    </div>
                  </el-card>
                </el-col>
              </el-row>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm(processFormRef)">
            保存工艺
          </el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { Search, Plus, Close, Top, Bottom } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import dayjs from 'dayjs'

// --- 数据定义 ---
interface ProcessStep {
  id: string
  name: string
}

interface Process {
  id: number
  code: string
  name: string
  productType: string
  version: string
  creator: string
  createDate: string
  effectiveDate: string
  remark: string
  params: Record<string, string> // 存放26个参数
  steps: ProcessStep[]
}

const searchForm = reactive({
  name: '',
  type: ''
})

const tableData = ref<Process[]>([])
const dialogVisible = ref(false)
const dialogType = ref<'add' | 'edit'>('add')
const activeTab = ref('basic')
const processFormRef = ref<FormInstance>()

// 模拟初始数据
const mockData: Process[] = [
  {
    id: 1,
    code: 'PR-2023-001',
    name: '4英寸双抛标准工艺',
    productType: 'double_polished',
    version: 'v1.0',
    creator: '张工',
    createDate: '2023-01-01',
    effectiveDate: '2023-01-01',
    remark: '标准量产工艺',
    params: { p1_1: '500', p2_1: '25' },
    steps: [
      { id: 's1', name: '切片' },
      { id: 's2', name: '研磨' },
      { id: 's3', name: '抛光' },
      { id: 's4', name: '清洗' },
      { id: 's5', name: '检验' },
      { id: 's6', name: '包装' }
    ]
  }
]

const processForm = reactive<Process>({
  id: 0,
  code: '',
  name: '',
  productType: '',
  version: 'v1.0',
  creator: '当前用户',
  createDate: '',
  effectiveDate: '',
  remark: '',
  params: {},
  steps: []
})

// 初始化26个参数的key
for(let i=1; i<=8; i++) processForm.params[`p1_${i}`] = ''
for(let i=1; i<=8; i++) processForm.params[`p2_${i}`] = ''
for(let i=1; i<=4; i++) processForm.params[`p3_${i}`] = ''

const rules = reactive<FormRules>({
  name: [{ required: true, message: '请输入工艺名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入工艺编号', trigger: 'blur' }],
  productType: [{ required: true, message: '请选择适用产品', trigger: 'change' }],
  version: [{ required: true, message: '请输入版本号', trigger: 'blur' }]
})

// 可选工序库
const availableSteps = ref<ProcessStep[]>([
  { id: 's1', name: '切片' },
  { id: 's2', name: '研磨' },
  { id: 's3', name: '抛光' },
  { id: 's4', name: '清洗' },
  { id: 's5', name: '检验' },
  { id: 's6', name: '包装' },
  { id: 's7', name: '倒角' },
  { id: 's8', name: '激光打标' },
  { id: 's9', name: '退火' },
  { id: 's10', name: '外延' }
])

// --- 方法 ---

const getProductTypeName = (type: string) => {
  const map: Record<string, string> = {
    'double_polished': '双抛片',
    'single_polished': '单抛片',
    'raw': '毛坯片'
  }
  return map[type] || type
}

const handleSearch = () => {
  // 模拟前端搜索
  let result = mockData
  if (searchForm.name) {
    result = result.filter((item: Process) => item.name.includes(searchForm.name))
  }
  if (searchForm.type) {
    result = result.filter((item: Process) => item.productType === searchForm.type)
  }
  tableData.value = result
}

const resetSearch = () => {
  searchForm.name = ''
  searchForm.type = ''
  handleSearch()
}

const handleAdd = () => {
  dialogType.value = 'add'
  activeTab.value = 'basic'
  
  // 重置表单
  processForm.id = 0
  processForm.code = `PR-${dayjs().format('YYYYMMDD')}-${Math.floor(Math.random()*100)}`
  processForm.name = ''
  processForm.productType = ''
  processForm.version = 'v1.0'
  processForm.creator = 'Admin'
  processForm.createDate = dayjs().format('YYYY-MM-DD')
  processForm.effectiveDate = dayjs().format('YYYY-MM-DD')
  processForm.remark = ''
  processForm.steps = []
  // 清空参数
  for(const key in processForm.params) processForm.params[key] = ''

  dialogVisible.value = true
}

const handleEdit = (row: Process) => {
  dialogType.value = 'edit'
  activeTab.value = 'basic'
  
  // 填充表单 (深拷贝)
  Object.assign(processForm, JSON.parse(JSON.stringify(row)))
  
  dialogVisible.value = true
}

const handleCopy = (row: Process) => {
   // 复制逻辑：打开新增弹窗，但填充数据
   handleAdd()
   // 覆盖部分数据
   processForm.name = `${row.name} (副本)`
   processForm.productType = row.productType
   processForm.params = JSON.parse(JSON.stringify(row.params))
   processForm.steps = JSON.parse(JSON.stringify(row.steps))
   ElMessage.info('已复制工艺数据，请修改后保存')
}

const handleDelete = (row: Process) => {
  ElMessageBox.confirm('确认删除该工艺流程吗？', '警告', { type: 'warning' })
    .then(() => {
      const index = tableData.value.findIndex((item: Process) => item.id === row.id)
      if (index !== -1) {
        tableData.value.splice(index, 1)
        ElMessage.success('删除成功')
      }
    })
    .catch(() => {})
}

// 工序操作
const addStep = (step: ProcessStep) => {
  processForm.steps.push({ ...step }) // 添加副本
}

const removeStep = (index: number) => {
  processForm.steps.splice(index, 1)
}

const moveStep = (index: number, direction: number) => {
  const newIndex = index + direction
  if (newIndex < 0 || newIndex >= processForm.steps.length) return
  
  const temp = processForm.steps[index]
  const target = processForm.steps[newIndex]
  
  if (temp && target) {
    processForm.steps[index] = target
    processForm.steps[newIndex] = temp
  }
}

const submitForm = async (formEl: FormInstance | undefined) => {
  if (!formEl) return
  await formEl.validate((valid) => {
    if (valid) {
      if (dialogType.value === 'add') {
        const newProcess = { ...processForm, id: Date.now(), createDate: dayjs().format('YYYY-MM-DD') }
        // 简单深拷贝 params 和 steps
        newProcess.params = JSON.parse(JSON.stringify(processForm.params))
        newProcess.steps = JSON.parse(JSON.stringify(processForm.steps))
        
        tableData.value.push(newProcess)
        // 同步到 mockData 以便搜索
        mockData.push(newProcess)
        ElMessage.success('新增成功')
      } else {
        const index = tableData.value.findIndex((p: Process) => p.id === processForm.id)
        if (index !== -1) {
          const updated = { ...processForm }
          updated.params = JSON.parse(JSON.stringify(processForm.params))
          updated.steps = JSON.parse(JSON.stringify(processForm.steps))
          tableData.value[index] = updated
          
          // 更新 mockData
          const mockIndex = mockData.findIndex((p: Process) => p.id === processForm.id)
          if (mockIndex !== -1) mockData[mockIndex] = updated
          
          ElMessage.success('更新成功')
        }
      }
      dialogVisible.value = false
    }
  })
}

onMounted(() => {
  tableData.value = mockData
})
</script>

<style scoped>
.process-management-container {
  padding: 20px;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.filter-bar {
  margin-bottom: 20px;
}
.form-section-title {
  font-size: 16px;
  font-weight: bold;
  margin-bottom: 15px;
  color: #303133;
  padding-left: 10px;
  border-left: 4px solid #409EFF;
}

/* 工序配置样式 */
.steps-config-container {
  height: 400px;
}
.step-list {
  height: 300px;
  overflow-y: auto;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  padding: 10px;
}
.step-item {
  padding: 8px 10px;
  margin-bottom: 8px;
  background-color: #F5F7FA;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  justify-content: space-between;
  align-items: center;
  transition: all 0.3s;
}
.step-item:hover {
  background-color: #E6E8EB;
}
.step-item.selected {
  background-color: #e6f1fc;
  border: 1px solid #d3e5f8;
  cursor: default;
}
.step-index {
  display: inline-block;
  width: 20px;
  height: 20px;
  background-color: #50799E;
  color: white;
  border-radius: 50%;
  text-align: center;
  line-height: 20px;
  font-size: 12px;
  margin-right: 10px;
}
.step-actions {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  height: 300px;
}
.empty-tip {
  text-align: center;
  color: #909399;
  margin-top: 50px;
}
</style>
