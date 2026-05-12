import request from '@/utils/request'

export function processList(params: any) {
  return request({
    url: '/api/process',
    method: 'get',
    params
  })
}

export function processDetail(id: number) {
  return request({
    url: `/api/process/${id}`,
    method: 'get'
  })
}

export function processDetailByCode(processCode: string) {
  return request({
    url: `/api/process/code/${encodeURIComponent(processCode.trim())}`,
    method: 'get'
  })
}

export function processCreate(data: any) {
  return request({
    url: '/api/process',
    method: 'post',
    data
  })
}

export function processUpdate(id: number, data: any) {
  return request({
    url: `/api/process/${id}`,
    method: 'put',
    data
  })
}

export function processDelete(id: number) {
  return request({
    url: `/api/process/${id}`,
    method: 'delete'
  })
}
