import dayjs from 'dayjs'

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
    margin-top: 10mm;
    margin-left: 8mm;
    margin-bottom: 8mm;
    margin-right: 8mm;
  }

  body {
    margin: 0;
    padding: 0;
    color: #111;
    font-family: SimSun, 'Microsoft YaHei', sans-serif;
    background: #fff;
  }

  .dispatch-print-area {
    width: 100%;
    background: #fff;
  }

  /* 重点修改：去掉了 min-height: 210mm，让表格自动撑开 */
  .dispatch-delivery-note {
    width: 100%;
    margin: 0;
    padding: 0;
    color: #111;
    box-sizing: border-box;
    page-break-after: always;
    background: #fff;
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

  .processing-order-table .empty-cell {
    color: transparent;
  }

  .processing-order-table .remark-cell {
    text-align: left;
    padding-left: 2mm;
  }

  .processing-order-table .mini-header {
    height: 5.5mm;
    font-size: 9pt;
  }

  .processing-order-table .filled-cell {
    color: #111;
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

type LodopPrinter = {
  PRINT_INIT(taskName: string): void
  SET_PRINT_PAGESIZE(orient: number, width: number, height: number, pageName: string): void
  ADD_PRINT_HTM(top: number | string, left: number | string, width: number | string, height: number | string, html: string): void
  PRINT(): void
}

type DispatchPrintGlobal = typeof window & {
  LODOP?: unknown
  CLODOP?: unknown
  getLodop?: () => unknown
}

const A5_LANDSCAPE_ORIENTATION = 2
const A5_PAPER_NAME = 'A5'
const C_LODOP_LOAD_TIMEOUT_MS = 800

let cLodopLoadPromise: Promise<LodopPrinter | null> | null = null
let cLodopUnavailableChecked = false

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

function buildDispatchPrintHtml(innerHtml: string, title: string) {
  return `<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${escapeHtml(title)}</title>
  <style>${dispatchPrintStyle}</style>
</head>
<body>
  <div class="dispatch-print-area">${innerHtml}</div>
</body>
</html>`
}

function isValidLodopPrinter(value: unknown): value is LodopPrinter {
  const candidate = value as Partial<LodopPrinter> | null
  return !!candidate &&
    typeof candidate.PRINT_INIT === 'function' &&
    typeof candidate.SET_PRINT_PAGESIZE === 'function' &&
    typeof candidate.ADD_PRINT_HTM === 'function' &&
    typeof candidate.PRINT === 'function'
}

function getLodopInstance() {
  if (typeof window === 'undefined') return null

  const printGlobal = window as DispatchPrintGlobal
  if (typeof printGlobal.getLodop === 'function') {
    try {
      const lodop = printGlobal.getLodop()
      if (isValidLodopPrinter(lodop)) return lodop
    } catch { /* C-Lodop 未安装或未启动时回退浏览器打印 */ }
  }

  if (isValidLodopPrinter(printGlobal.LODOP)) return printGlobal.LODOP
  if (isValidLodopPrinter(printGlobal.CLODOP)) return printGlobal.CLODOP
  return null
}

function getCLodopScriptUrls() {
  if (typeof window === 'undefined') return []
  if (window.location.protocol === 'https:') {
    return ['https://localhost.lodop.net:8443/CLodopfuncs.js']
  }
  return [
    'http://localhost:8000/CLodopfuncs.js',
    'http://127.0.0.1:8000/CLodopfuncs.js',
    'http://localhost:18000/CLodopfuncs.js',
    'http://127.0.0.1:18000/CLodopfuncs.js'
  ]
}

function loadCLodopScript(url: string) {
  return new Promise<boolean>(resolve => {
    if (typeof document === 'undefined' || typeof window === 'undefined') {
      resolve(false)
      return
    }

    const script = document.createElement('script')
    let settled = false
    const finish = (loaded: boolean) => {
      if (settled) return
      settled = true
      window.clearTimeout(timer)
      script.onload = null
      script.onerror = null
      if (!loaded && script.parentNode) {
        script.parentNode.removeChild(script)
      }
      resolve(loaded)
    }
    const timer = window.setTimeout(() => finish(false), C_LODOP_LOAD_TIMEOUT_MS)

    script.async = true
    script.src = url
    script.onload = () => finish(true)
    script.onerror = () => finish(false)
    document.head.appendChild(script)
  })
}

async function ensureLodopInstance() {
  const existed = getLodopInstance()
  if (existed) return existed
  if (cLodopUnavailableChecked) return null
  if (cLodopLoadPromise) return cLodopLoadPromise

  cLodopLoadPromise = (async () => {
    for (const url of getCLodopScriptUrls()) {
      const loaded = await loadCLodopScript(url)
      if (!loaded) continue
      const lodop = getLodopInstance()
      if (lodop) return lodop
    }
    cLodopUnavailableChecked = true
    return null
  })()

  return cLodopLoadPromise
}

async function tryPrintWithCLodop(innerHtml: string, title: string) {
  const lodop = await ensureLodopInstance()
  if (!lodop) return false

  try {
    lodop.PRINT_INIT(title)
    lodop.SET_PRINT_PAGESIZE(A5_LANDSCAPE_ORIENTATION, 0, 0, A5_PAPER_NAME)
    lodop.ADD_PRINT_HTM(0, 0, '100%', '100%', buildDispatchPrintHtml(innerHtml, title))
    lodop.PRINT()
    return true
  } catch (error) {
    console.warn('C-Lodop 打印失败，已回退浏览器打印', error)
    return false
  }
}

function openBrowserDispatchPrintWindow(innerHtml: string, title: string) {
  const printWindow = window.open('', '_blank', 'width=1100,height=800')
  if (!printWindow) {
    throw new Error('浏览器拦截了打印窗口，请允许弹出窗口后重试')
  }

  printWindow.document.open()
  printWindow.document.write(buildDispatchPrintHtml(innerHtml, title))
  printWindow.document.close()
  printWindow.focus()

  return new Promise<void>(resolve => {
    window.setTimeout(() => {
      printWindow.print()
      resolve()
    }, 300)
  })
}

export async function openDispatchPrintWindow(innerHtml: string, title = '加工单打印') {
  if (!innerHtml.trim()) {
    throw new Error('未找到加工单内容，请重新打开预览后再打印')
  }

  const printedByCLodop = await tryPrintWithCLodop(innerHtml, title)
  if (printedByCLodop) return

  await openBrowserDispatchPrintWindow(innerHtml, title)
}
