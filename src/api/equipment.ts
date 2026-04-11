import request from '@/utils/request'

export function getEquipmentList(params?: any) {
  return request({
    url: '/api/equipment',
    method: 'get',
    params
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
