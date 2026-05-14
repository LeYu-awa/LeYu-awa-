import request from '@/utils/request'

export function salesTrendList(params: any) {
  return request({
    url: '/api/statistic/sales_trend',
    method: 'get',
    params
  })
}

export function salesTopTenList(params: any) {
  return request({
    url: '/api/statistic/sales_top_ten',
    method: 'get',
    params
  })
}

export function getSystemDict(type: string) {
  return request({
    url: `/api/system_dict/${type}`,
    method: 'get'
  })
}
