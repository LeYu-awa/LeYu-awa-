<template>
  <el-dialog v-model="dialogVisible" :title="title" width="760px" top="4vh" class="dispatch-print-dialog">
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
        <table class="processing-order-table">
          <colgroup>
            <col style="width: 11%" />
            <col style="width: 13%" />
            <col style="width: 13%" />
            <col style="width: 9%" />
            <col style="width: 11%" />
            <col style="width: 11%" />
            <col style="width: 10%" />
            <col style="width: 11%" />
            <col style="width: 11%" />
          </colgroup>
          <tbody>
            <tr>
              <td colspan="9" class="company-title">铜陵智芯半导体有限公司</td>
            </tr>
            <tr>
              <td colspan="9" class="doc-title">生 产 加 工 单</td>
            </tr>
            <tr>
              <td class="label-cell">生产单号</td>
              <td colspan="2">{{ item.production_order_no || '-' }}</td>
              <td class="label-cell">派工单号</td>
              <td colspan="2">{{ item.dispatch_no || '-' }}</td>
              <td class="label-cell">工艺编号</td>
              <td colspan="2">{{ item.process_code || '-' }}</td>
            </tr>
            <tr>
              <td class="label-cell">计划时间</td>
              <td colspan="2">{{ formatDispatchDate(item.plan_start_at) }}</td>
              <td class="label-cell">班次</td>
              <td colspan="2">{{ item.shift || '-' }}</td>
              <td class="label-cell">打印派工时间</td>
              <td colspan="2">{{ formatDispatchDateTime(getPrintedAt(item)) }}</td>
            </tr>
            <tr>
              <td class="label-cell" rowspan="2">生产计划</td>
              <td class="label-cell">产品名称</td>
              <td class="label-cell">成品规格</td>
              <td class="label-cell">计划数量</td>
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
              <td class="label-cell">投入数量</td>
              <td class="label-cell">中心厚度</td>
              <td class="label-cell" colspan="2">加工公差</td>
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
              <td colspan="2">{{ getInspectionDateOnly(item) }}</td>
              <td class="label-cell" colspan="2">录入日期：</td>
              <td colspan="2">{{ getInspectionEntryDateTime(item) }}</td>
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

<style>
@media print {
  @page {
    size: A5 landscape;
    margin-top: 10mm;
    margin-left: 8mm;
    margin-bottom: 10mm;
    margin-right: 8mm;
  }
}
</style>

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
  width: 148mm;
  min-height: 210mm;
  margin: 0 auto 16px;
  padding: 4mm 5mm;
  color: #111;
  box-sizing: border-box;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
  background: #fff;
  overflow: hidden;
}

.company-title {
  height: 7.5mm;
  font-family: 'Microsoft YaHei', 'SimHei', sans-serif;
  font-size: 22pt;
  font-weight: 900;
  letter-spacing: 1px;
  text-align: center;
  vertical-align: middle;
  transform: scaleY(1.35);
  border-top: none !important;
  border-left: none !important;
  border-right: none !important;
  border-bottom: none !important;
}

.doc-title {
  height: 8mm;
  font-family: 'Microsoft YaHei', 'SimHei', sans-serif;
  font-size: 18pt;
  font-weight: 900;
  letter-spacing: 4px;
  text-align: center;
  vertical-align: middle;
  border-top: none !important;
  border-left: none !important;
  border-right: none !important;
}

.processing-order-table .doc-title {
  height: 8mm;
}

.processing-order-table {
  width: 100%;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-size: 9pt;
  text-align: center;
}

.processing-order-table th,
.processing-order-table td {
  height: 6.5mm;
  padding: 0.6mm;
  border: 1px solid #111;
  box-sizing: border-box;
  word-break: break-all;
  vertical-align: middle;
  font-weight: 400;
}

.processing-order-table .section-title {
  height: 6mm;
  font-weight: 500;
  font-size: 10pt;
}

.processing-order-table .label-cell {
  font-weight: 500;
}

.processing-order-table .remark-cell {
  text-align: left;
  padding-left: 2mm;
}

.processing-order-table .mini-header {
  height: 5.5mm;
  font-size: 9pt;
}

@media print {
  /* 1. 隐藏界面其他元素 */
  body * {
    visibility: hidden;
  }

  /* 3. 仅显示你的单据内容 */
  .dispatch-print-area, .dispatch-print-area * {
    visibility: visible;
  }

  /* 4. 定位表格到纸张顶端 */
  .dispatch-print-area {
    position: absolute;
    left: 0;
    top: 0;
    width: 100%;
    height: 100%;
    margin: 0;
    padding: 0;
    max-height: none;
    overflow: visible;
    background: #fff;
  }

  .no-print {
    display: none !important;
  }

  .dispatch-delivery-note {
    width: 148mm;
    min-height: 210mm;
    margin: 0;
    padding: 4mm 5mm;
    overflow: hidden;
  }
}
</style>
