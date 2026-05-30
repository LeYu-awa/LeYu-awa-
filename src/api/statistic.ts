import request from '@/utils/request'

export function homeOverview() {
  return request({
    url: '/api/statistic/home/overview',
    method: 'get'
  })
}

export function inventoryBusinessReport(params?: {
  start_date?: string
  end_date?: string
  customer_code?: string
  product_keyword?: string
  material_keyword?: string
  production_order_no?: string
}) {
  return request({
    url: '/api/statistic/inventory_business_report',
    method: 'get',
    params
  })
}

export function productionOrderCostReport(params: {
  production_order_no: string
}) {
  return request({
    url: '/api/statistic/production_order_cost_report',
    method: 'get',
    params
  })
}
