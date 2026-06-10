import request from '@/utils/request'

export function getDispatchOrders(params?: any) {
  return request({
    url: '/api/dispatch_orders',
    method: 'get',
    params
  })
}

export function printDispatchOrder(id: number | string, data?: any) {
  return request({
    url: `/api/dispatch_orders/${id}/print`,
    method: 'post',
    data
  })
}

export function submitDispatchRemainingAction(id: number | string, data: any) {
  return request({
    url: `/api/dispatch_orders/${id}/remaining_action`,
    method: 'post',
    data
  })
}

export function submitDispatchSettlement(id: number | string, data: any) {
  return request({
    url: `/api/dispatch_orders/${id}/settlement`,
    method: 'post',
    data
  })
}

export function getWorkshopWip(params?: any) {
  return request({
    url: '/api/workshop_wip',
    method: 'get',
    params
  })
}

export function getDispatchInbounds(params?: any) {
  return request({
    url: '/api/dispatch_inbounds',
    method: 'get',
    params
  })
}

export function confirmDispatchInbound(id: number | string, data: any) {
  return request({
    url: `/api/dispatch_inbounds/${id}/confirm`,
    method: 'post',
    data
  })
}

export function getWorkReportByDispatch(dispatchNo: string) {
  return request({
    url: `/api/work_reports/dispatch/${dispatchNo}`,
    method: 'get'
  })
}

export function getWorkReportList(params?: any) {
  return request({
    url: '/api/work_reports',
    method: 'get',
    params
  })
}

export function submitWorkReport(data: any) {
  return request({
    url: '/api/work_reports',
    method: 'post',
    data
  })
}

export function getProgressBoard(params?: any) {
  return request({
    url: '/api/production/progress-board',
    method: 'get',
    params
  })
}

export function getProductionMaterialReturnSummary(params?: any) {
  return request({
    url: '/api/material/out',
    method: 'get',
    params: {
      ...params,
      outboundType: 'production'
    }
  })
}
