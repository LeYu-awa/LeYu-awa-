export type EquipmentStatus = 'idle' | 'running' | 'maintenance' | 'fault'

export interface EquipmentRecord {
  id: number
  equipment_code: string
  equipment_name: string
  category: string
  status: string
  location: string
  remark: string
}

export interface EquipmentOption {
  value: string
  label: string
  equipment: EquipmentRecord | null
  legacy?: boolean
}

export const EQUIPMENT_STATUS_OPTIONS: Array<{ label: string; value: EquipmentStatus }> = [
  { label: '空闲', value: 'idle' },
  { label: '运行中', value: 'running' },
  { label: '维护中', value: 'maintenance' },
  { label: '故障', value: 'fault' }
]

function isCorruptedEquipmentName(name: string) {
  const trimmed = String(name || '').trim()
  if (!trimmed) {
    return false
  }

  const brokenChars = (trimmed.match(/[?�]/g) || []).length
  return brokenChars > 0 && brokenChars >= Math.ceil(trimmed.length / 2)
}

export function normalizeEquipmentList(data: unknown): EquipmentRecord[] {
  if (!Array.isArray(data)) {
    return []
  }

  return data
    .map((item: any) => ({
      id: Number(item?.id || 0),
      equipment_code: String(item?.equipment_code || '').trim(),
      equipment_name: String(item?.equipment_name || '').trim(),
      category: String(item?.category || '').trim(),
      status: String(item?.status || '').trim(),
      location: String(item?.location || '').trim(),
      remark: String(item?.remark || '').trim()
    }))
    .filter(item => item.equipment_code || item.equipment_name)
    .sort((a, b) => {
      if (a.equipment_code !== b.equipment_code) {
        return a.equipment_code.localeCompare(b.equipment_code)
      }
      return a.equipment_name.localeCompare(b.equipment_name)
    })
}

export function buildEquipmentOptionLabel(item: EquipmentRecord) {
  const equipmentName = isCorruptedEquipmentName(item.equipment_name) ? '' : item.equipment_name

  if (item.equipment_code && equipmentName) {
    return `${equipmentName} (${item.equipment_code})`
  }
  return equipmentName || item.equipment_code || '未命名设备'
}

export function buildEquipmentLookup(list: EquipmentRecord[]) {
  return new Map(list.map(item => [item.equipment_code, item]))
}

export function equipmentStatusLabel(status: string) {
  const matched = EQUIPMENT_STATUS_OPTIONS.find(item => item.value === status)
  return matched?.label || status || '未知'
}

export function equipmentStatusTagType(status: string): 'success' | 'primary' | 'warning' | 'danger' | 'info' {
  if (status === 'idle') return 'success'
  if (status === 'running') return 'primary'
  if (status === 'maintenance') return 'warning'
  if (status === 'fault') return 'danger'
  return 'info'
}

export function isSchedulableEquipment(item: EquipmentRecord) {
  return item.status === 'idle' || item.status === 'running'
}

export function resolveEquipmentDisplay(machineValue: string, lookup: Map<string, EquipmentRecord>) {
  const trimmed = String(machineValue || '').trim()
  if (!trimmed) {
    return '未配置'
  }
  const equipment = lookup.get(trimmed)
  return equipment ? buildEquipmentOptionLabel(equipment) : trimmed
}

export function createEquipmentOptions(list: EquipmentRecord[]): EquipmentOption[] {
  return list.map(item => ({
    value: item.equipment_code,
    label: buildEquipmentOptionLabel(item),
    equipment: item
  }))
}

export function createLegacyEquipmentOption(machineValue: string, lookup: Map<string, EquipmentRecord>): EquipmentOption | null {
  const trimmed = String(machineValue || '').trim()
  if (!trimmed) {
    return null
  }
  const equipment = lookup.get(trimmed) || null
  return {
    value: trimmed,
    label: equipment ? buildEquipmentOptionLabel(equipment) : `${trimmed}（历史机台）`,
    equipment,
    legacy: !equipment
  }
}
