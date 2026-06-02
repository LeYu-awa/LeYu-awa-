import request from '@/utils/request'

export function stockOutReference(workOrderNo: string) {
  return request({
    url: '/api/stock/out/reference',
    method: 'get',
    params: { work_order_no: workOrderNo }
  })
}

export function stockOutCreate(data: any) {
  return request({
    url: '/api/stock/out',
    method: 'post',
    data
  })
}

export function productStockInList(params?: any) {
  return request({
    url: '/api/product_stock_in/query',
    method: 'get',
    params
  })
}

export function productStockInCreate(data: any) {
  return request({
    url: '/api/product_stock_in',
    method: 'post',
    data
  })
}

export function productStockInBatchCreate(data: any) {
  return request({
    url: '/api/product_stock_in/batch',
    method: 'post',
    data
  })
}

export function productStockInUpdate(id: number, data: any) {
  return request({
    url: `/api/product_stock_in/${id}`,
    method: 'put',
    data
  })
}

export function productStockInDelete(id: number) {
  return request({
    url: `/api/product_stock_in/${id}`,
    method: 'delete'
  })
}

export function productStockOutCreate(data: any) {
  return request({
    url: '/api/product_stock_out',
    method: 'post',
    data
  })
}

export function productStockOutList(params?: any) {
  return request({
    url: '/api/product_stock_out/query',
    method: 'get',
    params
  })
}

export function productStockOutReturns(stockOutId: number) {
  return request({
    url: `/api/product_stock_out/stock_out_id/${stockOutId}/returns`,
    method: 'get'
  })
}

export function productStockReturnCreate(data: any) {
  return request({
    url: '/api/product_stock_out/return',
    method: 'post',
    data
  })
}

export function productAvailableStock(params?: any) {
  return request({
    url: '/api/product_stock_out/available_stock',
    method: 'get',
    params
  })
}

export function productStockReport(params?: any) {
  return request({
    url: '/api/product_stock_out/stock_report',
    method: 'get',
    params
  })
}

