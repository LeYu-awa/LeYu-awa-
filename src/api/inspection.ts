import request from '@/utils/request'

export interface InspectionPayload {
  dispatchNo: string
  orderNo: string
  productName: string
  specification: string
  dispatchQuantity: number
  teamName: string
  operatorName: string
  result: string
  qualifiedQty: number
  unqualifiedQty: number
  processParams?: string
  defectReasons?: string
  remark: string
  inspectionDate?: string
}

export function inspectionDispatch(dispatchNo: string) {
  return request({
    url: `/api/inspection/dispatch/${dispatchNo}`,
    method: 'get'
  })
}

export function inspectionCreate(data: InspectionPayload) {
  return request({
    url: '/api/inspection',
    method: 'post',
    data
  })
}

export function inspectionList(params?: { dispatchNo?: string; orderNo?: string }) {
  return request({
    url: '/api/inspection',
    method: 'get',
    params
  })
}

export function inspectionDispatchList(params?: { keyword?: string; page?: number; page_size?: number }) {
  return request({
    url: '/api/inspection/dispatches',
    method: 'get',
    params
  })
}

export function getDefectReasons() {
  return request({
    url: '/api/inspection/defect_reasons',
    method: 'get'
  })
}
