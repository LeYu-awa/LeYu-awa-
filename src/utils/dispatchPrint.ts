import dayjs from 'dayjs'
import html2pdf from 'html2pdf.js'

export interface DispatchPrintPreviewItem {
  dispatch_id?: number
  task_id?: number
  dispatch_no?: string
  product_name?: string
  process_name?: string
  operator_name?: string
  plan_qty?: number
  reported_qty?: number
  qualified_qty?: number
  remaining_qty?: number
  plan_start_at?: string
  print_status?: string
  inbound_status?: string
  report_status?: string
  dispatch_status?: string
  production_order_no?: string
  product_spec?: string
  process_code?: string
  shift?: string
  production_plan_date?: string
  thickness?: string
  tolerance?: string
  process_params?: string
  material_spec?: string
  input_qty?: number
  center_thickness?: string
  machining_tolerance?: string
  roughness?: string
  printed_at?: string
  dispatch_time?: string
  inbound_qty?: number
  good_qty?: number
  target_qty?: number
  customer_code?: string
  customer_name?: string
  customer_contract_no?: string
  customer_material_code?: string
  delivery_date?: string
  unit?: string
  remark?: string
  customerName?: string
  deliveryDate?: string
  inspection_total_qty?: number
  inspection_qualified_qty?: number
  inspection_unqualified_qty?: number
  inspection_defect_reasons?: string
  inspection_remark?: string
  inspection_inspector?: string
  inspection_date?: string
}

export const dispatchPrintStyle = `
  @page {
    size: A5 landscape;
    margin: 0;
  }

  html,
  body {
    width: 210mm;
    margin: 0;
    padding: 0;
    color: #111;
    font-family: SimSun, 'Microsoft YaHei', sans-serif;
    background: #fff;
  }

  .dispatch-print-area {
    width: 210mm;
    margin: 0;
    padding: 0;
    background: #fff;
  }

  .dispatch-delivery-note {
    width: 210mm;
    height: 148mm;
    min-height: 148mm;
    margin: 0;
    padding: 5mm 8mm 6mm;
    color: #111;
    box-sizing: border-box;
    page-break-after: always;
    background: #fff;
    overflow: hidden;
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
`

export function formatDispatchDate(dateStr?: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

export function formatDispatchDay(dateStr?: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY. M-D')
}

export function formatDispatchDateTime(dateStr?: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY. M-D-HH:mm:ss')
}

export function getDispatchReceiverName(item: DispatchPrintPreviewItem) {
  return item.customer_code || item.customer_name || item.customerName || ''
}

export function getDispatchDeliveryDate(item: DispatchPrintPreviewItem) {
  const value = item.delivery_date || item.deliveryDate
  return value ? dayjs(value).format('YYYY-MM-DD') : ''
}

export function getDispatchRemark(item: DispatchPrintPreviewItem) {
  return item.remark || ''
}

const defectReasonNames: Record<string, string> = {
  crack_qty: '裂纹',
  scratch_qty: '划伤',
  missing_corner_qty: '缺角',
  dirty_qty: '脏污',
  other_defect_qty: '其它'
}

function parseInspectionReasons(value?: string) {
  const text = String(value || '').trim()
  if (!text) return []

  if (text.startsWith('{')) {
    try {
      const details = JSON.parse(text)
      if (details && typeof details === 'object') {
        return Object.entries(defectReasonNames)
          .filter(([key]) => Number(details[key] || 0) > 0)
          .map(([, name]) => name)
      }
    } catch { /* ignore */ }
  }

  return text
    .split(/[、,，;；\s]+/)
    .map(item => item.trim())
    .filter(Boolean)
}

function extractOtherDefectFromRemark(remark?: string) {
  const text = String(remark || '').trim()
  if (!text) return ''
  const match = text.match(/其他不良项目[:：]\s*(.+?)(?:；|$)/)
  return match?.[1]?.trim() || ''
}

export function getInspectionQty(item: DispatchPrintPreviewItem) {
  return Number(item.inspection_total_qty || 0)
}

export function getInspectionQualifiedQty(item: DispatchPrintPreviewItem) {
  return Number(item.inspection_qualified_qty || 0)
}

export function getInspectionUnqualifiedQty(item: DispatchPrintPreviewItem) {
  return Number(item.inspection_unqualified_qty || 0)
}

export function getInspectionPassRate(item: DispatchPrintPreviewItem) {
  const total = getInspectionQty(item)
  if (!total) return ''
  return `${((getInspectionQualifiedQty(item) / total) * 100).toFixed(2)}%`
}

export function getInspectionDefectMark(item: DispatchPrintPreviewItem, defectName: string) {
  const reasons = parseInspectionReasons(item.inspection_defect_reasons)
  if (defectName === '破损' && reasons.includes('脏污')) return '√'
  return reasons.includes(defectName) ? '√' : ''
}

export function getInspectionOtherDefect(item: DispatchPrintPreviewItem) {
  const fromRemark = extractOtherDefectFromRemark(item.inspection_remark)
  if (fromRemark) return fromRemark
  const reasons = parseInspectionReasons(item.inspection_defect_reasons)
  const known = new Set(['裂纹', '划伤', '缺角', '破损', '脏污'])
  return reasons.filter(item => !known.has(item)).join('、')
}

export function getInspectionInspector(item: DispatchPrintPreviewItem) {
  return String(item.inspection_inspector || '').trim()
}

export function getInspectionDate(item: DispatchPrintPreviewItem) {
  return item.inspection_date || ''
}

export function getInspectionDateOnly(item: DispatchPrintPreviewItem) {
  const value = getInspectionDate(item)
  return value ? dayjs(value).format('YYYY-MM-DD') : ''
}

export function getInspectionEntryDateTime(item: DispatchPrintPreviewItem) {
  const value = getInspectionDate(item)
  return value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : ''
}

export function getInspectionRemark(item: DispatchPrintPreviewItem) {
  return String(item.inspection_remark || '')
    .replace(/(?:^|；)\s*其他不良项目[:：]\s*.+?(?=；|$)/g, '')
    .replace(/^；|；$/g, '')
    .trim()
}

export function getDispatchPrintStatusText(status?: string) {
  const map: Record<string, string> = {
    unprinted: '未打印',
    printed: '已打印'
  }
  return map[String(status || '')] || '未打印'
}

export function getDispatchReportStatusText(status?: string) {
  const map: Record<string, string> = {
    pending: '未报工',
    reported: '已报工'
  }
  return map[String(status || '')] || '未报工'
}

export function getDispatchInboundStatusType(status?: string): 'info' | 'warning' | 'success' {
  const map: Record<string, 'info' | 'warning' | 'success'> = {
    none: 'info',
    pending: 'warning',
    completed: 'success'
  }
  return map[String(status || '')] || 'info'
}

export function getDispatchInboundStatusText(status?: string) {
  const map: Record<string, string> = {
    none: '未入库',
    pending: '待入库',
    completed: '已入库'
  }
  return map[String(status || '')] || '未知'
}

export function parseProcessParams(params?: string) {
  if (!params) return {}
  try {
    const parsed = JSON.parse(params)
    return parsed && typeof parsed === 'object' ? parsed as Record<string, unknown> : {}
  } catch (_) {
    return {}
  }
}

function pickParam(params: Record<string, unknown>, keys: string[]) {
  for (const key of keys) {
    const value = params[key]
    if (value !== undefined && value !== null && String(value).trim() !== '') {
      return String(value)
    }
    // 处理嵌套JSON: 键格式为 "StepName_ParamField"，尝试解析StepName对应的JSON字符串
    const idx = key.indexOf('_')
    if (idx > 0) {
      const stepKey = key.substring(0, idx)
      const innerKey = key.substring(idx + 1)
      const stepVal = params[stepKey]
      if (typeof stepVal === 'string' && stepVal.trim() !== '') {
        try {
          const inner = JSON.parse(stepVal)
          if (inner && typeof inner === 'object' && inner[innerKey] !== undefined && inner[innerKey] !== null && String(inner[innerKey]).trim() !== '') {
            return String(inner[innerKey])
          }
        } catch { /* ignore */ }
      }
    }
  }
  return ''
}

function withStepKeys(stepName: string | undefined, keys: string[]) {
  const step = String(stepName || '').trim()
  return step ? [...keys.map(key => `${step}_${key}`), ...keys] : keys
}

function getProcessParamKeyGroups(stepName?: string) {
  const step = String(stepName || '').trim().toLowerCase()
  if (step.includes('粗抛') || step.includes('粗拋') || step.includes('rough')) {
    return {
      materialSpec: ['rough_polish_spec', '粗抛规格', '粗糙规格', 'roughness_spec'],
      centerThickness: ['polishing_center_thickness', '粗抛中心厚度', '抛光中心厚度'],
      machiningTolerance: ['rough_polish_tolerance', '粗抛公差', '粗糙公差'],
      roughness: ['roughness', 'surface_roughness', '粗糙度']
    }
  }
  if (step.includes('精抛') || step.includes('精拋') || step.includes('fine')) {
    return {
      materialSpec: ['fine_polish_spec', '精抛规格'],
      centerThickness: ['fine_polish_center_thickness', '精抛中心厚度'],
      machiningTolerance: ['fine_polish_tolerance', '精抛公差'],
      roughness: ['roughness', 'surface_roughness', '粗糙度']
    }
  }
  if (step.includes('研磨') || step.includes('grind')) {
    return {
      materialSpec: ['grinding_spec', '研磨规格'],
      centerThickness: ['grinding_center_thickness', '研磨中心厚度'],
      machiningTolerance: ['grinding_tolerance', '研磨公差'],
      roughness: ['roughness', 'surface_roughness', '粗糙度']
    }
  }
  return {
    materialSpec: ['来料尺寸', '来料规格', '来料尺寸规格', 'material_spec', 'input_size', 'incoming_size', 'grinding_spec', 'rough_polish_spec', 'fine_polish_spec'],
    centerThickness: ['中心厚度', '中心厚度(mm)', 'center_thickness', 'thickness', 'grinding_center_thickness', 'polishing_center_thickness', 'fine_polish_center_thickness'],
    machiningTolerance: ['加工公差', '加工公差(mm)', '加工厚度', '加工厚度(mm)', 'tolerance', 'machining_tolerance', 'grinding_tolerance', 'rough_polish_tolerance', 'fine_polish_tolerance'],
    roughness: ['粗糙度', '粗糙度()', 'roughness', 'surface_roughness']
  }
}

export function getProcessingParam(item: DispatchPrintPreviewItem, field: 'materialSpec' | 'centerThickness' | 'machiningTolerance' | 'roughness') {
  const params = parseProcessParams(item.process_params)
  const maps = getProcessParamKeyGroups(item.process_name)
  const directValue: Record<typeof field, string | undefined> = {
    materialSpec: item.material_spec,
    centerThickness: item.center_thickness || item.thickness,
    machiningTolerance: item.machining_tolerance || item.tolerance,
    roughness: item.roughness
  }
  return String(directValue[field] || pickParam(params, withStepKeys(item.process_name, maps[field])) || '')
}

export function getPrintedAt(item: DispatchPrintPreviewItem) {
  return item.printed_at || dayjs().format('YYYY-MM-DD HH:mm:ss')
}

export type NantianRawPrintOptions = {
  printerName?: string
  proxyUrl?: string
  jobName?: string
}

export interface DeliveryRawPrnItem {
  productionOrderNo?: string
  contractNo?: string
  customerContractNo?: string
  customerMaterialCode?: string
  materialCode?: string
  productName?: string
  productSpec?: string
  unit?: string
  quantity?: number
  unitPrice?: number
  amount?: number
  remark?: string
}

export interface DeliveryRawPrnNote {
  documentNo: string
  customerName: string
  receiverName?: string
  deliveryDate: string
  shipper?: string
  totalQuantity?: number
  totalAmount?: number
  remark?: string
  items: DeliveryRawPrnItem[]
}

export type NantianA5LandscapeProfile = {
  paperWidthMm: number
  paperHeightMm: number
  printableColumns: number
  printableRows: number
  pageLengthLines: number
  encoding: 'GB18030' | 'GBK'
}

export const NANTIAN_A5_LANDSCAPE_PROFILE: NantianA5LandscapeProfile = {
  paperWidthMm: 210,
  paperHeightMm: 148,
  printableColumns: 120,
  printableRows: 34,
  pageLengthLines: 35,
  encoding: 'GB18030'
}

const ESC = '\x1B'
const FS = '\x1C'
const CRLF = '\r\n'
const FF = '\x0C'
const ESC_BOLD_ON = `${ESC}E`
const ESC_BOLD_OFF = `${ESC}F`
const ESC_DOUBLE_WIDTH_ON = `${ESC}W${String.fromCharCode(1)}`
const ESC_DOUBLE_WIDTH_OFF = `${ESC}W${String.fromCharCode(0)}`
const ESC_DOUBLE_HEIGHT_ON = `${ESC}w${String.fromCharCode(1)}`
const ESC_DOUBLE_HEIGHT_OFF = `${ESC}w${String.fromCharCode(0)}`
// GB18030线框字符和竖线均占2个打印列：内容列共100列，10个边界共20列，合计120列。
const DISPATCH_PRN_COLUMN_WIDTHS = [10, 12, 12, 10, 10, 10, 12, 12, 12]
// 9列送货单：序号(6)、客户合同编号(14)、客户物料编码(14)、产品名称(14)、规格(12)、单位(8)、数量(8)、金额(12)、备注(12)=100+10个竖线×2=120列
const DELIVERY_PRN_COLUMN_WIDTHS = [6, 14, 14, 14, 12, 8, 8, 12, 12]
const DELIVERY_PRN_MAX_ITEMS = 9
const DEFAULT_NANTIAN_PRINT_PROXY_URL = 'http://127.0.0.1:51770'

function getProcessSectionTitle(item: DispatchPrintPreviewItem) {
  const processName = String((item as any).process_name || (item as any).step_name || '').trim()
  return processName ? `${processName}加工参数` : '加工参数'
}

function getTextWidth(text: string) {
  return Array.from(text).reduce((width, char) => {
    const code = char.codePointAt(0) || 0
    if (code <= 0x1f || code === 0x7f) return width
    return width + (/[^\x00-\xff]/.test(char) ? 2 : 1)
  }, 0)
}

function sliceTextByWidth(text: string, maxWidth: number) {
  let output = ''
  let width = 0
  for (const char of Array.from(text)) {
    const charWidth = getTextWidth(char)
    if (width + charWidth > maxWidth) break
    output += char
    width += charWidth
  }
  return output
}

function fitCellText(value: unknown, width: number, fieldName: string, overflowFields: string[], align: 'left' | 'center' | 'right' = 'center') {
  const text = String(value ?? '').replace(/[\r\n\t]+/g, ' ').trim()
  if (getTextWidth(text) > width) {
    overflowFields.push(`${fieldName}(${getTextWidth(text)}/${width})`)
  }
  const fitted = sliceTextByWidth(text, width)
  const space = width - getTextWidth(fitted)
  if (align === 'left') return fitted + ' '.repeat(space)
  if (align === 'right') return ' '.repeat(space) + fitted
  const left = Math.floor(space / 2)
  return ' '.repeat(left) + fitted + ' '.repeat(space - left)
}

function centerLine(text: string, width = NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns) {
  return fitCellText(text, width, text, [], 'center')
}

function buildPrnTitleLine(text: string, options: { bold?: boolean; doubleWidth?: boolean; doubleHeight?: boolean }) {
  const logicalWidth = options.doubleWidth
    ? Math.floor(NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns / 2)
    : NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns
  const prefix = `${options.bold ? ESC_BOLD_ON : ''}${options.doubleWidth ? ESC_DOUBLE_WIDTH_ON : ''}${options.doubleHeight ? ESC_DOUBLE_HEIGHT_ON : ''}`
  const suffix = `${options.doubleHeight ? ESC_DOUBLE_HEIGHT_OFF : ''}${options.doubleWidth ? ESC_DOUBLE_WIDTH_OFF : ''}${options.bold ? ESC_BOLD_OFF : ''}`
  return `${prefix}${centerLine(text, logicalWidth)}${suffix}`
}

function getSpanWidth(startColumn: number, span: number) {
  return DISPATCH_PRN_COLUMN_WIDTHS
    .slice(startColumn, startColumn + span)
    .reduce((sum, width) => sum + width, 0) + (span - 1) * 2
}

type DispatchPrnCell = {
  text: unknown
  span?: number
  fieldName?: string
  align?: 'left' | 'center' | 'right'
}

type DispatchPrnSeparatorLabel = {
  columnIndex: number
  text: string
}

type DispatchPrnRow = {
  cells: DispatchPrnCell[]
  skipSeparatorSegmentsAfter?: number[]
  separatorLabelsAfter?: DispatchPrnSeparatorLabel[]
}

function getRowBoundaryIndexes(cells: DispatchPrnCell[]) {
  const boundaries = new Set<number>([0])
  let columnIndex = 0

  cells.forEach(cell => {
    columnIndex += cell.span || 1
    boundaries.add(columnIndex)
  })

  if (columnIndex !== DISPATCH_PRN_COLUMN_WIDTHS.length) {
    throw new Error('派工单PRN列配置错误，请检查单元格合并设置')
  }

  return boundaries
}

function getBorderJunctionChar(
  left: boolean,
  right: boolean,
  top: boolean,
  bottom: boolean
) {
  const key = `${left ? 1 : 0}${right ? 1 : 0}${top ? 1 : 0}${bottom ? 1 : 0}`
  const borderChars: Record<string, string> = {
    '1100': '─',
    '0011': '│',
    '0101': '┌',
    '1101': '┬',
    '1001': '┐',
    '0111': '├',
    '1111': '┼',
    '1011': '┤',
    '0110': '└',
    '1110': '┴',
    '1010': '┘'
  }

  if (borderChars[key]) return borderChars[key]
  if (left || right) return '─'
  if (top || bottom) return '│'
  return ' '
}

function buildRowSeparator(
  upperCells: DispatchPrnCell[] | null,
  lowerCells: DispatchPrnCell[] | null,
  skipSegments: number[] = [],
  labels: DispatchPrnSeparatorLabel[] = []
) {
  const upperBoundaries = upperCells ? getRowBoundaryIndexes(upperCells) : new Set<number>()
  const lowerBoundaries = lowerCells ? getRowBoundaryIndexes(lowerCells) : new Set<number>()
  const horizontalSegments = DISPATCH_PRN_COLUMN_WIDTHS.map((_, index) => !skipSegments.includes(index))
  const labelsByColumn = new Map(labels.map(label => [label.columnIndex, label.text]))
  let line = ''

  for (let boundaryIndex = 0; boundaryIndex <= DISPATCH_PRN_COLUMN_WIDTHS.length; boundaryIndex += 1) {
    const left = boundaryIndex > 0 && horizontalSegments[boundaryIndex - 1] === true
    const right = boundaryIndex < DISPATCH_PRN_COLUMN_WIDTHS.length && horizontalSegments[boundaryIndex] === true
    const top = upperBoundaries.has(boundaryIndex)
    const bottom = lowerBoundaries.has(boundaryIndex)
    const junction = getBorderJunctionChar(left, right, top, bottom)
    line += junction === ' ' ? '  ' : junction

    if (boundaryIndex < DISPATCH_PRN_COLUMN_WIDTHS.length) {
      const width = DISPATCH_PRN_COLUMN_WIDTHS[boundaryIndex] || 0
      const label = labelsByColumn.get(boundaryIndex)
      line += horizontalSegments[boundaryIndex]
        ? '─'.repeat(width / 2)
        : label
          ? fitCellText(label, width, label, [])
          : ' '.repeat(width)
    }
  }

  return line
}

function buildTableRow(cells: DispatchPrnCell[], overflowFields: string[]) {
  getRowBoundaryIndexes(cells)
  let columnIndex = 0
  let line = '│'

  cells.forEach(cell => {
    const span = cell.span || 1
    const width = getSpanWidth(columnIndex, span)
    line += fitCellText(cell.text, width, cell.fieldName || String(cell.text || ''), overflowFields, cell.align)
    line += '│'
    columnIndex += span
  })

  return line
}

function buildDispatchPrnPage(item: DispatchPrintPreviewItem, pageIndex: number, totalPages: number) {
  const overflowFields: string[] = []
  const rows: DispatchPrnRow[] = [
    {
      cells: [
        { text: '生产单号' },
        { text: item.production_order_no || '-', span: 2, fieldName: '生产单号' },
        { text: '派工单号' },
        { text: item.dispatch_no || '-', span: 2, fieldName: '派工单号' },
        { text: '工艺编号' },
        { text: item.process_code || '-', span: 2, fieldName: '工艺编号' }
      ]
    },
    {
      cells: [
        { text: '计划时间' },
        { text: formatDispatchDate(item.plan_start_at), span: 2, fieldName: '计划时间' },
        { text: '班次' },
        { text: item.shift || '-', span: 2, fieldName: '班次' },
        { text: '派工时间' },
        { text: formatDispatchDateTime(getPrintedAt(item)), span: 2, fieldName: '派工时间' }
      ]
    },
    {
      cells: [
        { text: '' },
        { text: '产品名称' },
        { text: '成品规格' },
        { text: '计划数量' },
        { text: '交货日期', span: 2 },
        { text: '客户代码', span: 3 }
      ],
      skipSeparatorSegmentsAfter: [0],
      separatorLabelsAfter: [{ columnIndex: 0, text: '生产计划' }]
    },
    {
      cells: [
        { text: '' },
        { text: item.product_name || '-', fieldName: '产品名称' },
        { text: item.product_spec || '-', fieldName: '成品规格' },
        { text: item.plan_qty || 0, fieldName: '计划数量' },
        { text: getDispatchDeliveryDate(item) || '-', span: 2, fieldName: '交货日期' },
        { text: getDispatchReceiverName(item) || '-', span: 3, fieldName: '客户代码' }
      ]
    },
    {
      cells: [
        { text: getProcessSectionTitle(item), span: 9, fieldName: '加工参数标题' }
      ]
    },
    {
      cells: [
        { text: '操作人' },
        { text: '来料尺寸' },
        { text: '投入数量' },
        { text: '中心厚度' },
        { text: '加工公差', span: 2 },
        { text: '粗糙度' },
        { text: '备注', span: 2 }
      ]
    },
    {
      cells: [
        { text: item.operator_name || '', fieldName: '操作人' },
        { text: getProcessingParam(item, 'materialSpec'), fieldName: '来料尺寸' },
        { text: item.input_qty || item.plan_qty || '', fieldName: '投入数量' },
        { text: getProcessingParam(item, 'centerThickness'), fieldName: '中心厚度' },
        { text: getProcessingParam(item, 'machiningTolerance'), span: 2, fieldName: '加工公差' },
        { text: getProcessingParam(item, 'roughness'), fieldName: '粗糙度' },
        { text: getDispatchRemark(item), span: 2, fieldName: '加工备注' }
      ]
    },
    {
      cells: [{ text: '品质检验', span: 9 }]
    },
    {
      cells: [
        { text: '' },
        { text: '' },
        { text: '' },
        { text: '' },
        { text: '不良项目记录', span: 5 }
      ],
      skipSeparatorSegmentsAfter: [0, 1, 2, 3],
      separatorLabelsAfter: [
        { columnIndex: 0, text: '检验数量' },
        { columnIndex: 1, text: '合格数' },
        { columnIndex: 2, text: '不合格数' },
        { columnIndex: 3, text: '合格率' }
      ]
    },
    {
      cells: [
        { text: '' },
        { text: '' },
        { text: '' },
        { text: '' },
        { text: '裂纹' },
        { text: '划伤' },
        { text: '缺角' },
        { text: '破损' },
        { text: '其它' }
      ]
    },
    {
      cells: [
        { text: getInspectionQty(item) || '', fieldName: '检验数量' },
        { text: getInspectionQualifiedQty(item) || '', fieldName: '合格数' },
        { text: getInspectionUnqualifiedQty(item) || '', fieldName: '不合格数' },
        { text: getInspectionPassRate(item), fieldName: '合格率' },
        { text: getInspectionDefectMark(item, '裂纹'), fieldName: '裂纹' },
        { text: getInspectionDefectMark(item, '划伤'), fieldName: '划伤' },
        { text: getInspectionDefectMark(item, '缺角'), fieldName: '缺角' },
        { text: getInspectionDefectMark(item, '破损'), fieldName: '破损' },
        { text: getInspectionOtherDefect(item), fieldName: '其它不良' }
      ]
    },
    {
      cells: [
        { text: '检验员：' },
        { text: getInspectionInspector(item), fieldName: '检验员' },
        { text: '检验日期：' },
        { text: getInspectionDateOnly(item), span: 2, fieldName: '检验日期' },
        { text: '录入日期：', span: 2 },
        { text: getInspectionEntryDateTime(item), span: 2, fieldName: '录入日期' }
      ]
    },
    {
      cells: [
        { text: '备注事项' },
        { text: getInspectionRemark(item), span: 8, fieldName: '备注事项', align: 'left' }
      ]
    }
  ]

  const tableLines: string[] = []
  const firstRow = rows[0]
  if (firstRow) {
    tableLines.push(buildRowSeparator(null, firstRow.cells))
  }

  rows.forEach((row, rowIndex) => {
    const nextRow = rows[rowIndex + 1]
    tableLines.push(buildTableRow(row.cells, overflowFields))
    tableLines.push(buildRowSeparator(
      row.cells,
      nextRow?.cells || null,
      row.skipSeparatorSegmentsAfter,
      row.separatorLabelsAfter
    ))
  })

  const lines = [
    buildPrnTitleLine('铜陵智芯半导体有限公司', { bold: true, doubleWidth: true, doubleHeight: true }),
    '',
    buildPrnTitleLine('生 产 加 工 单', { bold: true, doubleWidth: true }),
    '',
    centerLine(totalPages > 1 ? `第 ${pageIndex + 1} / ${totalPages} 张` : ''),
    ...tableLines
  ]

  if (overflowFields.length > 0) {
    throw new Error(`派工单 ${item.dispatch_no || item.production_order_no || ''} 以下字段超出A5横向单页PRN列宽：${Array.from(new Set(overflowFields)).join('、')}`)
  }

  if (lines.length > NANTIAN_A5_LANDSCAPE_PROFILE.printableRows) {
    throw new Error(`派工单 ${item.dispatch_no || item.production_order_no || ''} 超出A5横向单页行数限制：${lines.length}/${NANTIAN_A5_LANDSCAPE_PROFILE.printableRows}`)
  }

  const remainingRows = NANTIAN_A5_LANDSCAPE_PROFILE.printableRows - lines.length
  const topPaddingRows = Math.floor(remainingRows / 2)
  const bottomPaddingRows = remainingRows - topPaddingRows
  const centeredLines = [
    ...Array.from({ length: topPaddingRows }, () => ''),
    ...lines,
    ...Array.from({ length: bottomPaddingRows }, () => '')
  ]

  return centeredLines.join(CRLF)
}

function buildNantianRawDocument(pages: string[]) {
  const initCommands = [
    `${ESC}@`,
    `${FS}&`,
    `${ESC}g`,
    `${ESC}2`,
    `${ESC}C${String.fromCharCode(NANTIAN_A5_LANDSCAPE_PROFILE.pageLengthLines)}`,
    `${ESC}l${String.fromCharCode(0)}`,
    `${ESC}Q${String.fromCharCode(NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns)}`,
    `${ESC}U${String.fromCharCode(1)}`
  ].join('')
  const resetCommands = `${ESC}U${String.fromCharCode(0)}${FS}.${ESC}@`
  return `${initCommands}${pages.map(page => `${page}${FF}`).join('')}${resetCommands}`
}

export function buildDispatchRawPrnText(items: DispatchPrintPreviewItem[]) {
  if (!items.length) {
    throw new Error('暂无可打印的派工单')
  }

  return buildNantianRawDocument(items.map((item, index) => buildDispatchPrnPage(item, index, items.length)))
}

function buildDeliveryBorder(widths: number[], position: 'top' | 'middle' | 'bottom') {
  const chars = position === 'top'
    ? ['┌', '┬', '┐']
    : position === 'bottom'
      ? ['└', '┴', '┘']
      : ['├', '┼', '┤']
  return `${chars[0]}${widths.map(width => '─'.repeat(width / 2)).join(chars[1])}${chars[2]}`
}

function buildDeliveryRow(
  values: unknown[],
  widths: number[],
  overflowFields: string[],
  fieldNames: string[] = [],
  aligns: Array<'left' | 'center' | 'right'> = []
) {
  return `│${values.map((value, index) => fitCellText(
    value,
    widths[index] || 0,
    fieldNames[index] || String(value || ''),
    overflowFields,
    aligns[index] || 'center'
  )).join('│')}│`
}

function formatDeliveryAmount(value: number) {
  return Number(value || 0).toFixed(2)
}

function buildDeliveryPrnPage(note: DeliveryRawPrnNote, pageItems: DeliveryRawPrnItem[], pageIndex: number, pageCount: number) {
  const overflowFields: string[] = []
  const widths = DELIVERY_PRN_COLUMN_WIDTHS
  const headers = ['序号', '客户合同编号', '客户物料编码', '产品名称', '规格', '单位', '数量', '金额', '备注']
  const aligns: Array<'left' | 'center' | 'right'> = ['center', 'center', 'center', 'left', 'left', 'center', 'right', 'right', 'left']
  const itemRows = Array.from({ length: DELIVERY_PRN_MAX_ITEMS }, (_, index) => {
    const item = pageItems[index]
    if (!item) {
      return buildDeliveryRow(Array.from({ length: headers.length }, () => ''), widths, overflowFields)
    }
    const itemNumber = pageIndex * DELIVERY_PRN_MAX_ITEMS + index + 1
    const quantity = Number(item.quantity || 0)
    const amount = item.amount != null ? Number(item.amount) : Number(item.unitPrice || 0) * quantity
    const values: unknown[] = [
      itemNumber,
      item.customerContractNo || item.contractNo || item.productionOrderNo || '-',
      item.customerMaterialCode || item.materialCode || '-',
      item.productName || '-',
      item.productSpec || '-',
      item.unit || 'PCS',
      quantity,
      formatDeliveryAmount(amount),
      item.remark || '-'
    ]
    const fieldNames = [
      `第${itemNumber}条序号`,
      `第${itemNumber}条客户合同编号`,
      `第${itemNumber}条客户物料编码`,
      `第${itemNumber}条产品名称`,
      `第${itemNumber}条规格`,
      `第${itemNumber}条单位`,
      `第${itemNumber}条数量`,
      `第${itemNumber}条金额`,
      `第${itemNumber}条备注`
    ]
    return buildDeliveryRow(values, widths, overflowFields, fieldNames, aligns)
  })
  const totalQuantity = note.totalQuantity != null
    ? Number(note.totalQuantity)
    : note.items.reduce((sum, item) => sum + Number(item.quantity || 0), 0)
  const totalAmount = note.totalAmount != null
    ? Number(note.totalAmount)
    : note.items.reduce((sum, item) => sum + (item.amount != null ? Number(item.amount) : Number(item.unitPrice || 0) * Number(item.quantity || 0)), 0)
  const itemRemarks = note.items.map(item => String(item.remark || '').trim()).filter(Boolean)
  const remark = note.remark || Array.from(new Set(itemRemarks)).join('；') || '-'
  const summaryValues = ['合计', '', '', '', '', '', totalQuantity, formatDeliveryAmount(totalAmount), '']
  const pageLabel = pageCount > 1 ? `第 ${pageIndex + 1}/${pageCount} 页` : ''
  const tableLines = [
    buildDeliveryBorder(widths, 'top'),
    buildDeliveryRow(headers, widths, overflowFields, headers),
    buildDeliveryBorder(widths, 'middle'),
    ...itemRows.flatMap(row => [row, buildDeliveryBorder(widths, 'middle')]),
    buildDeliveryRow(
      summaryValues,
      widths,
      overflowFields,
      headers.map(header => `合计${header}`),
      ['center', 'center', 'center', 'center', 'center', 'center', 'right', 'right', 'center']
    ),
    buildDeliveryBorder(widths, 'bottom')
  ]
  const lines = [
    buildPrnTitleLine('铜陵智芯半导体有限公司', { bold: true, doubleWidth: true, doubleHeight: true }),
    buildPrnTitleLine('送 货 单', { bold: true, doubleWidth: true }),
    `${fitCellText(`送货单号：${note.documentNo || '-'}`, 60, '送货单号', overflowFields, 'left')}${fitCellText(`日期：${note.deliveryDate || '-'}`, 60, '日期', overflowFields, 'right')}`,
    `${fitCellText(`客户：${note.customerName || '-'}`, 60, '客户', overflowFields, 'left')}${fitCellText(`收货人：${note.receiverName || '-'}`, 60, '收货人', overflowFields, 'right')}`,
    `${fitCellText(`发货人：${note.shipper || '-'}`, 60, '发货人', overflowFields, 'left')}${fitCellText(pageLabel, 60, '页码', overflowFields, 'right')}`,
    ...tableLines,
    fitCellText(`备注：${remark}`, NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns, '备注', overflowFields, 'left')
  ]

  if (overflowFields.length > 0) {
    throw new Error(`送货单 ${note.documentNo || ''} 以下字段超出A5横向PRN列宽：${Array.from(new Set(overflowFields)).join('、')}`)
  }
  if (lines.length > NANTIAN_A5_LANDSCAPE_PROFILE.printableRows) {
    throw new Error(`送货单 ${note.documentNo || ''} 内容超出A5横向打印范围：${lines.length}/${NANTIAN_A5_LANDSCAPE_PROFILE.printableRows}行`)
  }
  return [...lines, ...Array.from({ length: NANTIAN_A5_LANDSCAPE_PROFILE.printableRows - lines.length }, () => '')].join(CRLF)
}

export function buildDeliveryRawPrnText(notes: DeliveryRawPrnNote[]) {
  if (!notes.length) {
    throw new Error('暂无可打印的送货单')
  }

  const pages = notes.flatMap(note => {
    const chunks = note.items.length
      ? Array.from({ length: Math.ceil(note.items.length / DELIVERY_PRN_MAX_ITEMS) }, (_, index) => note.items.slice(index * DELIVERY_PRN_MAX_ITEMS, (index + 1) * DELIVERY_PRN_MAX_ITEMS))
      : [[]]
    return chunks.map((items, index) => buildDeliveryPrnPage(note, items, index, chunks.length))
  })
  return buildNantianRawDocument(pages)
}

export type NantianPrnPreviewSegment = {
  text: string
  bold: boolean
  doubleWidth: boolean
  doubleHeight: boolean
}

export type NantianPrnPreviewGlyph = {
  text: string
  columns: number
  bold: boolean
  doubleWidth: boolean
  doubleHeight: boolean
}

export type NantianPrnPreviewLine = {
  text: string
  segments: NantianPrnPreviewSegment[]
  glyphs: NantianPrnPreviewGlyph[]
}

export type NantianPrnPreviewSvgLine = {
  x1: number
  y1: number
  x2: number
  y2: number
}

export type NantianPrnPreviewSvgText = {
  text: string
  x: number
  y: number
  fontSize: number
  bold: boolean
  anchor: 'start' | 'middle'
  variant: 'body' | 'delivery-meta' | 'document-title' | 'company-title'
}

export type NantianPrnPreviewPage = {
  pageNumber: number
  lines: NantianPrnPreviewLine[]
  borderLines: NantianPrnPreviewSvgLine[]
  texts: NantianPrnPreviewSvgText[]
  text: string
}

export type NantianPrnPreview = {
  printerName: '南天24针'
  paper: 'A5横向'
  paperWidthMm: number
  paperHeightMm: number
  printableColumns: number
  printableRows: number
  encoding: 'GB18030' | 'GBK'
  pages: NantianPrnPreviewPage[]
}

const NANTIAN_PRN_SVG_COLUMN_UNIT = 16
const NANTIAN_PRN_SVG_ROW_UNIT = 40
export const NANTIAN_PRN_SVG_WIDTH = NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns * NANTIAN_PRN_SVG_COLUMN_UNIT
export const NANTIAN_PRN_SVG_HEIGHT = NANTIAN_A5_LANDSCAPE_PROFILE.printableRows * NANTIAN_PRN_SVG_ROW_UNIT

const NANTIAN_PRN_BORDER_DIRECTIONS: Record<string, Array<'left' | 'right' | 'top' | 'bottom'>> = {
  '─': ['left', 'right'],
  '│': ['top', 'bottom'],
  '┌': ['right', 'bottom'],
  '┬': ['left', 'right', 'bottom'],
  '┐': ['left', 'bottom'],
  '├': ['right', 'top', 'bottom'],
  '┼': ['left', 'right', 'top', 'bottom'],
  '┤': ['left', 'top', 'bottom'],
  '└': ['right', 'top'],
  '┴': ['left', 'right', 'top'],
  '┘': ['left', 'top']
}

function buildNantianPrnSvgPage(lines: NantianPrnPreviewLine[]) {
  const borderLines: NantianPrnPreviewSvgLine[] = []
  const borderLineKeys = new Set<string>()
  const texts: NantianPrnPreviewSvgText[] = []
  const isDeliveryPage = lines.some(line => line.text.includes('送 货 单'))

  const appendBorderLine = (line: NantianPrnPreviewSvgLine) => {
    const x1 = Math.min(line.x1, line.x2)
    const x2 = Math.max(line.x1, line.x2)
    const y1 = Math.min(line.y1, line.y2)
    const y2 = Math.max(line.y1, line.y2)
    const key = `${x1},${y1},${x2},${y2}`
    if (borderLineKeys.has(key)) return
    borderLineKeys.add(key)
    borderLines.push({ x1, y1, x2, y2 })
  }

  lines.slice(0, NANTIAN_A5_LANDSCAPE_PROFILE.printableRows).forEach((line, rowIndex) => {
    let column = 0
    let pendingSpaceColumns = 0
    let currentText: {
      text: string
      startColumn: number
      columns: number
      bold: boolean
      doubleWidth: boolean
      doubleHeight: boolean
    } | null = null

    const flushText = () => {
      if (currentText?.text) {
        const isDeliveryMetaRow = isDeliveryPage && /^(送货单号：|客户：|发货人：)/.test(line.text.trimStart())
        const variant = currentText.doubleHeight
          ? 'company-title'
          : currentText.doubleWidth
            ? 'document-title'
            : isDeliveryMetaRow
              ? 'delivery-meta'
              : 'body'
        const isTitle = variant === 'company-title' || variant === 'document-title'
        const baseY = (rowIndex + 0.5) * NANTIAN_PRN_SVG_ROW_UNIT
        const fontSize = variant === 'company-title'
          ? (isDeliveryPage ? 52 : 64)
          : variant === 'document-title'
            ? (isDeliveryPage ? 36 : 36)
            : variant === 'delivery-meta'
              ? 26
              : (isDeliveryPage ? 24 : 26)
        const y = variant === 'company-title'
          ? (isDeliveryPage ? 24 : baseY + 4)
          : variant === 'document-title'
            ? (isDeliveryPage ? 68 : baseY + 4)
            : variant === 'delivery-meta'
              ? baseY + 2
              : baseY

        texts.push({
          text: currentText.text,
          x: isTitle
            ? NANTIAN_PRN_SVG_WIDTH / 2
            : currentText.startColumn * NANTIAN_PRN_SVG_COLUMN_UNIT,
          y,
          fontSize,
          bold: currentText.bold || variant === 'delivery-meta',
          anchor: isTitle ? 'middle' : 'start',
          variant
        })
      }
      currentText = null
      pendingSpaceColumns = 0
    }

    for (const glyph of line.glyphs) {
      if (column >= NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns) break

      const startColumn = column
      const endColumn = Math.min(
        NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns,
        startColumn + glyph.columns
      )
      const directions = NANTIAN_PRN_BORDER_DIRECTIONS[glyph.text]

      if (directions) {
        flushText()
        const x1 = startColumn * NANTIAN_PRN_SVG_COLUMN_UNIT
        const x2 = endColumn * NANTIAN_PRN_SVG_COLUMN_UNIT
        const y1 = rowIndex * NANTIAN_PRN_SVG_ROW_UNIT
        const y2 = (rowIndex + 1) * NANTIAN_PRN_SVG_ROW_UNIT
        const centerX = (x1 + x2) / 2
        const centerY = (y1 + y2) / 2

        if (directions.includes('left')) appendBorderLine({ x1, y1: centerY, x2: centerX, y2: centerY })
        if (directions.includes('right')) appendBorderLine({ x1: centerX, y1: centerY, x2, y2: centerY })
        if (directions.includes('top')) appendBorderLine({ x1: centerX, y1, x2: centerX, y2: centerY })
        if (directions.includes('bottom')) appendBorderLine({ x1: centerX, y1: centerY, x2: centerX, y2 })
      } else if (glyph.text === ' ') {
        if (currentText) pendingSpaceColumns += endColumn - startColumn
      } else {
        // 固定列文本之间的大段空格表示独立字段，必须按实际列坐标分开渲染。
        // 否则 SVG 使用比例字体时，日期、收货人等右侧字段会挤到左侧。
        if (currentText && pendingSpaceColumns >= 4) {
          flushText()
        }

        const sameStyle = currentText &&
          currentText.bold === glyph.bold &&
          currentText.doubleWidth === glyph.doubleWidth &&
          currentText.doubleHeight === glyph.doubleHeight

        if (!sameStyle) {
          flushText()
          currentText = {
            text: '',
            startColumn,
            columns: 0,
            bold: glyph.bold,
            doubleWidth: glyph.doubleWidth,
            doubleHeight: glyph.doubleHeight
          }
        }

        if (currentText) {
          if (pendingSpaceColumns > 0) {
            currentText.text += ' '.repeat(Math.max(1, Math.round(
              pendingSpaceColumns / (glyph.doubleWidth ? 2 : 1)
            )))
            currentText.columns += pendingSpaceColumns
            pendingSpaceColumns = 0
          }
          currentText.text += glyph.text
          currentText.columns += endColumn - startColumn
        }
      }

      column = endColumn
    }

    flushText()
  })

  return { borderLines, texts }
}

export function parseNantianPrn(rawText: string): NantianPrnPreview {
  if (!rawText) {
    throw new Error('PRN内容为空，无法生成针式打印预览')
  }

  let bold = false
  let doubleWidth = false
  let doubleHeight = false
  let currentLine: NantianPrnPreviewSegment[] = []
  let currentPage: NantianPrnPreviewLine[] = []
  const parsedPages: NantianPrnPreviewLine[][] = []

  const appendText = (text: string) => {
    const previous = currentLine[currentLine.length - 1]
    if (
      previous &&
      previous.bold === bold &&
      previous.doubleWidth === doubleWidth &&
      previous.doubleHeight === doubleHeight
    ) {
      previous.text += text
      return
    }
    currentLine.push({ text, bold, doubleWidth, doubleHeight })
  }

  const finishLine = () => {
    const text = currentLine.map(segment => segment.text).join('')
    const glyphs = currentLine.flatMap(segment => Array.from(segment.text).map(char => ({
      text: char,
      columns: getTextWidth(char) * (segment.doubleWidth ? 2 : 1),
      bold: segment.bold,
      doubleWidth: segment.doubleWidth,
      doubleHeight: segment.doubleHeight
    })))
    currentPage.push({ text, segments: currentLine, glyphs })
    currentLine = []
  }

  const finishPage = () => {
    if (currentLine.length > 0) finishLine()
    if (currentPage.some(line => line.text.trim() !== '')) {
      parsedPages.push(currentPage)
    }
    currentPage = []
  }

  let index = 0
  while (index < rawText.length) {
    const current = rawText[index]
    if (current === undefined) break

    if (current === ESC) {
      const command = rawText[index + 1] || ''
      if (command === '@') {
        bold = false
        doubleWidth = false
        doubleHeight = false
        index += 2
        continue
      }
      if (command === 'E') {
        bold = true
        index += 2
        continue
      }
      if (command === 'F') {
        bold = false
        index += 2
        continue
      }
      if (command === 'W') {
        doubleWidth = rawText.charCodeAt(index + 2) !== 0
        index += 3
        continue
      }
      if (command === 'w') {
        doubleHeight = rawText.charCodeAt(index + 2) !== 0
        index += 3
        continue
      }
      index += ['C', 'l', 'Q', 'U'].includes(command) ? 3 : 2
      continue
    }

    if (current === FS) {
      index += 2
      continue
    }

    if (current === FF) {
      finishPage()
      index += 1
      continue
    }

    if (current === '\r' || current === '\n') {
      finishLine()
      if (current === '\r' && rawText[index + 1] === '\n') index += 2
      else index += 1
      continue
    }

    appendText(current)
    index += 1
  }

  finishPage()

  const pages = parsedPages.map((lines, pageIndex) => {
    const svgPage = buildNantianPrnSvgPage(lines)
    return {
      pageNumber: pageIndex + 1,
      lines,
      borderLines: svgPage.borderLines,
      texts: svgPage.texts,
      text: lines.map(line => line.text).join(CRLF)
    }
  })

  if (!pages.length) {
    throw new Error('PRN内容未解析到可打印页面')
  }

  return {
    printerName: '南天24针',
    paper: 'A5横向',
    paperWidthMm: NANTIAN_A5_LANDSCAPE_PROFILE.paperWidthMm,
    paperHeightMm: NANTIAN_A5_LANDSCAPE_PROFILE.paperHeightMm,
    printableColumns: NANTIAN_A5_LANDSCAPE_PROFILE.printableColumns,
    printableRows: NANTIAN_A5_LANDSCAPE_PROFILE.printableRows,
    encoding: NANTIAN_A5_LANDSCAPE_PROFILE.encoding,
    pages
  }
}

export function parseNantianDispatchPrn(rawText: string): NantianPrnPreview {
  return parseNantianPrn(rawText)
}

function getNantianPrintProxyUrl(url?: string) {
  const configured = url || import.meta.env.VITE_NANTIAN_PRINT_PROXY_URL || window.localStorage.getItem('nantianPrintProxyUrl') || DEFAULT_NANTIAN_PRINT_PROXY_URL
  return String(configured).replace(/\/$/, '')
}

async function postToNantianPrintProxy(path: string, body: Record<string, unknown>, proxyUrl?: string) {
  const url = `${getNantianPrintProxyUrl(proxyUrl)}${path}`
  let response: Response
  try {
    response = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body)
    })
  } catch {
    throw new Error(`本地打印代理未连接，请确认南天RAW打印代理已启动：${url}`)
  }

  const result = await response.json().catch(() => ({})) as { message?: string; error?: string }
  if (!response.ok) {
    throw new Error(result.message || result.error || '本地打印代理发送打印任务失败')
  }
  return result
}

export async function printDispatchRawPrn(items: DispatchPrintPreviewItem[], options: NantianRawPrintOptions = {}) {
  const text = buildDispatchRawPrnText(items)
  const firstNo = items[0]?.dispatch_no || items[0]?.production_order_no || dayjs().format('YYYYMMDDHHmmss')
  await postToNantianPrintProxy('/print/raw', {
    printerName: options.printerName || window.localStorage.getItem('nantianPrinterName') || undefined,
    jobName: options.jobName || `派工单-${firstNo}`,
    text,
    encoding: NANTIAN_A5_LANDSCAPE_PROFILE.encoding
  }, options.proxyUrl)
}

export async function printDeliveryRawPrn(notes: DeliveryRawPrnNote[], options: NantianRawPrintOptions = {}) {
  const text = buildDeliveryRawPrnText(notes)
  const firstNo = notes[0]?.documentNo || dayjs().format('YYYYMMDDHHmmss')
  await postToNantianPrintProxy('/print/raw', {
    printerName: options.printerName || window.localStorage.getItem('nantianPrinterName') || undefined,
    jobName: options.jobName || `送货单-${firstNo}`,
    text,
    encoding: NANTIAN_A5_LANDSCAPE_PROFILE.encoding
  }, options.proxyUrl)
}

const A5_LANDSCAPE_WIDTH_MM = 210
const A5_LANDSCAPE_HEIGHT_MM = 148
const A5_LANDSCAPE_MEDIA = 'A5 landscape 210mm x 148mm'

type PdfOutputMode = 'open' | 'save'

type JsPdfDocument = {
  setProperties?: (properties: Record<string, string>) => void
  setDisplayMode?: (zoom: string, layout: string, pmode: string) => void
  viewerPreferences?: (preferences: Record<string, unknown>) => void
  output: (type: 'blob') => Blob
  save: (filename: string) => void
}

type Html2PdfWorker = {
  set(options: Record<string, unknown>): Html2PdfWorker
  from(element: HTMLElement): Html2PdfWorker
  toPdf(): Html2PdfWorker
  get(key: 'pdf'): Promise<JsPdfDocument>
}

export type A5LandscapePdfOptions = {
  innerHtml: string
  title: string
  filename: string
  styles: string
  rootClass: string
  output?: PdfOutputMode
}

function escapeHtml(value: string) {
  const escapeMap: Record<string, string> = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;'
  }
  return value.replace(/[&<>"']/g, char => escapeMap[char] || char)
}

function sanitizePdfFilename(filename: string) {
  const normalized = filename.trim() || `A5横向打印-${dayjs().format('YYYYMMDDHHmmss')}.pdf`
  return normalized.endsWith('.pdf') ? normalized : `${normalized}.pdf`
}

const a5LandscapePrintRules = `
  @page { size: A5 landscape; }
  @media print {
    @page { size: A5 landscape; }
    html, body {
      width: ${A5_LANDSCAPE_WIDTH_MM}mm;
      min-width: ${A5_LANDSCAPE_WIDTH_MM}mm;
      min-height: ${A5_LANDSCAPE_HEIGHT_MM}mm;
      margin: 0;
      padding: 0;
      background: #fff;
      -webkit-print-color-adjust: exact;
      print-color-adjust: exact;
    }
  }
`

function buildA5LandscapeHtml(options: Pick<A5LandscapePdfOptions, 'innerHtml' | 'title' | 'styles' | 'rootClass'>) {
  return `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${escapeHtml(options.title)}</title>
  <style>
${options.styles}
${a5LandscapePrintRules}
  </style>
</head>
<body>
  <div class="${options.rootClass}" data-pdf-media="${A5_LANDSCAPE_MEDIA}" data-printer-profile="南天24针型打印机-A5横向">${options.innerHtml}</div>
</body>
</html>`
}

function createA5LandscapePdfContainer(options: A5LandscapePdfOptions) {
  const host = document.createElement('div')
  host.style.position = 'fixed'
  host.style.left = '-10000px'
  host.style.top = '0'
  host.style.width = `${A5_LANDSCAPE_WIDTH_MM}mm`
  host.style.background = '#fff'
  host.style.pointerEvents = 'none'
  host.style.zIndex = '-1'
  host.style.overflow = 'visible'
  host.setAttribute('data-pdf-media', A5_LANDSCAPE_MEDIA)
  host.setAttribute('data-printer-profile', '南天24针型打印机-A5横向')

  const style = document.createElement('style')
  style.textContent = `${options.styles}${a5LandscapePrintRules}`
  const source = document.createElement('div')
  source.className = options.rootClass
  source.style.position = 'static'
  source.style.display = 'block'
  source.style.width = `${A5_LANDSCAPE_WIDTH_MM}mm`
  source.style.background = '#fff'
  source.innerHTML = options.innerHtml

  host.append(style, source)
  document.body.appendChild(host)
  return { host, source }
}

async function waitForA5LandscapeRenderReady(container: HTMLElement) {
  await new Promise<void>(resolve => window.requestAnimationFrame(() => resolve()))
  await new Promise<void>(resolve => window.requestAnimationFrame(() => resolve()))

  if (document.fonts?.ready) {
    await document.fonts.ready.catch(() => undefined)
  }

  const images = Array.from(container.querySelectorAll('img'))
  await Promise.all(images.map(img => {
    if (img.complete) return Promise.resolve()
    return new Promise<void>(resolve => {
      img.onload = () => resolve()
      img.onerror = () => resolve()
    })
  }))
}

export function printA5LandscapeHtml(options: Pick<A5LandscapePdfOptions, 'innerHtml' | 'title' | 'styles' | 'rootClass'>) {
  const innerHtml = options.innerHtml.trim()
  if (!innerHtml) {
    throw new Error('未找到打印内容，请重新打开预览后再打印')
  }

  const printWindow = window.open('', '_blank', 'width=1100,height=800')
  if (!printWindow) {
    throw new Error('浏览器拦截了打印窗口，请允许弹出窗口后重试')
  }

  printWindow.document.open()
  printWindow.document.write(buildA5LandscapeHtml({ ...options, innerHtml }))
  printWindow.document.close()

  return new Promise<void>(resolve => {
    const triggerPrint = () => {
      window.setTimeout(() => {
        printWindow.focus()
        printWindow.print()
        resolve()
      }, 300)
    }

    if (printWindow.document.readyState === 'complete') {
      triggerPrint()
    } else {
      printWindow.onload = triggerPrint
    }
  })
}

function applyA5LandscapePdfMetadata(pdf: JsPdfDocument, title: string) {
  pdf.setProperties?.({
    title,
    subject: `${A5_LANDSCAPE_MEDIA}; Nantian 24-pin printer PDF bridge`,
    keywords: 'A5 landscape,210mm x 148mm,南天24针型打印机,PDF中转打印,PickTrayByPDFSize',
    creator: 'ERP A5 landscape PDF print bridge'
  })
  pdf.viewerPreferences?.({
    PrintScaling: 'None',
    PickTrayByPDFSize: true,
    Duplex: 'Simplex'
  })
  pdf.setDisplayMode?.('fullwidth', 'single', 'UseNone')
}

function openPdfBlob(pdf: JsPdfDocument, filename: string) {
  const blobUrl = URL.createObjectURL(pdf.output('blob'))
  const pdfWindow = window.open(blobUrl, '_blank')
  if (!pdfWindow) {
    const link = document.createElement('a')
    link.href = blobUrl
    link.download = filename
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  }
  window.setTimeout(() => URL.revokeObjectURL(blobUrl), 60000)
}

export async function exportA5LandscapePdfFromHtml(options: A5LandscapePdfOptions) {
  const innerHtml = options.innerHtml.trim()
  if (!innerHtml) {
    throw new Error('未找到打印内容，请重新打开预览后再生成PDF')
  }

  const filename = sanitizePdfFilename(options.filename)
  const { host, source } = createA5LandscapePdfContainer({ ...options, innerHtml, filename })

  try {
    await waitForA5LandscapeRenderReady(source)
    const rect = source.getBoundingClientRect()
    const windowWidth = Math.ceil(Math.max(rect.width, source.scrollWidth))
    const windowHeight = Math.ceil(Math.max(rect.height, source.scrollHeight))
    if (rect.width <= 0 || rect.height <= 0 || source.scrollWidth <= 0 || source.scrollHeight <= 0) {
      throw new Error('PDF打印内容渲染尺寸异常，请重新打开预览后再生成PDF')
    }

    const pdfOptions = {
      margin: 0,
      filename,
      image: { type: 'jpeg', quality: 0.98 },
      pagebreak: {
        mode: ['css', 'legacy'],
        avoid: ['.nantian-prn-pdf-page']
      },
      html2canvas: {
        scale: 2,
        useCORS: true,
        backgroundColor: '#ffffff',
        windowWidth,
        windowHeight,
        scrollX: 0,
        scrollY: 0
      },
      jsPDF: {
        unit: 'mm',
        format: [A5_LANDSCAPE_WIDTH_MM, A5_LANDSCAPE_HEIGHT_MM],
        orientation: 'landscape'
      }
    } as Record<string, unknown>
    const worker = (html2pdf() as unknown as Html2PdfWorker)
      .set(pdfOptions)
      .from(source)
      .toPdf()

    const pdf = await worker.get('pdf')
    applyA5LandscapePdfMetadata(pdf, options.title)

    if ((options.output || 'save') === 'save') {
      pdf.save(filename)
      return
    }

    openPdfBlob(pdf, filename)
  } finally {
    host.remove()
  }
}

export async function openDispatchPrintWindow(innerHtml: string, title = '加工单打印') {
  await printA5LandscapeHtml({
    innerHtml,
    title,
    styles: dispatchPrintStyle,
    rootClass: 'dispatch-print-area'
  })
}
