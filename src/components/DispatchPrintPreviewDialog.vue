<template>
  <el-dialog v-model="dialogVisible" :title="title" width="1100px" top="4vh" class="dispatch-print-dialog">
    <div class="dialog-actions no-print">
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" :loading="confirmLoading" @click="emit('confirm')">
        <el-icon><Printer /></el-icon>
        {{ confirmText }}
      </el-button>
    </div>
    <div ref="printAreaRef" class="dispatch-print-area">
      <div
        v-for="(item, index) in items"
        :key="`${item.dispatch_id || item.dispatch_no || 'preview'}-${index}`"
        class="dispatch-delivery-note"
      >
        <div class="dispatch-delivery-header">
          <h1>铜陵智芯半导体有限公司</h1>
          <h2>派工单</h2>
        </div>

        <div class="dispatch-basic-info">
          <div>派工单号：{{ item.dispatch_no || '-' }}</div>
          <div>生产单号：{{ item.production_order_no || '-' }}</div>
          <div>排产时间：{{ formatDispatchDate(item.plan_start_at) }}</div>
          <div>打印时间：{{ dayjs().format('YYYY-MM-DD HH:mm') }}</div>
        </div>

        <table class="dispatch-detail-table">
          <tbody>
            <tr>
              <th>产品名称</th>
              <td>{{ item.product_name || '-' }}</td>
              <th>产品规格</th>
              <td>{{ item.product_spec || '-' }}</td>
            </tr>
            <tr>
              <th>工序</th>
              <td>{{ item.process_name || '-' }}</td>
              <th>人员/班组</th>
              <td>{{ item.operator_name || '-' }}</td>
            </tr>
            <tr>
              <th>计划数量</th>
              <td>{{ item.plan_qty || 0 }}</td>
              <th>单位</th>
              <td>{{ item.unit || '-' }}</td>
            </tr>
            <tr>
              <th>打印状态</th>
              <td>{{ getDispatchPrintStatusText(item.print_status) }}</td>
              <th>报工状态</th>
              <td>{{ getDispatchReportStatusText(item.report_status) }}</td>
            </tr>
            <tr>
              <th>入库状态</th>
              <td>{{ getDispatchInboundStatusText(item.inbound_status) }}</td>
              <th>客户名称</th>
              <td>{{ getDispatchReceiverName(item) || '-' }}</td>
            </tr>
            <tr>
              <th>客户合同编号</th>
              <td>{{ item.customer_contract_no || '-' }}</td>
              <th>客户物料编码</th>
              <td>{{ item.customer_material_code || '-' }}</td>
            </tr>
            <tr>
              <th>交付日期</th>
              <td>{{ getDispatchDeliveryDate(item) || '-' }}</td>
              <th>备注</th>
              <td>{{ getDispatchRemark(item) || '-' }}</td>
            </tr>
          </tbody>
        </table>

        <div class="dispatch-work-table-title">生产执行记录</div>
        <table class="dispatch-work-table">
          <thead>
            <tr>
              <th>序号</th>
              <th>开始时间</th>
              <th>结束时间</th>
              <th>完工数量</th>
              <th>合格数量</th>
              <th>不良数量</th>
              <th>操作人签名</th>
              <th>备注</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in 6" :key="`work-${item.dispatch_id || item.dispatch_no || 'preview'}-${row}`">
              <td>{{ row }}</td>
              <td></td>
              <td></td>
              <td></td>
              <td></td>
              <td></td>
              <td></td>
              <td></td>
            </tr>
          </tbody>
        </table>

        <div class="dispatch-delivery-signature">
          <div>制单人：{{ currentUser || '管理员' }}</div>
          <div>接收人：</div>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import dayjs from 'dayjs'
import { Printer } from '@element-plus/icons-vue'
import {
  formatDispatchDate,
  getDispatchDeliveryDate,
  getDispatchInboundStatusText,
  getDispatchPrintStatusText,
  getDispatchReceiverName,
  getDispatchRemark,
  getDispatchReportStatusText,
  openDispatchPrintWindow,
  type DispatchPrintPreviewItem
} from '@/utils/dispatchPrint'

const props = withDefaults(defineProps<{
  modelValue: boolean
  items: DispatchPrintPreviewItem[]
  currentUser?: string
  title?: string
  confirmText?: string
  confirmLoading?: boolean
}>(), {
  currentUser: '管理员',
  title: '派工单打印预览',
  confirmText: '打印',
  confirmLoading: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'confirm'): void
}>()

const printAreaRef = ref<HTMLElement | null>(null)

const dialogVisible = computed({
  get: () => props.modelValue,
  set: value => emit('update:modelValue', value)
})

async function print() {
  const printArea = printAreaRef.value
  if (!printArea) {
    throw new Error('未找到派工单内容，请重新打开预览后再打印')
  }
  await openDispatchPrintWindow(printArea.innerHTML, '派工单打印')
}

defineExpose({
  print
})
</script>

<style scoped>
.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-bottom: 12px;
}

.dispatch-print-area {
  max-height: 70vh;
  overflow: auto;
  padding: 12px 0;
  background: #f5f7fa;
}

.dispatch-delivery-note {
  width: 210mm;
  height: 148mm;
  margin: 0 auto 16px;
  padding: 6mm 10mm 4mm;
  color: #111;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
  background: #fff;
  overflow: hidden;
}

.dispatch-delivery-header {
  text-align: center;
  margin-bottom: 3mm;
}

.dispatch-delivery-header h1 {
  margin: 0 0 1mm;
  font-size: 21px;
  line-height: 1.15;
  font-weight: 700;
  letter-spacing: 2px;
}

.dispatch-delivery-header h2 {
  margin: 0;
  font-size: 18px;
  line-height: 1.15;
  font-weight: 500;
  letter-spacing: 8px;
}

.dispatch-basic-info {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1mm 6mm;
  margin-bottom: 2mm;
  font-size: 12px;
  line-height: 1.35;
}

.dispatch-detail-table,
.dispatch-work-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-size: 12px;
  text-align: center;
}

.dispatch-detail-table th,
.dispatch-detail-table td,
.dispatch-work-table th,
.dispatch-work-table td {
  height: 6.3mm;
  padding: 0.6mm 1.5mm;
  border: 1px solid #333;
  box-sizing: border-box;
  word-break: break-all;
  vertical-align: middle;
}

.dispatch-detail-table th {
  width: 24mm;
  background: #f7f7f7;
  font-weight: 700;
}

.dispatch-detail-table td {
  width: 66mm;
}

.dispatch-work-table-title {
  margin: 2mm 0 1mm;
  font-size: 12px;
  font-weight: 700;
}

.dispatch-work-table th {
  font-weight: 700;
  background: #f7f7f7;
}

.dispatch-work-table th:nth-child(1),
.dispatch-work-table td:nth-child(1) {
  width: 9mm;
}

.dispatch-work-table th:nth-child(2),
.dispatch-work-table td:nth-child(2),
.dispatch-work-table th:nth-child(3),
.dispatch-work-table td:nth-child(3) {
  width: 27mm;
}

.dispatch-work-table th:nth-child(4),
.dispatch-work-table td:nth-child(4),
.dispatch-work-table th:nth-child(5),
.dispatch-work-table td:nth-child(5),
.dispatch-work-table th:nth-child(6),
.dispatch-work-table td:nth-child(6) {
  width: 18mm;
}

.dispatch-work-table th:nth-child(7),
.dispatch-work-table td:nth-child(7) {
  width: 24mm;
}

.dispatch-delivery-signature {
  display: grid;
  grid-template-columns: 1fr 1fr;
  padding: 2mm 18mm 0;
  font-size: 13px;
}

.dispatch-delivery-signature div:last-child {
  text-align: center;
}

@media print {
  :global(@page) {
    size: A5 landscape;
    margin: 0;
  }

  .no-print {
    display: none !important;
  }

  .dispatch-print-area {
    max-height: none;
    overflow: visible;
    padding: 0;
    background: #fff;
  }

  .dispatch-delivery-note {
    width: 210mm;
    height: 148mm;
    margin: 0;
    padding: 6mm 10mm 4mm;
    overflow: hidden;
  }
}
</style>
