import { getDictLabel } from '@/utils/dict'

const LEGACY_PRODUCT_TYPE_LABELS: Record<string, string> = {
  double_polished: '双抛片',
  single_polished: '单抛片',
  raw: '毛坯片',
  double: '双抛片',
  single: '单抛片'
}

export function getProductTypeLabel(options: any[], value: string, defaultLabel = '-') {
  const normalized = String(value || '').trim()
  if (!normalized) {
    return defaultLabel
  }

  const dictLabel = getDictLabel(options || [], normalized, '')
  if (dictLabel) {
    return dictLabel
  }

  return LEGACY_PRODUCT_TYPE_LABELS[normalized] || normalized
}
