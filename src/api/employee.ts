import request from '@/utils/request'

export function getEmployeeList(params?: any) {
  return request({
    url: '/api/employee',
    method: 'get',
    params
  })
}
