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
