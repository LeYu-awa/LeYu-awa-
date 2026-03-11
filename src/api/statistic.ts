import request from '@/utils/request'

export function homeOverview() {
  return request({
    url: '/api/statistic/home/overview',
    method: 'get'
  })
}
