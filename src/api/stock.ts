import request from '@/utils/request'

export function stockOutReference(workOrderNo: string) {
  return request({
    url: '/api/stock/out/reference',
    method: 'get',
    params: { work_order_no: workOrderNo }
  })
}

export function stockOutCreate(data: any) {
  return request({
    url: '/api/stock/out',
    method: 'post',
    data
  })
}

