import request from '@/utils/request'

export interface MaterialRecordPayload {
  date?: string
  inboundDate?: string
  inboundNo?: string
  refOrderNo?: string
  materialCode?: string
  supplierCode?: string
  manufacturer?: string
  materialName?: string
  materialCategory?: string
  materialType?: string
  materialType1?: string
  materialType2?: string
  productType?: string
  productName?: string
  spec?: string
  unit?: string
  location?: string
  sourceType?: string
  inboundQty?: number
  receivedQty?: number
  stockQty?: number
  minStock?: number
  outboundQty?: number
  returnQty?: number
  orderedQty?: number
  price?: number
  description?: string
  remark?: string
  operator?: string
  receiver?: string
  outboundPerson?: string
  returnOperator?: string
  outboundDate?: string
  returnDate?: string
}

export function materialInList(params?: { materialCode?: string; manufacturer?: string }) {
  return request({
    url: '/api/material/in',
    method: 'get',
    params
  })
}

export function materialInCreate(data: MaterialRecordPayload) {
  return request({
    url: '/api/material/in',
    method: 'post',
    data
  })
}

export function materialInUpdate(id: number, data: MaterialRecordPayload) {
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

export function materialOutList(params?: { materialName?: string; materialType?: string; spec?: string }) {
  return request({
    url: '/api/material/out',
    method: 'get',
    params
  })
}

export function materialUse(data: { recordId: number; outboundQty: number; receiver?: string; operator?: string; outboundDate?: string; outboundPerson?: string }) {
  return request({
    url: '/api/material/out/use',
    method: 'post',
    data
  })
}

export function materialReturn(data: { recordId: number; returnQty: number; returnOperator?: string; returnDate?: string }) {
  return request({
    url: '/api/material/out/return',
    method: 'post',
    data
  })
}

export function materialStockList() {
  return request({
    url: '/api/material/stock',
    method: 'get'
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
}) {
  return request({
    url: '/api/material/query',
    method: 'get',
    params
  })
}

export function materialAlarmList() {
  return request({
    url: '/api/material/alarm',
    method: 'get'
  })
}
