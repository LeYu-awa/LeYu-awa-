import request from '@/utils/request'

export function getSupplierList(params?: any) {
  return request({
    url: '/api/supplier',
    method: 'get',
    params
  })
}

export function createSupplier(data: any) {
  return request({
    url: '/api/supplier',
    method: 'post',
    data
  })
}

export function updateSupplier(id: number, data: any) {
  return request({
    url: `/api/supplier/${id}`,
    method: 'put',
    data
  })
}

export function deleteSupplier(id: number) {
  return request({
    url: `/api/supplier/${id}`,
    method: 'delete'
  })
}
