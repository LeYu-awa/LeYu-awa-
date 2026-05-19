import request from '@/utils/request'

export function processTaskGenerate(data: { production_order_no: string; process_code: string; plan_quantity: number; task_date?: string }) {
  return request({
    url: '/api/process_task/generate',
    method: 'post',
    data
  })
}

export function processTaskList(params: {
  date?: string
  start_date?: string
  end_date?: string
  status?: string
  production_order_no?: string
}) {
  return request({
    url: '/api/process_task',
    method: 'get',
    params
  })
}

export function processTaskDispatch(id: number, data: { dispatch_no?: string; dispatch_quantity?: number; shift: string; machine: string; operator: string }) {
  return request({
    url: `/api/process_task/${id}/dispatch`,
    method: 'put',
    data
  })
}

export function processTaskStatusUpdate(id: number, data: { dispatch_status: 'pending' | 'material_missing' | 'unplanned'; reason?: string; material_info?: string }) {
  return request({
    url: `/api/process_task/${id}/status`,
    method: 'put',
    data
  })
}

export function processTaskLogs(id: number) {
  return request({
    url: `/api/process_task/${id}/logs`,
    method: 'get'
  })
}

export function processTaskMaterialCheck(id: number, params?: { auto_update?: boolean }) {
  return request({
    url: `/api/process_task/${id}/material-check`,
    method: 'post',
    params
  })
}

// 兼容新路径
export function tasksUnscheduled() {
  return request({
    url: '/api/tasks/unscheduled',
    method: 'get'
  })
}

export function tasksAwaitingDispatch(params: { date?: string; status?: string }) {
  return request({
    url: '/api/tasks/awaiting-dispatch',
    method: 'get',
    params
  })
}

export function scheduleSave(data: Array<{
  task_id: number
  plan_date?: string
  plan_quantity?: number
  shift?: string
  machine_name?: string
  dispatch_status?: 'pending' | 'unplanned' | 'material_missing'
}>) {
  return request({
    url: '/api/schedule/save',
    method: 'post',
    data
  })
}

export function scheduleGenerateToday(data?: { production_order_no?: string; date?: string }) {
  return request({
    url: '/api/schedule/generate-today',
    method: 'post',
    data
  })
}

export function scheduleMachineList(params: { production_order_no: string }) {
  return request({
    url: '/api/schedule/machines',
    method: 'get',
    params
  })
}

export function scheduleMachineSave(data: {
  production_order_no: string
  machines: Array<{
    sequence: number
    machine_names: string[]
  }>
}) {
  return request({
    url: '/api/schedule/machines',
    method: 'post',
    data
  })
}
