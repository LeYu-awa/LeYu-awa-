import request from '@/utils/request'

export function getPurchaseRequestList(params?: any) {
  return request({
    url: '/api/purchase_request',
    method: 'get',
    params
  })
}

export function getPurchaseRequestDetail(id: number) {
  return request({
    url: `/api/purchase_request/${id}`,
    method: 'get'
  })
}

export function createPurchaseRequest(data: any) {
  return request({
    url: '/api/purchase_request',
    method: 'post',
    data
  })
}

export function updatePurchaseRequest(id: number, data: any) {
  return request({
    url: `/api/purchase_request/${id}`,
    method: 'put',
    data
  })
}

export function deletePurchaseRequest(id: number) {
  return request({
    url: `/api/purchase_request/${id}`,
    method: 'delete'
  })
}

export function approvePurchaseRequest(id: number, data?: any) {
  return request({
    url: `/api/purchase_request/${id}/approve`,
    method: 'post',
    data
  })
}

export function rejectPurchaseRequest(id: number, data?: any) {
  return request({
    url: `/api/purchase_request/${id}/reject`,
    method: 'post',
    data
  })
}
