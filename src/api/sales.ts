import request from '@/utils/request'

export function getSalesStatement(params?: {
  customerName?: string
  startDate?: string
  endDate?: string
}) {
  return request({
    url: '/api/sales/statement',
    method: 'get',
    params
  })
}

export function summarySalesStatement(data: {
  customerName: string
  startDate: string
  endDate: string
}) {
  return request({
    url: '/api/sales/statement/summary',
    method: 'post',
    data
  })
}
