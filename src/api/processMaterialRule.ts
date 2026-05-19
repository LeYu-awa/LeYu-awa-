import request from '@/utils/request'

export function processMaterialRuleList(params?: { process_code?: string; step_name?: string }) {
  return request({
    url: '/api/process_material_rule',
    method: 'get',
    params
  })
}

export function processMaterialRuleSave(data: {
  process_code: string
  step_name: string
  rules: Array<{
    process_name?: string
    material_id: number
    material_code: string
    material_name: string
    specification?: string
    unit?: string
    unit_usage: number
    remark?: string
  }>
}) {
  return request({
    url: '/api/process_material_rule',
    method: 'post',
    data
  })
}
