import request from '@/utils/request'

export function workOrderOptions() {
  return request({
    url: '/api/work_order/options',
    method: 'get'
  })
}

export function dispatchReference() {
  return request({
    url: '/api/dispatch/reference',
    method: 'get'
  })
}

export function dispatchCreate(data: any) {
  return request({
    url: '/api/dispatch',
    method: 'post',
    data
  })
}

export function teamList() {
  return request({
    url: '/api/team',
    method: 'get'
  })
}

export function teamMembers(teamId: number) {
  return request({
    url: `/api/team/${teamId}/members`,
    method: 'get'
  })
}

