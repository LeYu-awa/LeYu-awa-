<template>
  <el-dialog v-model="dialogVisible" :title="title" width="960px" top="3vh" class="dispatch-print-dialog">
    <div class="preview-toolbar no-print">
      <div class="toolbar-left">
        <el-radio-group v-model="previewMode" size="small">
          <el-radio-button label="page">页面预览</el-radio-button>
          <el-radio-button label="prn">针式 PRN 模拟</el-radio-button>
        </el-radio-group>
        <el-popover placement="bottom-start" :width="390" trigger="click" :teleported="false">
          <template #reference>
            <el-button type="warning" plain size="small">打印帮助</el-button>
          </template>
          <div class="print-help-content">
            <strong>针式打印无法使用时，请按下面处理：</strong>
            <ol>
              <li>下载打印代理：
                <el-link type="primary" href="/nantian-print-proxy.exe" :underline="false">
                  点击下载 nantian-print-proxy.exe
                </el-link>
                ，放置到固定目录（如 C:\ERPPrint\），双击启动。
              </li>
              <li>提示本地打印服务未启动：确认代理窗口已打开并显示"南天RAW打印代理已启动"。关闭后重新双击运行。</li>
              <li>提示未找到针式打印机：检查打印机电源和连接线，并安装 Windows 打印机驱动。</li>
              <li>系统只有 WPS PDF、Microsoft Print to PDF、OneNote：这些是虚拟打印机，不能用于针式 RAW 打印。</li>
              <li>驱动安装后，将南天针式打印机设为 Windows 默认打印机；仍无法识别时，请管理员设置 NANTIAN_PRINTER_NAME。</li>
              <li>使用激光、喷墨等普通打印机时，请切换到「页面预览」模式后打印。</li>
            </ol>
          </div>
        </el-popover>
      </div>
      <div class="dialog-actions">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="confirmLoading" @click="emit('confirm')">
          <el-icon><Printer /></el-icon>
          {{ confirmText }}
        </el-button>
      </div>
    </div>

    <div v-if="previewMode === 'page'" class="dispatch-print-area" ref="pagePrintAreaRef">
      <div
        v-for="(item, index) in items"
        :key="`${item.dispatch_id || item.dispatch_no || 'preview'}-${index}`"
        class="dispatch-delivery-note"
      >
        <table class="processing-order-table">
          <colgroup>
            <col style="width: 20mm" />
            <col style="width: 25mm" />
            <col style="width: 25mm" />
            <col style="width: 18mm" />
            <col style="width: 21mm" />
            <col style="width: 21mm" />
            <col style="width: 20mm" />
            <col style="width: 22mm" />
            <col style="width: 22mm" />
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
              <td class="label-cell">派工时间</td>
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

    <div v-else class="prn-preview-area">
      <el-alert
        v-if="prnPreviewState.error"
        :title="prnPreviewState.error"
        type="warning"
        :closable="false"
        show-icon
      />
      <template v-else-if="prnPreviewState.preview">
        <div class="prn-profile">
          {{ prnPreviewState.preview.printerName }} / {{ prnPreviewState.preview.paper }} /
          {{ prnPreviewState.preview.printableColumns }}列×{{ prnPreviewState.preview.printableRows }}行 /
          {{ prnPreviewState.preview.encoding }}
        </div>
        <div
          v-for="page in prnPreviewState.preview.pages"
          :key="page.pageNumber"
          class="prn-paper"
        >
          <div class="prn-page-number">第 {{ page.pageNumber }} 页</div>
          <svg
            class="prn-svg"
            :viewBox="`0 0 ${NANTIAN_PRN_SVG_WIDTH} ${NANTIAN_PRN_SVG_HEIGHT}`"
            preserveAspectRatio="xMidYMid meet"
            role="img"
            :aria-label="`南天针式打印第${page.pageNumber}页模拟预览`"
          >
            <line
              v-for="(line, lineIndex) in page.borderLines"
              :key="`line-${lineIndex}`"
              class="prn-svg-line"
              :x1="line.x1"
              :y1="line.y1"
              :x2="line.x2"
              :y2="line.y2"
            />
            <text
              v-for="(text, textIndex) in page.texts"
              :key="`text-${textIndex}`"
              class="prn-svg-text"
              :x="text.x"
              :y="text.y"
              :font-size="text.fontSize"
              :font-weight="text.bold ? 700 : 400"
              :text-anchor="text.anchor"
            >{{ text.text }}</text>
          </svg>
        </div>
      </template>
    </div>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { Printer } from '@element-plus/icons-vue'
import {
  buildDispatchRawPrnText,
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
  NANTIAN_PRN_SVG_HEIGHT,
  NANTIAN_PRN_SVG_WIDTH,
  parseNantianDispatchPrn,
  printDispatchRawPrn,
  printA5LandscapeHtml,
  dispatchPrintStyle,
  type DispatchPrintPreviewItem,
  type NantianPrnPreview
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

const previewMode = ref<'page' | 'prn'>('page')
const pagePrintAreaRef = ref<HTMLElement | null>(null)

function getProcessSectionTitle(item: DispatchPrintPreviewItem) {
  const processName = String((item as any).process_name || (item as any).step_name || '').trim()
  return processName ? `${processName}加工参数` : '加工参数'
}

const dialogVisible = computed({
  get: () => props.modelValue,
  set: value => emit('update:modelValue', value)
})

const prnPreviewState = computed<{ preview: NantianPrnPreview | null; error: string }>(() => {
  if (!props.items.length) {
    return { preview: null, error: '暂无可预览的派工单' }
  }
  try {
    const rawText = buildDispatchRawPrnText(props.items)
    return { preview: parseNantianDispatchPrn(rawText), error: '' }
  } catch (error) {
    return {
      preview: null,
      error: error instanceof Error ? error.message : '针式PRN模拟预览生成失败'
    }
  }
})

async function print() {
  if (props.items.length <= 0) {
    throw new Error('暂无可打印的派工单')
  }
  if (previewMode.value === 'page') {
    const printAreaEl = pagePrintAreaRef.value
    if (!printAreaEl) {
      throw new Error('页面打印区域未就绪，请稍后重试')
    }
    const innerHtml = printAreaEl.innerHTML
    await printA5LandscapeHtml({
      innerHtml,
      title: props.title || '加工单打印',
      styles: dispatchPrintStyle,
      rootClass: 'dispatch-print-area'
    })
  } else {
    await printDispatchRawPrn(props.items)
  }
}

defineExpose({
  print
})
</script>

<style>
@media print {
  @page {
    size: A5 landscape;
    margin: 0;
  }
}
</style>

<style scoped>
.preview-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 12px;
}

.toolbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.print-help-content {
  color: #303133;
  font-size: 13px;
  line-height: 1.65;
}

.print-help-content ol {
  margin: 8px 0 0;
  padding-left: 20px;
}

.print-help-content li + li {
  margin-top: 6px;
}

.dialog-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.dispatch-print-area,
.prn-preview-area {
  max-height: 76vh;
  overflow: auto;
  padding: 16px;
  background: #eef1f5;
  box-sizing: border-box;
}

.dispatch-delivery-note,
.prn-paper {
  width: 210mm;
  height: 148mm;
  min-height: 148mm;
  margin: 0 auto 16px;
  padding: 5mm 8mm 6mm;
  color: #111;
  box-sizing: border-box;
  background: #fff;
  overflow: hidden;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.12);
}

.dispatch-delivery-note {
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  page-break-after: always;
}

.dispatch-delivery-note:last-child {
  page-break-after: auto;
}

.processing-order-table .company-title {
  height: 10mm;
  line-height: 10mm;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  font-size: 22pt;
  font-weight: 700;
  letter-spacing: 1px;
  text-align: center;
  vertical-align: middle;
  border: none !important;
}

.processing-order-table .doc-title {
  height: 9mm;
  line-height: 9mm;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  font-size: 18pt;
  font-weight: 700;
  letter-spacing: 4px;
  text-align: center;
  vertical-align: middle;
  border-top: none !important;
  border-left: none !important;
  border-right: none !important;
}

.processing-order-table {
  width: 194mm;
  border-collapse: collapse;
  table-layout: fixed;
  color: #111;
  font-family: SimSun, 'Microsoft YaHei', sans-serif;
  font-size: 9pt;
  text-align: center;
}

.processing-order-table th,
.processing-order-table td {
  height: 9mm;
  padding: 0.8mm;
  border: 1px solid #111;
  box-sizing: border-box;
  overflow-wrap: anywhere;
  word-break: break-all;
  vertical-align: middle;
  font-weight: 400;
  font-size: 10pt;
  line-height: 1.2;
}

.processing-order-table .section-title {
  height: 8mm;
  font-weight: 500;
  font-size: 11pt;
}

.processing-order-table .label-cell {
  font-weight: 500;
  white-space: nowrap;
  word-break: keep-all;
  overflow-wrap: normal;
}

.processing-order-table .remark-cell {
  text-align: left;
  padding-left: 2mm;
}

.processing-order-table .mini-header {
  height: 7.5mm;
  font-size: 10pt;
  white-space: nowrap;
}

.prn-profile {
  width: 210mm;
  margin: 0 auto 10px;
  color: #303133;
  font-size: 13px;
  font-weight: 600;
  text-align: center;
}

.prn-paper {
  position: relative;
}

.prn-page-number {
  position: absolute;
  top: 1mm;
  right: 4mm;
  z-index: 1;
  color: #909399;
  font-size: 10px;
}

.prn-svg {
  display: block;
  width: 100%;
  height: 100%;
  overflow: visible;
  background: #fff;
}

.prn-svg-line {
  stroke: #202020;
  stroke-width: 1px;
  stroke-linecap: butt;
  stroke-linejoin: miter;
  vector-effect: non-scaling-stroke;
  shape-rendering: geometricPrecision;
}

.prn-svg-text {
  fill: #181818;
  stroke: #181818;
  stroke-width: 0.18px;
  paint-order: stroke fill;
  font-family: 'Microsoft YaHei UI', 'Microsoft YaHei', 'Noto Sans CJK SC', sans-serif;
  font-kerning: none;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0;
  dominant-baseline: central;
  text-rendering: optimizeLegibility;
  white-space: pre;
}

.prn-svg-text.is-company-title {
  stroke-width: 0.3px;
  font-family: 'Microsoft YaHei', SimHei, sans-serif;
  letter-spacing: 1px;
}

.prn-svg-text.is-document-title {
  stroke-width: 0.25px;
  font-family: 'Microsoft YaHei', SimHei, sans-serif;
  letter-spacing: 2px;
}

@media print {
  :global(body *) {
    visibility: hidden;
  }

  .dispatch-print-area,
  .dispatch-print-area * {
    visibility: visible;
  }

  .dispatch-print-area {
    position: absolute;
    left: 0;
    top: 0;
    width: 210mm;
    margin: 0;
    padding: 0;
    max-height: none;
    overflow: visible;
    background: #fff;
  }

  .no-print,
  .prn-preview-area {
    display: none !important;
  }

  .dispatch-delivery-note {
    width: 210mm;
    height: 148mm;
    min-height: 148mm;
    margin: 0;
    padding: 5mm 8mm 6mm;
    overflow: hidden;
    box-shadow: none;
  }
}
</style>
