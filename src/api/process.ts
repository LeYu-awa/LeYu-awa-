import request from '@/utils/request'

export function processList(params: any) {
  return request({
    url: '/process',
    method: 'get',
    params
  })
}

export function processDetail(id: number) {
  return request({
    url: `/process/${id}`,
    method: 'get'
  })
}

export function processCreate(data: any) {
  return request({
    url: '/process',
    method: 'post',
    data
  })
}

export function processUpdate(id: number, data: any) {
  return request({
    url: `/process/${id}`,
    method: 'put',
    data
  })
}

export function processDelete(id: number) {
  return request({
    url: `/process/${id}`,
    method: 'delete'
  })
}
