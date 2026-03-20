<template>
  <div class="contract-review-container">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>合同评审表</span>
          <div class="header-actions">
            <el-button type="primary" @click="handleSave">
              <el-icon><Check /></el-icon> 保存
            </el-button>
          </div>
        </div>
      </template>

      <el-form :model="form" label-width="120px" class="review-form">
        <!-- 顶部信息栏 -->
        <div class="section-container">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="客户采购单号">
                <el-input v-model="form.purchaseOrderNo" placeholder="请输入客户采购单号" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="客户名称/代码">
                <el-input v-model="form.customerName" placeholder="请输入客户名称或代码" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="备注">
                <el-input v-model="form.remark" placeholder="请输入备注" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="工艺编码">
                <div class="input-with-button">
                  <el-input v-model="form.processCode" placeholder="请选择工艺编码" readonly />
                  <el-button type="primary" plain @click="handleSelectProcess">选取</el-button>
                </div>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="数量">
                <el-input-number v-model="form.quantity" :min="1" style="width: 100%" />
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
              <el-form-item label="产品名称">
                <el-input v-model="form.productName" />
              </el-form-item>
              <el-form-item label="产品规格">
                <el-input v-model="form.productSpec" />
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
                <el-input v-model="form.productionConfirmUser" placeholder="请输入确认人姓名" />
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
                <el-input v-model="form.techConfirmUser" />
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
                <el-input v-model="form.qualityConfirmUser" />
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
import { reactive, ref } from 'vue'
import { Check } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { contractReviewCreate, type ContractReviewPayload } from '@/api/contractReview'

const loading = ref(false)

const form = reactive<ContractReviewPayload>({
  purchaseOrderNo: '',
  customerName: '',
  remark: '',
  processCode: '',
  quantity: 0,
  
  // 客户要求
  customerMaterialNo: '',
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
  
  // 总经理
  isApproved: false,
  isIssued: false,
  productionOrderNo: '',
  qualityRequirement: '',
  orderQuantity: 0,
  price: 0,
  deliveryDate: ''
})

const handleSelectProcess = () => {
  ElMessage.info('功能开发中：打开工艺编码选择弹窗')
}

const handleSave = async () => {
  if (!form.purchaseOrderNo || !form.customerName) {
    ElMessage.warning('请填写客户采购单号和客户名称')
    return
  }
  
  loading.value = true
  try {
    const res = await contractReviewCreate(form)
    if (res.code === 200) {
      ElMessage.success('合同评审保存成功')
      // 可选：清空表单或者跳转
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
