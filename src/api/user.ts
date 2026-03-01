import request from '@/utils/request'

// SetPassword
export function setPassword(data: any) {
  return request({
    url: '/user/set_password/',
    method: 'post',
    data
  })
}
