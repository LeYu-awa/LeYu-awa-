import request from '@/utils/request'

export function customerPriceList(params?: any) {
  return request({
    url: '/api/customer_price',
    method: 'get',
    params
  })
}

export function customerPriceCreate(data: any) {
  return request({
    url: '/api/customer_price',
    method: 'post',
    data
  })
}

export function customerPriceImport(data: any) {
  return request({
    url: '/api/customer_price/import',
    method: 'post',
    data
  })
}

export function customerPriceSheetList(params?: any) {
  return request({
    url: '/api/customer_price/sheets',
    method: 'get',
    params
  })
}

export function customerPriceSheetCreate(data: any) {
  return request({
    url: '/api/customer_price/sheets',
    method: 'post',
    data
  })
}

export function customerPriceBatchUpdate(data: any) {
  return request({
    url: '/api/customer_price/batch',
    method: 'put',
    data
  })
}

export function customerPriceBatchDelete(data: any) {
  return request({
    url: '/api/customer_price/batch',
    method: 'delete',
    data
  })
}

export function customerPriceUpdate(id: number, data: any) {
  return request({
    url: `/api/customer_price/${id}`,
    method: 'put',
    data
  })
}

export function customerPriceDelete(id: number) {
  return request({
    url: `/api/customer_price/${id}`,
    method: 'delete'
  })
}
