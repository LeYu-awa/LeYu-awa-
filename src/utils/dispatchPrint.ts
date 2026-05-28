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
  thickness?: string
  tolerance?: string
  printed_at?: string
  inbound_qty?: number
  good_qty?: number
  target_qty?: number
  customer_name?: string
  customer_contract_no?: string
  customer_material_code?: string
  delivery_date?: string
  unit?: string
  remark?: string
  customerName?: string
  deliveryDate?: string
}

export const dispatchPrintStyle = `
  @page { size: A5 landscape; margin: 0; }
  body { margin: 0; color: #111; font-family: SimSun, 'Microsoft YaHei', sans-serif; background: #fff; }
  .dispatch-print-area { background: #fff; }
  .dispatch-delivery-note { width: 210mm; height: 148mm; margin: 0 auto; padding: 6mm 10mm 4mm; color: #111; box-sizing: border-box; page-break-after: always; background: #fff; overflow: hidden; }
  .dispatch-delivery-header { text-align: center; margin-bottom: 3mm; }
  .dispatch-delivery-header h1 { margin: 0 0 1mm; font-size: 21px; line-height: 1.15; font-weight: 700; letter-spacing: 2px; }
  .dispatch-delivery-header h2 { margin: 0; font-size: 18px; line-height: 1.15; font-weight: 500; letter-spacing: 8px; }
  .dispatch-basic-info { display: grid; grid-template-columns: 1fr 1fr; gap: 1mm 6mm; margin-bottom: 2mm; font-size: 12px; line-height: 1.35; }
  .dispatch-detail-table, .dispatch-work-table { width: 100%; border-collapse: collapse; table-layout: fixed; color: #111; font-size: 12px; text-align: center; }
  .dispatch-detail-table th, .dispatch-detail-table td, .dispatch-work-table th, .dispatch-work-table td { height: 6.3mm; padding: 0.6mm 1.5mm; border: 1px solid #333; box-sizing: border-box; word-break: break-all; vertical-align: middle; }
  .dispatch-detail-table th { width: 24mm; background: #f7f7f7; font-weight: 700; }
  .dispatch-detail-table td { width: 66mm; }
  .dispatch-work-table-title { margin: 2mm 0 1mm; font-size: 12px; font-weight: 700; }
  .dispatch-work-table th { font-weight: 700; background: #f7f7f7; }
  .dispatch-work-table th:nth-child(1), .dispatch-work-table td:nth-child(1) { width: 9mm; }
  .dispatch-work-table th:nth-child(2), .dispatch-work-table td:nth-child(2), .dispatch-work-table th:nth-child(3), .dispatch-work-table td:nth-child(3) { width: 27mm; }
  .dispatch-work-table th:nth-child(4), .dispatch-work-table td:nth-child(4), .dispatch-work-table th:nth-child(5), .dispatch-work-table td:nth-child(5), .dispatch-work-table th:nth-child(6), .dispatch-work-table td:nth-child(6) { width: 18mm; }
  .dispatch-work-table th:nth-child(7), .dispatch-work-table td:nth-child(7) { width: 24mm; }
  .dispatch-delivery-signature { display: grid; grid-template-columns: 1fr 1fr; padding: 2mm 18mm 0; font-size: 13px; }
  .dispatch-delivery-signature div:last-child { text-align: center; }
`

export function formatDispatchDate(dateStr?: string) {
  if (!dateStr) return '-'
  return dayjs(dateStr).format('YYYY-MM-DD HH:mm')
}

export function getDispatchReceiverName(item: DispatchPrintPreviewItem) {
  return item.customer_name || item.customerName || ''
}

export function getDispatchDeliveryDate(item: DispatchPrintPreviewItem) {
  const value = item.delivery_date || item.deliveryDate
  return value ? dayjs(value).format('YYYY年MM月DD日') : ''
}

export function getDispatchRemark(item: DispatchPrintPreviewItem) {
  return item.remark || ''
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

export async function openDispatchPrintWindow(innerHtml: string, title = '派工单打印') {
  if (!innerHtml.trim()) {
    throw new Error('未找到派工单内容，请重新打开预览后再打印')
  }

  const printWindow = window.open('', '_blank', 'width=1100,height=800')
  if (!printWindow) {
    throw new Error('浏览器拦截了打印窗口，请允许弹出窗口后重试')
  }

  printWindow.document.open()
  printWindow.document.write(`<!doctype html>
<html>
<head>
  <meta charset="utf-8" />
  <title>${title}</title>
  <style>${dispatchPrintStyle}</style>
</head>
<body>
  <div class="dispatch-print-area">${innerHtml}</div>
</body>
</html>`)
  printWindow.document.close()
  printWindow.focus()

  await new Promise(resolve => window.setTimeout(resolve, 300))
  printWindow.print()
}
