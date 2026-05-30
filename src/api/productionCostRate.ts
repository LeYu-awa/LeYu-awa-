import request from '@/utils/request'

export function getProductionCostRateList(params?: {
  product_type?: string
}) {
  return request({
    url: '/api/production_cost_rate',
    method: 'get',
    params
  })
}

export function createProductionCostRate(data: any) {
  return request({
    url: '/api/production_cost_rate',
    method: 'post',
    data
  })
}

export function updateProductionCostRate(id: number, data: any) {
  return request({
    url: `/api/production_cost_rate/${id}`,
    method: 'put',
    data
  })
}

export function deleteProductionCostRate(id: number) {
  return request({
    url: `/api/production_cost_rate/${id}`,
    method: 'delete'
  })
}
