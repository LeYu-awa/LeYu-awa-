import request from '@/utils/request'

export function getCustomerList(params?: any) {
  return request({
    url: '/api/customer',
    method: 'get',
    params
  })
}

export function createCustomer(data: any) {
  return request({
    url: '/api/customer',
    method: 'post',
    data
  })
}

export function updateCustomer(id: number, data: any) {
  return request({
    url: `/api/customer/${id}`,
    method: 'put',
    data
  })
}

export function deleteCustomer(id: number) {
  return request({
    url: `/api/customer/${id}`,
    method: 'delete'
  })
}
