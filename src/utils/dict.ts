import { getSystemDict } from '@/api/system'
import { ref } from 'vue'

const dictCache = new Map<string, any[]>()

export async function fetchDict(type: string) {
  if (dictCache.has(type)) {
    return dictCache.get(type)!
  }
  try {
    const res = await getSystemDict(type)
    if (res.code === 200) {
      dictCache.set(type, res.data || [])
      return res.data || []
    }
  } catch (e) {
    console.error(`Failed to fetch dict ${type}`, e)
  }
  return []
}

export function useDict(type: string) {
  const options = ref<any[]>([])
  fetchDict(type).then(data => {
    options.value = data
  })
  return options
}

export function getDictLabel(options: any[], value: string, defaultLabel: string = '') {
  const item = options.find((it: any) => it.dict_code === value)
  return item ? item.dict_value : (defaultLabel || value)
}