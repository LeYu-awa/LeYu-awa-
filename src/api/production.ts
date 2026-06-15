import request from '@/utils/request'

export function workOrderOptions() {
  return request({
    url: '/api/work_order/options',
    method: 'get'
  })
}

export function dispatchReference() {
  return request({
    url: '/api/dispatch/reference',
    method: 'get'
  })
}

export function dispatchCreate(data: any) {
  return request({
    url: '/api/dispatch',
    method: 'post',
    data
  })
}

export function teamList() {
  return request({
    url: '/api/team',
    method: 'get'
  })
}

export function teamMembers(teamId: number) {
  return request({
    url: `/api/team/${teamId}/members`,
    method: 'get'
  })
}

export function pendingShipment(date?: string) {
  return request({
    url: '/api/production/pending_shipment',
    method: 'get',
    params: { date }
  })
}

export function markShipment(data: { productionOrderNo: string }) {
  return request({
    url: '/api/production/pending_shipment/ship',
    method: 'post',
    data
  })
}

export function productionDashboardQuery(params: {
  salesStartDate?: string
  salesEndDate?: string
  purchaseOrderNo?: string
  productSpec?: string
  pendingQty?: string
  prodStartDate?: string
  prodEndDate?: string
  process?: string
  processTypes?: string
}) {
  return request({
    url: '/api/production/query/dashboard',
    method: 'get',
    params
  })
}

export function productionOrderList(params?: any) {
  return request({
    url: '/api/production_order',
    method: 'get',
    params
  })
}

export function scheduleDetailList(params?: any) {
  return request({
    url: '/api/production_order/schedule_detail',
    method: 'get',
    params
  })
}

export function productionOrderCreate(data: any) {
  return request({
    url: '/api/production_order',
    method: 'post',
    data
  })
}

export function productionOrderUpdate(id: number, data: any) {
  return request({
    url: `/api/production_order/${id}`,
    method: 'put',
    data
  })
}

export function productionOrderDetail(id: number) {
  return request({
    url: `/api/production_order/${id}`,
    method: 'get'
  })
}

export function forceCompleteProductionOrder(id: number) {
  return request({
    url: `/api/production_order/${id}/force_complete`,
    method: 'post'
  })
}

export function productionOrderTrace(id: number) {
  return request({
    url: `/api/production_order/${id}/trace`,
    method: 'get'
  })
}

export function productionPlanDateUpdate(id: number, productionPlanDate: string) {
  return request({
    url: `/api/production_order/${id}/production_plan_date`,
    method: 'put',
    data: { production_plan_date: productionPlanDate }
  })
}

export function productionOrderDelete(id: number) {
  return request({
    url: `/api/production_order/${id}`,
    method: 'delete'
  })
}

export function productionOrderQuery(params?: any) {
  return request({
    url: '/api/production_order/query',
    method: 'get',
    params
  })
}

export function productionOrderUncompleted() {
  return request({
    url: '/api/production_order/uncompleted',
    method: 'get'
  })
}

export function getDispatchPlan(params?: any) {
  return request({
    url: '/api/production/dispatch-plan',
    method: 'get',
    params
  })
}
