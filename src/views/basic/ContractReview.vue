<template>
  <div class="contract-review-container">
    <el-card class="review-card" v-loading="loading">
      <div class="page-title-container">
        <div>
          <div class="page-title">合同评审表</div>
          <div class="page-subtitle">正式评审单据，覆盖客户要求、生产、技术、品质、审批与下达信息</div>
        </div>
        <div class="header-actions">
          <el-button @click="handleBack">返回列表</el-button>
          <el-button v-if="!isViewMode" type="primary" :loading="saving" :disabled="isIssuedLocked" @click="handleSave">
            <el-icon><Check /></el-icon> 保存
          </el-button>
        </div>
      </div>

      <div class="status-bar">
        <div class="status-item">
          <span>评审单号</span>
          <strong>{{ form.reviewNo || '保存后生成' }}</strong>
        </div>
        <div class="status-item">
          <span>评审状态</span>
          <el-tag :type="getReviewStatusType(form.reviewStatus)">{{ getReviewStatusText(form.reviewStatus) }}</el-tag>
        </div>
        <div class="status-item">
          <span>审批状态</span>
          <el-tag :type="getApprovalStatusType(form.approvalStatus)">{{ getApprovalStatusText(form.approvalStatus) }}</el-tag>
        </div>
        <div class="status-item">
          <span>下达状态</span>
          <el-tag :type="form.isIssued ? 'primary' : 'info'">{{ form.isIssued ? '已下达' : '未下达' }}</el-tag>
        </div>
      </div>

      <el-alert
        v-if="isIssuedLocked"
        title="当前合同评审已下达生产，核心内容已锁定，只允许查看。"
        type="warning"
        :closable="false"
        class="lock-alert"
      />

      <el-form ref="formRef" :model="form" :rules="rules" label-width="130px" class="review-form" :disabled="isFormReadonly">
        <div class="section-container">
          <div class="section-title">一、单据基础信息</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="评审日期" prop="reviewDate">
                <el-date-picker v-model="form.reviewDate" type="date" value-format="YYYY-MM-DD" placeholder="选择评审日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="创建人">
                <QuickCreateSelect
                  v-model="form.createdBy"
                  placeholder="选择或输入创建人"
                  :options="employeeOptions"
                  add-dialog-title="新增创建人"
                  add-dialog-message="请输入创建人姓名"
                  add-input-placeholder="请输入创建人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="创建部门">
                <el-input v-model="form.createdDept" placeholder="请输入创建部门" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="来源类型">
                <el-select v-model="form.sourceType" placeholder="请选择来源类型" style="width: 100%">
                  <el-option label="手工录入" value="manual" />
                  <el-option label="生产单转入" value="production_order" />
                  <el-option label="客户采购单转入" value="purchase_order" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="section-container">
          <div class="section-title">二、客户与订单信息</div>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="客户采购单号" prop="purchaseOrderNo">
                <QuickCreateSelect v-model="form.purchaseOrderNo" placeholder="选择或输入采购单号" :options="orderOptions" @change="handleOrderChange" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="客户名称/代码" prop="customerName">
                <QuickCreateSelect v-model="form.customerName" placeholder="选择或输入客户" :options="customerOptions" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="客户订单日期">
                <el-date-picker v-model="form.customerOrderDate" type="date" value-format="YYYY-MM-DD" placeholder="选择客户订单日期" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="客户联系人">
                <el-input v-model="form.customerContact" placeholder="请输入客户联系人" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="客户电话">
                <el-input v-model="form.customerPhone" placeholder="请输入客户电话" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="交期" prop="deliveryDate">
                <el-date-picker v-model="form.deliveryDate" type="date" value-format="YYYY-MM-DD" placeholder="选择交期" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="工艺编码" prop="processCode">
                <el-select v-model="form.processCode" filterable clearable placeholder="请选择工艺编码" style="width: 100%">
                  <el-option v-for="item in processCatalogs" :key="item.catalog_id" :label="item.process_code" :value="item.process_code" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="数量" prop="quantity">
                <el-input-number v-model="form.quantity" :min="1" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="单位">
                <el-input v-model="form.unit" placeholder="例如：PCS、套、件" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="备注">
            <el-input v-model="form.remark" type="textarea" :rows="2" placeholder="请输入备注" />
          </el-form-item>
        </div>

        <div class="section-container">
          <div class="section-title">三、产品与质量要求</div>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="客户物料号">
                <el-input v-model="form.customerMaterialNo" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="产品资料">
                <el-select v-model="form.productId" filterable clearable placeholder="请选择产品资料" style="width: 100%" @change="handleProductChange">
                  <el-option v-for="item in productOptions" :key="item.product_id || item.id" :label="buildProductLabel(item)" :value="item.product_id || item.id" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="产品编码">
                <el-input v-model="form.productCode" disabled placeholder="选择产品后自动带入" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="产品名称" prop="productName">
                <el-input v-model="form.productName" :readonly="Boolean(form.productId)" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="产品规格">
                <el-input v-model="form.productSpec" :readonly="Boolean(form.productId)" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="包装要求">
                <el-input v-model="form.packageRequirement" placeholder="请输入包装要求" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="品质要求" prop="qualityRequirement">
                <el-input v-model="form.qualityRequirement" type="textarea" :rows="4" placeholder="请输入品质要求" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="详细描述">
                <el-input v-model="form.productDesc" type="textarea" :rows="4" placeholder="请输入产品要求详细描述" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="section-container">
          <div class="section-title">四、生产管理部评审</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="生产结论">
                <el-select v-model="form.productionConclusion" style="width: 100%">
                  <el-option label="待确认" value="pending" />
                  <el-option label="通过" value="pass" />
                  <el-option label="有条件通过" value="conditional" />
                  <el-option label="不通过" value="reject" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认人">
                <QuickCreateSelect
                  v-model="form.productionConfirmUser"
                  placeholder="选择或输入确认人"
                  :options="employeeOptions"
                  add-dialog-title="新增确认人"
                  add-dialog-message="请输入生产管理部确认人姓名"
                  add-input-placeholder="请输入确认人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认时间">
                <el-date-picker v-model="form.productionConfirmTime" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择确认时间" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="风险等级">
                <el-select v-model="form.productionRiskLevel" style="width: 100%">
                  <el-option label="无" value="none" />
                  <el-option label="低" value="low" />
                  <el-option label="中" value="medium" />
                  <el-option label="高" value="high" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="产能满足">
                <el-select v-model="form.capacitySatisfied" style="width: 100%">
                  <el-option label="待确认" value="unknown" />
                  <el-option label="是" value="yes" />
                  <el-option label="否" value="no" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="交期满足">
                <el-select v-model="form.deliverySatisfied" style="width: 100%">
                  <el-option label="待确认" value="unknown" />
                  <el-option label="是" value="yes" />
                  <el-option label="否" value="no" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="物料齐套">
                <el-select v-model="form.materialReadyStatus" style="width: 100%">
                  <el-option label="待确认" value="unknown" />
                  <el-option label="齐套" value="ready" />
                  <el-option label="部分齐套" value="partial" />
                  <el-option label="不齐套" value="not_ready" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="库存状态">
                <el-select v-model="form.stockStatus" style="width: 100%">
                  <el-option label="有库存" value="有库存" />
                  <el-option label="不足" value="不足" />
                  <el-option label="无" value="无" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="接单时间">
                <el-date-picker v-model="form.receiveDate" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="回签时间">
                <el-date-picker v-model="form.signBackDate" type="date" value-format="YYYY-MM-DD" placeholder="选择日期" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="重新采购时间">
                <el-date-picker v-model="form.repurchaseDate" type="date" value-format="YYYY-MM-DD" placeholder="选择到货时间" style="width: 100%" :disabled="form.stockStatus === '有库存'" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="生产意见">
                <el-input v-model="form.productionComment" type="textarea" :rows="3" placeholder="请输入生产评审意见" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="生产风险说明">
                <el-input v-model="form.productionRiskDesc" type="textarea" :rows="3" placeholder="请输入生产风险说明" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="section-container">
          <div class="section-title">五、技术部评审</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="技术结论">
                <el-select v-model="form.techConclusion" style="width: 100%">
                  <el-option label="待确认" value="pending" />
                  <el-option label="通过" value="pass" />
                  <el-option label="有条件通过" value="conditional" />
                  <el-option label="不通过" value="reject" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认人">
                <QuickCreateSelect
                  v-model="form.techConfirmUser"
                  placeholder="选择或输入确认人"
                  :options="employeeOptions"
                  add-dialog-title="新增确认人"
                  add-dialog-message="请输入技术部确认人姓名"
                  add-input-placeholder="请输入确认人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认时间">
                <el-date-picker v-model="form.techConfirmTime" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择确认时间" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="技术风险">
                <el-select v-model="form.techRiskLevel" style="width: 100%">
                  <el-option label="无" value="none" />
                  <el-option label="低" value="low" />
                  <el-option label="中" value="medium" />
                  <el-option label="高" value="high" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="8">
              <el-form-item label="工艺成熟度">
                <el-select v-model="form.processMature" style="width: 100%">
                  <el-option label="待确认" value="unknown" />
                  <el-option label="已成熟" value="mature" />
                  <el-option label="需开发" value="develop" />
                  <el-option label="不可实现" value="impossible" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="是否打样">
                <el-switch v-model="form.needSample" active-text="是" inactive-text="否" />
              </el-form-item>
            </el-col>
            <el-col :span="8">
              <el-form-item label="特殊设备">
                <el-switch v-model="form.needSpecialEquipment" active-text="需要" inactive-text="不需要" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="工艺要求">
                <el-input v-model="form.techRequirement" type="textarea" :rows="3" placeholder="请输入工艺要求" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="技术意见">
                <el-input v-model="form.techComment" type="textarea" :rows="3" placeholder="请输入技术意见" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="技术风险说明">
            <el-input v-model="form.techRiskDesc" type="textarea" :rows="2" placeholder="请输入技术风险说明" />
          </el-form-item>
        </div>

        <div class="section-container">
          <div class="section-title">六、品质部评审</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="品质结论">
                <el-select v-model="form.qualityConclusion" style="width: 100%">
                  <el-option label="待确认" value="pending" />
                  <el-option label="通过" value="pass" />
                  <el-option label="有条件通过" value="conditional" />
                  <el-option label="不通过" value="reject" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认人">
                <QuickCreateSelect
                  v-model="form.qualityConfirmUser"
                  placeholder="选择或输入确认人"
                  :options="employeeOptions"
                  add-dialog-title="新增确认人"
                  add-dialog-message="请输入品质部确认人姓名"
                  add-input-placeholder="请输入确认人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="确认时间">
                <el-date-picker v-model="form.qualityConfirmTime" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="选择确认时间" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="品质风险">
                <el-select v-model="form.qualityRiskLevel" style="width: 100%">
                  <el-option label="无" value="none" />
                  <el-option label="低" value="low" />
                  <el-option label="中" value="medium" />
                  <el-option label="高" value="high" />
                </el-select>
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="检验标准">
                <el-input v-model="form.inspectionStandard" placeholder="请输入检验标准" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="检验报告">
                <el-switch v-model="form.needInspectionReport" active-text="需要" inactive-text="不需要" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="品质意见">
                <el-input v-model="form.qualityComment" type="textarea" :rows="3" placeholder="请输入品质意见" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="品质风险说明">
                <el-input v-model="form.qualityRiskDesc" type="textarea" :rows="3" placeholder="请输入品质风险说明" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="section-container approval-section">
          <div class="section-title">七、总经理审批</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="审批状态">
                <el-select v-model="form.approvalStatus" style="width: 100%">
                  <el-option label="待审批" value="pending" />
                  <el-option label="审批通过" value="approved" />
                  <el-option label="审批驳回" value="rejected" />
                  <el-option label="有条件通过" value="conditional" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="审批人">
                <QuickCreateSelect
                  v-model="form.approvalUser"
                  placeholder="选择或输入审批人"
                  :options="employeeOptions"
                  add-dialog-title="新增审批人"
                  add-dialog-message="请输入总经理审批人姓名"
                  add-input-placeholder="请输入审批人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="审批时间">
                <el-date-picker v-model="form.approvalTime" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="审批后自动记录" style="width: 100%" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="是否通过">
                <el-switch v-model="form.isApproved" active-text="通过" inactive-text="未通过" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-row :gutter="20">
            <el-col :span="12">
              <el-form-item label="审批意见">
                <el-input v-model="form.approvalComment" type="textarea" :rows="3" placeholder="请输入审批意见" />
              </el-form-item>
            </el-col>
            <el-col :span="12">
              <el-form-item label="驳回原因">
                <el-input v-model="form.rejectReason" type="textarea" :rows="3" placeholder="驳回时必填" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>

        <div class="section-container">
          <div class="section-title">八、下达生产信息</div>
          <el-row :gutter="20">
            <el-col :span="6">
              <el-form-item label="下达状态">
                <el-select v-model="form.issueStatus" style="width: 100%">
                  <el-option label="未下达" value="not_issued" />
                  <el-option label="已下达" value="issued" />
                  <el-option label="已取消" value="cancelled" />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="生产单号">
                <el-input v-model="form.productionOrderNo" placeholder="请输入或同步生产单号" />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="下达人">
                <QuickCreateSelect
                  v-model="form.issuedBy"
                  placeholder="选择或输入下达人"
                  :options="employeeOptions"
                  add-dialog-title="新增下达人"
                  add-dialog-message="请输入下达人姓名"
                  add-input-placeholder="请输入下达人"
                />
              </el-form-item>
            </el-col>
            <el-col :span="6">
              <el-form-item label="下达时间">
                <el-date-picker v-model="form.issuedTime" type="datetime" value-format="YYYY-MM-DD HH:mm:ss" placeholder="下达后自动记录" style="width: 100%" />
              </el-form-item>
            </el-col>
          </el-row>
          <el-form-item label="下达备注">
            <el-input v-model="form.issueRemark" type="textarea" :rows="2" placeholder="请输入下达备注" />
          </el-form-item>
        </div>

        <div class="section-container">
          <div class="section-title">九、附件与操作日志</div>
          <el-form-item label="附件记录">
            <el-input v-model="form.attachments" type="textarea" :rows="3" placeholder="可记录客户采购单、图纸、技术协议等附件信息" />
          </el-form-item>
          <el-form-item label="操作日志">
            <div class="log-list">
              <el-empty v-if="operationLogs.length === 0" description="暂无操作日志" :image-size="60" />
              <div v-for="(log, index) in operationLogs" :key="index" class="log-item">
                <span>{{ log.time }}</span>
                <strong>{{ log.operator || '系统' }}</strong>
                <span>{{ log.action }}</span>
                <em v-if="log.fromStatus || log.toStatus">{{ getReviewStatusText(log.fromStatus) }} → {{ getReviewStatusText(log.toStatus) }}</em>
                <span v-if="log.remark">{{ log.remark }}</span>
              </div>
            </div>
          </el-form-item>
        </div>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted, computed } from 'vue'
import type { FormInstance, FormRules } from 'element-plus'
import { Check } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useRoute, useRouter } from 'vue-router'
import QuickCreateSelect from '@/components/QuickCreateSelect.vue'
import { contractReviewCreate, contractReviewUpdate, contractReviewDetail, type ContractReviewPayload } from '@/api/contractReview'
import { productionOrderList } from '@/api/production'
import { getCustomerList } from '@/api/customer'
import { processCatalogList } from '@/api/processCatalog'
import { getEmployeeList } from '@/api/employee'
import { getProductOptions } from '@/api/product'
import { normalizeAssignedEmployees } from '@/utils/employee'

interface OperationLog {
  time: string
  operator: string
  action: string
  fromStatus: string
  toStatus: string
  remark: string
}

const route = useRoute()
const router = useRouter()
const formRef = ref<FormInstance>()
const loading = ref(false)
const saving = ref(false)
const reviewId = ref<string | null>(null)

const isViewMode = computed(() => route.query.mode === 'view')
const isIssuedLocked = computed(() => form.isIssued || form.issueStatus === 'issued')
const isFormReadonly = computed(() => isViewMode.value || isIssuedLocked.value)

const productionOrders = ref<any[]>([])
const orderOptions = computed(() => productionOrders.value.map(item => ({ label: item.production_no, value: item.production_no })))
const customers = ref<any[]>([])
const customerOptions = computed(() => customers.value.map(item => ({ label: item.customer_name, value: item.customer_name })))
const processCatalogs = ref<any[]>([])
const employees = ref<any[]>([])
const employeeOptions = computed(() => employees.value.map(item => ({ label: item.name, value: item.name })))
const productOptions = ref<any[]>([])

const getToday = () => new Date().toISOString().slice(0, 10)

const form = reactive<ContractReviewPayload>({
  reviewNo: '',
  reviewStatus: 'draft',
  reviewDate: getToday(),
  createdBy: '',
  createdDept: '',
  sourceType: 'manual',
  purchaseOrderNo: '',
  customerName: '',
  customerContact: '',
  customerPhone: '',
  customerOrderDate: '',
  remark: '',
  processCode: '',
  quantity: 1,
  unit: 'PCS',
  customerMaterialNo: '',
  productId: 0,
  productCode: '',
  productName: '',
  productSpec: '',
  productDesc: '',
  packageRequirement: '',
  productionConclusion: 'pending',
  productionConfirmUser: '',
  productionConfirmTime: '',
  productionComment: '',
  capacitySatisfied: 'unknown',
  deliverySatisfied: 'unknown',
  materialReadyStatus: 'unknown',
  productionRiskLevel: 'none',
  productionRiskDesc: '',
  receiveDate: '',
  signBackDate: '',
  stockStatus: '',
  repurchaseDate: '',
  techConclusion: 'pending',
  techRequirement: '',
  techConfirmUser: '',
  techConfirmDate: '',
  techConfirmTime: '',
  techComment: '',
  processMature: 'unknown',
  needSample: false,
  needSpecialEquipment: false,
  techRiskLevel: 'none',
  techRiskDesc: '',
  qualityConclusion: 'pending',
  qualityConfirmUser: '',
  qualityConfirmDate: '',
  qualityConfirmTime: '',
  qualityComment: '',
  inspectionStandard: '',
  needInspectionReport: false,
  qualityRiskLevel: 'none',
  qualityRiskDesc: '',
  approvalStatus: 'pending',
  approvalUser: '',
  approvalTime: '',
  approvalComment: '',
  rejectReason: '',
  isApproved: false,
  issueStatus: 'not_issued',
  isIssued: false,
  issuedBy: '',
  issuedTime: '',
  issueRemark: '',
  productionOrderNo: '',
  qualityRequirement: '',
  orderQuantity: 1,
  price: 0,
  deliveryDate: '',
  attachments: '',
  operationLogs: ''
})

const rules: FormRules = {
  purchaseOrderNo: [{ required: true, message: '请填写客户采购单号', trigger: 'blur' }],
  customerName: [{ required: true, message: '请填写客户名称', trigger: 'blur' }],
  deliveryDate: [{ required: true, message: '请选择交期', trigger: 'change' }],
  processCode: [{ required: true, message: '请选择工艺编码', trigger: 'change' }],
  quantity: [{ required: true, message: '请输入数量', trigger: 'change' }],
  productName: [{ required: true, message: '请填写产品名称', trigger: 'blur' }],
  qualityRequirement: [{ required: true, message: '请填写品质要求', trigger: 'blur' }]
}

const operationLogs = computed<OperationLog[]>(() => {
  if (!form.operationLogs) return []
  try {
    const logs = JSON.parse(form.operationLogs)
    return Array.isArray(logs) ? logs : []
  } catch {
    return []
  }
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
    if (empRes.code === 200) employees.value = normalizeAssignedEmployees(empRes.data || [])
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
      form.orderQuantity = form.orderQuantity || form.quantity || 1
      form.reviewStatus = form.reviewStatus || 'draft'
      form.approvalStatus = form.approvalStatus || 'pending'
      form.issueStatus = form.issueStatus || 'not_issued'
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

const handleProductChange = (productId?: number | string) => {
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

const handleOrderChange = (val: string | number) => {
  const orderNo = String(val)
  const order = productionOrders.value.find(o => o.production_no === orderNo)
  if (order) {
    form.customerName = order.customer_name || ''
    form.productId = order.product_id || order.product?.product_id || 0
    form.productCode = order.product?.product_code || ''
    form.productName = order.product_name || order.product?.product_name || ''
    form.productSpec = order.specification || order.product?.specification || ''
    form.quantity = order.quantity || 1
    form.orderQuantity = order.quantity || 1
    form.deliveryDate = order.delivery_date || ''
    form.productionOrderNo = order.production_no || ''
    if (order.process_catalog) form.processCode = order.process_catalog.process_code || ''
    if (form.productId) handleProductChange(form.productId)
  }
}

const handleBack = () => {
  router.push('/basic/contract-review-list')
}

const syncStatusBeforeSave = () => {
  form.orderQuantity = form.quantity
  form.isApproved = form.approvalStatus === 'approved' || form.approvalStatus === 'conditional'
  form.isIssued = form.issueStatus === 'issued'
  if (!form.reviewStatus) form.reviewStatus = 'draft'
}

const handleSave = async () => {
  if (isIssuedLocked.value) {
    ElMessage.warning('已下达生产的合同评审不能编辑')
    return
  }

  await formRef.value?.validate()
  syncStatusBeforeSave()
  saving.value = true
  try {
    const res = reviewId.value
      ? await contractReviewUpdate(Number(reviewId.value), form)
      : await contractReviewCreate(form)

    if (res.code === 200) {
      ElMessage.success('合同评审保存成功')
      router.push('/basic/contract-review-list')
    } else {
      ElMessage.error(res.message || '保存失败')
    }
  } catch (error: any) {
    ElMessage.error(error.message || '保存报错')
  } finally {
    saving.value = false
  }
}

const getReviewStatusText = (status: string) => {
  const map: Record<string, string> = {
    draft: '草稿',
    reviewing: '评审中',
    approved: '已通过',
    rejected: '已驳回',
    issued: '已下达',
    cancelled: '已作废'
  }
  return map[status] || status || '-'
}

const getReviewStatusType = (status: string) => {
  const map: Record<string, '' | 'success' | 'warning' | 'info' | 'primary' | 'danger'> = {
    draft: 'info',
    reviewing: 'warning',
    approved: 'success',
    rejected: 'danger',
    issued: 'primary',
    cancelled: 'info'
  }
  return map[status] || 'info'
}

const getApprovalStatusText = (status: string) => {
  const map: Record<string, string> = {
    pending: '待审批',
    approved: '审批通过',
    rejected: '审批驳回',
    conditional: '有条件通过'
  }
  return map[status] || status || '-'
}

const getApprovalStatusType = (status: string) => {
  const map: Record<string, '' | 'success' | 'warning' | 'info' | 'primary' | 'danger'> = {
    pending: 'info',
    approved: 'success',
    rejected: 'danger',
    conditional: 'warning'
  }
  return map[status] || 'info'
}
</script>

<style scoped>
.contract-review-container {
  padding: 20px;
}
.review-card {
  border-radius: 14px;
}
.page-title-container {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 20px;
  margin-bottom: 18px;
}
.page-title {
  font-size: 22px;
  font-weight: 700;
  color: #1d2129;
  line-height: 1.3;
}
.page-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: #86909c;
}
.header-actions {
  display: flex;
  gap: 10px;
}
.status-bar {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}
.status-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 12px 14px;
  background: #f7fafc;
  border: 1px solid #e6edf3;
  border-radius: 10px;
}
.status-item span {
  color: #6b7c8f;
  font-size: 13px;
}
.status-item strong {
  color: #2f4052;
  font-size: 14px;
}
.lock-alert {
  margin-bottom: 16px;
}
.review-form {
  margin-top: 10px;
}
.section-container {
  margin-bottom: 18px;
  padding: 20px 22px;
  border: 1px solid #e8eef5;
  border-radius: 12px;
  background: #ffffff;
}
.section-title {
  font-size: 16px;
  font-weight: 700;
  color: #1d2129;
  margin-bottom: 18px;
  padding-left: 12px;
  border-left: 4px solid #50799E;
  letter-spacing: 0.3px;
}
.approval-section {
  background: #f8fafc;
}
.log-list {
  width: 100%;
  min-height: 60px;
  padding: 10px 12px;
  border: 1px solid #e8eef5;
  border-radius: 8px;
  background: #fafcfe;
}
.log-item {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  padding: 8px 0;
  border-bottom: 1px solid #edf2f7;
  color: #4e5969;
  font-size: 13px;
}
.log-item:last-child {
  border-bottom: none;
}
.log-item strong {
  color: #2f4052;
}
.log-item em {
  color: #50799E;
  font-style: normal;
}
@media screen and (max-width: 1200px) {
  .status-bar {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
