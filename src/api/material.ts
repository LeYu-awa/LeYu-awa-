import request from '@/utils/request'

export interface MaterialInboundPayload {
  inboundNo?: string
  lineNo?: number
  inboundType?: string
  inboundDate?: string
  inboundBy?: string
  supplierId?: number
  supplierCode?: string
  supplierName?: string
  manufacturer?: string
  materialId?: number
  materialCode?: string
  materialCategory?: string
  productType?: string
  materialName?: string
  specification?: string
  spec?: string
  unit?: string
  receivedQty?: number
  inboundQty?: number
  unitPrice?: number
  price?: number
  amount?: number
  warehouseLocation?: string
  location?: string
  returnQty?: number
  returnDate?: string
  description?: string
  remark?: string
  minStock?: number
  operator?: string
  sourceType?: string
}

export interface MaterialUsePayload {
  recordId?: number
  taskId?: number
  materialId?: number
  materialCode?: string
  sourceInboundId?: number
  outboundNo?: string
  lineNo?: number
  outboundType?: string
  productionOrderNo?: string
  outboundQty: number
  receiverName?: string
  receiver?: string
  receiverDepartment?: string
  outboundBy?: string
  operator?: string
  outboundPerson?: string
  outboundDate?: string
  remark?: string
}

export interface MaterialReturnPayload {
  recordId?: number
  outboundId?: number
  returnQty: number
  lineSideQty?: number
  returnBy?: string
  returnOperator?: string
  returnDate?: string
  remark?: string
}

export function materialInList(params?: any) {
  return request({
    url: '/api/material/in',
    method: 'get',
    params
  })
}

export function materialInCreate(data: MaterialInboundPayload) {
  return request({
    url: '/api/material/in',
    method: 'post',
    data
  })
}

export function materialInUpdate(id: number, data: MaterialInboundPayload) {
  return request({
    url: `/api/material/in/${id}`,
    method: 'put',
    data
  })
}

export function materialInDelete(id: number) {
  return request({
    url: `/api/material/in/${id}`,
    method: 'delete'
  })
}

export function materialOutList(params?: any) {
  return request({
    url: '/api/material/out',
    method: 'get',
    params
  })
}

export function materialOutReturnList(outboundId: number) {
  return request({
    url: `/api/material/out/${outboundId}/returns`,
    method: 'get'
  })
}

export function materialUse(data: MaterialUsePayload) {
  return request({
    url: '/api/material/out/use',
    method: 'post',
    data
  })
}

export function materialReturn(data: MaterialReturnPayload) {
  return request({
    url: '/api/material/out/return',
    method: 'post',
    data
  })
}

export function materialStockList(params?: any) {
  return request({
    url: '/api/material/stock',
    method: 'get',
    params
  })
}

export function materialStockUpdate(id: number, data: { minStock: number }) {
  return request({
    url: `/api/material/stock/${id}`,
    method: 'put',
    data
  })
}

export function materialStockDelete(id: number) {
  return request({
    url: `/api/material/stock/${id}`,
    method: 'delete'
  })
}

export function materialQueryList(params?: {
  manufacturer?: string
  materialCode?: string
  materialName?: string
  spec?: string
  queryItem?: string
  startDate?: string
  endDate?: string
  queryMode?: string
}) {
  return request({
    url: '/api/material/query',
    method: 'get',
    params
  })
}

export function materialAlarmList(params?: any) {
  return request({
    url: '/api/material/alarm',
    method: 'get',
    params
  })
}
