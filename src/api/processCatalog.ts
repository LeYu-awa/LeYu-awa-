import request from '@/utils/request'

export function processCatalogList() {
  return request({
    url: '/api/process_catalog',
    method: 'get'
  })
}

export function processCatalogCreate(data: { process_code: string; remark?: string }) {
  return request({
    url: '/api/process_catalog',
    method: 'post',
    data
  })
}

export function processCatalogUpdate(id: number, data: { process_code: string; remark?: string }) {
  return request({
    url: `/api/process_catalog/${id}`,
    method: 'put',
    data
  })
}

export function processCatalogDelete(id: number) {
  return request({
    url: `/api/process_catalog/${id}`,
    method: 'delete'
  })
}

