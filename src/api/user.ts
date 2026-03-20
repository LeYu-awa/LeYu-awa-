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

export function getUserList(params?: any) {
  return request({
    url: '/api/user',
    method: 'get',
    params
  })
}
