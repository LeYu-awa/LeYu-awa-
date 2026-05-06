import request from '@/utils/request'

export function getProductList(params?: any) {
  return request({
    url: '/api/product',
    method: 'get',
    params
  })
}

export function getProductOptions(params?: any) {
  return request({
    url: '/api/product/options',
    method: 'get',
    params
  })
}

export function createProduct(data: any) {
  return request({
    url: '/api/product',
    method: 'post',
    data
  })
}

export function updateProduct(id: number, data: any) {
  return request({
    url: `/api/product/${id}`,
    method: 'put',
    data
  })
}

export function deleteProduct(id: number) {
  return request({
    url: `/api/product/${id}`,
    method: 'delete'
  })
}
