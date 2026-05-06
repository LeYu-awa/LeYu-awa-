import request from '@/utils/request'

// 登录
export function login(data: any) {
  return request({
    url: '/api/login',
    method: 'post',
    data
  })
}

// SetPassword
export function setPassword(data: any) {
  return request({
    url: '/api/user/set_password',
    method: 'post',
    data
  })
}

export function register(data: any) {
  return request({
    url: '/api/register',
    method: 'post',
    data
  })
}

export function getPublicTeamList(params?: any) {
  return request({
    url: '/api/public/team',
    method: 'get',
    params
  })
}

export function getUserList(params?: any) {
  return request({
    url: '/api/user',
    method: 'get',
    params
  })
}

export function createUser(data: any) {
  return request({
    url: '/api/user',
    method: 'post',
    data
  })
}

export function updateUser(id: number | string, data: any) {
  return request({
    url: `/api/user/${id}`,
    method: 'put',
    data
  })
}

export function deleteUser(id: number | string) {
  return request({
    url: `/api/user/${id}`,
    method: 'delete'
  })
}

export function getRoleList() {
  return request({
    url: '/api/role',
    method: 'get'
  })
}

export function createRole(data: any) {
  return request({
    url: '/api/role',
    method: 'post',
    data
  })
}

export function updateRole(id: number | string, data: any) {
  return request({
    url: `/api/role/${id}`,
    method: 'put',
    data
  })
}

export function deleteRole(id: number | string) {
  return request({
    url: `/api/role/${id}`,
    method: 'delete'
  })
}

export function getPermissionList() {
  return request({
    url: '/api/permission',
    method: 'get'
  })
}

export function setRolePermissions(roleId: number | string, permissionIds: number[]) {
  return request({
    url: `/api/role/${roleId}/permissions`,
    method: 'post',
    data: {
      permission_ids: permissionIds
    }
  })
}
