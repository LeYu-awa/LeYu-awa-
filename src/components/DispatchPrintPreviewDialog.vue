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
          <h2>生产加工单</h2>
        </div>

        <table class="dispatch-basic-grid">
          <tbody>
            <tr>
              <th>生产单号</th>
              <td>{{ item.production_order_no || '-' }}</td>
              <th>派工单号</th>
              <td>{{ item.dispatch_no || '-' }}</td>
              <th>工艺编号</th>
              <td>{{ item.process_code || '-' }}</td>
            </tr>
            <tr>
              <th>计划时间：</th>
              <td>{{ formatDispatchDate(item.plan_start_at) }}</td>
              <th>班次：</th>
              <td>{{ item.shift || '-' }}</td>
              <th>打印派工时间</th>
              <td>{{ formatDispatchDateTime(getPrintedAt(item)) }}</td>
            </tr>
          </tbody>
        </table>

        <table class="processing-order-table">
          <colgroup>
            <col style="width: 14%" />
            <col style="width: 14%" />
            <col style="width: 16%" />
            <col style="width: 13%" />
            <col style="width: 8.6%" />
            <col style="width: 8.6%" />
            <col style="width: 8.6%" />
            <col style="width: 8.6%" />
            <col style="width: 8.6%" />
          </colgroup>
          <tbody>
            <tr>
              <td class="label-cell" rowspan="2">生产计划</td>
              <td class="label-cell">产品名称</td>
              <td class="label-cell">成品规格</td>
              <td class="label-cell">计划数量<br />（PCS）</td>
              <td class="label-cell" colspan="2">交货日期</td>
              <td class="label-cell" colspan="3">客户代码</td>
            </tr>
            <tr>
              <td>{{ item.product_name || '-' }}</td>
              <td>{{ item.product_spec || '-' }}</td>
              <td>{{ item.plan_qty || 0 }}</td>
              <td colspan="2">{{ getDispatchDeliveryDate(item) || '-' }}</td>
              <td colspan="3">{{ getDispatchReceiverName(item) || '-' }}</td>
            </tr>
            <tr>
              <td class="section-title" colspan="9">{{ getProcessSectionTitle(item) }}</td>
            </tr>
            <tr>
              <td class="label-cell">操作人</td>
              <td class="label-cell">来料尺寸</td>
              <td class="label-cell">投入数量<br />（PCS）</td>
              <td class="label-cell">中心厚度<br />（mm）</td>
              <td class="label-cell" colspan="2">加工公差<br />（mm）</td>
              <td class="label-cell">粗糙度</td>
              <td class="label-cell" colspan="2">备注</td>
            </tr>
            <tr>
              <td>{{ item.operator_name || '' }}</td>
              <td>{{ getProcessingParam(item, 'materialSpec') }}</td>
              <td>{{ item.input_qty || item.plan_qty || '' }}</td>
              <td>{{ getProcessingParam(item, 'centerThickness') }}</td>
              <td colspan="2">{{ getProcessingParam(item, 'machiningTolerance') }}</td>
              <td>{{ getProcessingParam(item, 'roughness') }}</td>
              <td colspan="2">{{ getDispatchRemark(item) }}</td>
            </tr>
            <tr>
              <td class="section-title" colspan="9">品质检验</td>
            </tr>
            <tr>
              <td class="label-cell" rowspan="2">检验数量</td>
              <td class="label-cell" rowspan="2">合格数</td>
              <td class="label-cell" rowspan="2">不合格数</td>
              <td class="label-cell" rowspan="2">合格率</td>
              <td class="label-cell" colspan="5">不良项目记录</td>
            </tr>
            <tr>
              <td class="mini-header">裂纹</td>
              <td class="mini-header">划伤</td>
              <td class="mini-header">缺角</td>
              <td class="mini-header">破损</td>
              <td class="mini-header">其它</td>
            </tr>
            <tr>
              <td>{{ getInspectionQty(item) || '' }}</td>
              <td>{{ getInspectionQualifiedQty(item) || '' }}</td>
              <td>{{ getInspectionUnqualifiedQty(item) || '' }}</td>
              <td>{{ getInspectionPassRate(item) }}</td>
              <td>{{ getInspectionDefectMark(item, '裂纹') }}</td>
              <td>{{ getInspectionDefectMark(item, '划伤') }}</td>
              <td>{{ getInspectionDefectMark(item, '缺角') }}</td>
              <td>{{ getInspectionDefectMark(item, '破损') }}</td>
              <td>{{ getInspectionOtherDefect(item) }}</td>
            </tr>
            <tr>
              <td class="label-cell">检验员：</td>
              <td>{{ getInspectionInspector(item) }}</td>
              <td class="label-cell">检验日期：</td>
              <td>{{ getInspectionDateOnly(item) }}</td>
              <td class="label-cell" colspan="2">录入日期：</td>
              <td colspan="3">{{ getInspectionEntryDateTime(item) }}</td>
            </tr>
            <tr>
              <td class="label-cell">备注事项</td>
              <td class="remark-cell" colspan="8">{{ getInspectionRemark(item) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Printer } from '@element-plus/icons-vue'
import {
  formatDispatchDate,
  formatDispatchDateTime,
  getDispatchDeliveryDate,
  getDispatchReceiverName,
  getDispatchRemark,
  getInspectionDateOnly,
  getInspectionDefectMark,
  getInspectionEntryDateTime,
  getInspectionInspector,
  getInspectionOtherDefect,
  getInspectionPassRate,
  getInspectionQualifiedQty,
  getInspectionQty,
  getInspectionRemark,
  getInspectionUnqualifiedQty,
  getPrintedAt,
  getProcessingParam,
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
  title: '加工单打印预览',
  confirmText: '打印',
  confirmLoading: false
})

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'confirm'): void
}>()

const printAreaRef = ref<HTMLElement | null>(null)

function getProcessSectionTitle(item: DispatchPrintPreviewItem) {
  const processName = String((item as any).process_name || (item as any).step_name || '').trim()
  return processName ? `${processName}加工参数` : '加工参数'
}

const dialogVisible = computed({
  get: () => props.modelValue,
  set: value => emit('update:modelValue', value)
})

async function print() {
  const printArea = printAreaRef.value
  if (!printArea) {
    throw new Error('未找到加工单内容，请重新打开预览后再打印')
  }
  await openDispatchPrintWindow(printArea.innerHTML, '加工单打印')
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
  padding: 16px 0;
  background: #f5f7fa;
}

.dispatch-delivery-note {
  width: 297mm;
  height: 210mm;
  margin: 0 auto 16px;
  padding: 5mm 12mm 5mm;
  color: #111;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
  background: #fff;
  overflow: hidden;
}

.dispatch-delivery-header {
  text-align: center;
  margin-bottom: 3.6mm;
}

.dispatch-delivery-header h1 {
  margin: 0;
  font-size: 32px;
  line-height: 1.18;
  font-weight: 600;
  letter-spacing: 1px;
}

.dispatch-delivery-header h2 {
  margin: 1.6mm 0 0;
  font-size: 24px;
  line-height: 1.15;
  font-weight: 500;
  letter-spacing: 10px;
}

.dispatch-basic-grid {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  font-size: 16px;
  margin-bottom: 3.2mm;
}

.dispatch-basic-grid th,
.dispatch-basic-grid td {
  height: 12mm;
  padding: 1mm 2mm;
  border: 0;
  border-bottom: 1px solid #d9e1f2;
  box-sizing: border-box;
  vertical-align: middle;
}

.dispatch-basic-grid th {
  width: 34mm;
  text-align: right;
  font-weight: 500;
  white-space: nowrap;
}

.dispatch-basic-grid td {
  text-align: center;
}

.processing-order-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-size: 16px;
  text-align: center;
}

.processing-order-table th,
.processing-order-table td {
  height: 12.8mm;
  padding: 1mm 1.2mm;
  border: 1px solid #111;
  box-sizing: border-box;
  word-break: break-all;
  vertical-align: middle;
  font-weight: 400;
}

.processing-order-table .section-title {
  height: 11.5mm;
  font-weight: 500;
  font-size: 18px;
}

.processing-order-table .label-cell {
  font-weight: 500;
}

.processing-order-table .remark-cell {
  text-align: left;
  padding-left: 3mm;
}

.processing-order-table .mini-header {
  height: 9mm;
  font-size: 15px;
}

@media print {
  :global(@page) {
    size: A4 landscape;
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
    width: 297mm;
    height: 210mm;
    margin: 0;
    padding: 5mm 12mm 5mm;
    overflow: hidden;
  }
}
</style>
