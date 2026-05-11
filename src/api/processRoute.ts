import request from '@/utils/request'

export function processRouteList(processCode: string) {
  return request({
    url: '/api/process_route',
    method: 'get',
    params: { process_code: processCode }
  })
}

export function processRouteReplace(data: { process_code: string; routes: Array<{ sequence: number; step_name: string; step_group: string }> }) {
  return request({
    url: '/api/process_route',
    method: 'post',
    data
  })
}

// 兼容新路径
export function processStepsList(processCode: string) {
  return request({
    url: `/api/process/steps/${encodeURIComponent(processCode)}`,
    method: 'get'
  })
}

export function processStepsSave(data: { process_code: string; routes: Array<{ sequence: number; step_name: string; step_group: string }> }) {
  return request({
    url: '/api/process/steps',
    method: 'post',
    data
  })
}

export function processStepsBatchImport(data: { items: Array<{ process_code: string; sequence: number; step_name: string; step_group: string }> }) {
  return request({
    url: '/api/process/steps/batch',
    method: 'post',
    data
  })
}

export function processStepsCopy(data: { source_process_code: string; target_process_code: string; copy_params: boolean; overwrite: boolean }) {
  return request({
    url: '/api/process/steps/copy',
    method: 'post',
    data
  })
}
