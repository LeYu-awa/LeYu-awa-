import request from '@/utils/request'

export function paramTemplateList(params: { process_code: string; step_name?: string }) {
  return request({
    url: '/api/process_param/template',
    method: 'get',
    params
  })
}

export function paramTemplateReplace(data: { process_code: string; templates: Array<{ step_name: string; param_name: string; param_field: string; param_type: string; param_unit?: string; is_required?: boolean; sort_order?: number; default_value?: string; options?: string }> }) {
  return request({
    url: '/api/process_param/template',
    method: 'post',
    data
  })
}

export function paramValuesList(params: { process_code: string }) {
  return request({
    url: '/api/process_param/values',
    method: 'get',
    params
  })
}

export function paramValuesSave(data: { process_code: string; values: Array<{ step_name: string; param_field: string; param_value: string; param_unit?: string }> }) {
  return request({
    url: '/api/process_param/values',
    method: 'post',
    data
  })
}

