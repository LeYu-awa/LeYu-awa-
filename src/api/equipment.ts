import request from '@/utils/request'

export type EquipmentQueryParams = {
  name?: string
  category?: string
  status?: string | string[]
}

function normalizeParams(params?: EquipmentQueryParams) {
  if (!params) {
    return params
  }
  return {
    ...params,
    status: Array.isArray(params.status) ? params.status.join(',') : params.status
  }
}

export function getEquipmentList(params?: EquipmentQueryParams) {
  return request({
    url: '/api/equipment',
    method: 'get',
    params: normalizeParams(params)
  })
}

export function createEquipment(data: any) {
  return request({
    url: '/api/equipment',
    method: 'post',
    data
  })
}

export function updateEquipment(id: number, data: any) {
  return request({
    url: `/api/equipment/${id}`,
    method: 'put',
    data
  })
}

export function deleteEquipment(id: number) {
  return request({
    url: `/api/equipment/${id}`,
    method: 'delete'
  })
}
