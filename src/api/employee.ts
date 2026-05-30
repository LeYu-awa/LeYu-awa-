import request from '@/utils/request'

export function getEmployeeList(params?: any) {
  return request({
    url: '/api/employee',
    method: 'get',
    params: {
      ...(params || {}),
      _t: Date.now()
    },
    headers: {
      'Cache-Control': 'no-cache'
    }
  })
}
