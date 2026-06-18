import request from '@/utils/request'

export function wipOverview(params?: any) {
  return request({
    url: '/api/wip/overview',
    method: 'get',
    params
  })
}

export function wipDashboard(params?: any) {
  return request({
    url: '/api/wip/dashboard',
    method: 'get',
    params
  })
}

export function wipLocationStocks(params?: any) {
  return request({
    url: '/api/wip/location-stocks',
    method: 'get',
    params
  })
}

export function wipOrderBoard(params?: any) {
  return request({
    url: '/api/wip/order-board',
    method: 'get',
    params
  })
}

export function wipInboundList(params?: any) {
  return request({
    url: '/api/wip/in',
    method: 'get',
    params
  })
}

export function wipInboundCreate(data: any) {
  return request({
    url: '/api/wip/in',
    method: 'post',
    data
  })
}

export function wipOutboundList(params?: any) {
  return request({
    url: '/api/wip/out',
    method: 'get',
    params
  })
}

export function wipOutboundCreate(data: any) {
  return request({
    url: '/api/wip/out',
    method: 'post',
    data
  })
}

export function wipBoard(params?: any) {
  return request({
    url: '/api/wip/board',
    method: 'get',
    params
  })
}

export function wipStocktakeList(params?: any) {
  return request({
    url: '/api/wip/stocktake',
    method: 'get',
    params
  })
}

export function wipStocktakeCreate(data: any) {
  return request({
    url: '/api/wip/stocktake',
    method: 'post',
    data
  })
}

export function wipTraceList(batchNo: string) {
  return request({
    url: '/api/wip/trace',
    method: 'get',
    params: { batchNo }
  })
}

/** 分页查询结果类型 */
export interface PaginatedResult<T = any> {
  data: T[]
  total: number
}

/** 统一解析分页响应 { data, total } */
export function extractPaginated<T = any>(res: any): PaginatedResult<T> {
  return {
    data: (res?.data ?? []) as T[],
    total: (res?.total ?? 0) as number,
  }
}
