import request from '@/utils/request'

export function salesStatementList(params: { customerName?: string; startDate?: string; endDate?: string }) {
  return request({
    url: '/api/sales/statement',
    method: 'get',
    params
  })
}
