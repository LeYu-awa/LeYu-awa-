import request from '@/utils/request'

export function getTeamList(params?: any) {
  return request({
    url: '/api/team',
    method: 'get',
    params
  })
}

export function getTeamMembers(teamId: number, params?: any) {
  return request({
    url: `/api/team/${teamId}/members`,
    method: 'get',
    params
  })
}

export function createTeam(data: any) {
  return request({
    url: '/api/team',
    method: 'post',
    data
  })
}

export function createEmployee(data: any) {
  return request({
    url: '/api/employee',
    method: 'post',
    data
  })
}

export function batchCreateEmployee(data: any) {
  return request({
    url: '/api/employee/batch',
    method: 'post',
    data
  })
}

export function deleteEmployee(id: number) {
  return request({
    url: `/api/employee/${id}`,
    method: 'delete'
  })
}

export function deleteTeam(id: number) {
  return request({
    url: `/api/team/${id}`,
    method: 'delete'
  })
}
