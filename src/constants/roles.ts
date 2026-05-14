export const ROLE_ADMIN = 'admin'
export const ROLE_LEGACY_USER = 'user'
export const ROLE_LEGACY_PRODUCTION = 'production'
export const ROLE_PLANNER = 'planner'
export const ROLE_WORKSHOP = 'workshop'
export const ROLE_QUALITY = 'quality'
export const ROLE_WAREHOUSE = 'warehouse'

export const REGISTER_MODULE_PLANNER = 'planner'
export const REGISTER_MODULE_WORKSHOP = 'workshop'
export const REGISTER_MODULE_QUALITY = 'quality'
export const REGISTER_MODULE_WAREHOUSE = 'warehouse'
export const REGISTER_MODULE_LEGACY_PRODUCTION = 'production'

export const ROLE_OPTIONS = [
  { label: '管理员', value: ROLE_ADMIN },
  { label: '生产计划人员', value: ROLE_PLANNER },
  { label: '车间班组/操作人员', value: ROLE_WORKSHOP },
  { label: '质量检测人员', value: ROLE_QUALITY },
  { label: '仓库人员', value: ROLE_WAREHOUSE },
  { label: '旧普通用户', value: ROLE_LEGACY_USER },
  { label: '旧生产角色', value: ROLE_LEGACY_PRODUCTION },
] as const

export const REGISTER_OPTIONS = [
  { label: '生产/计划人员', value: REGISTER_MODULE_PLANNER },
  { label: '车间班组/操作人员', value: REGISTER_MODULE_WORKSHOP },
  { label: '质量检测人员', value: REGISTER_MODULE_QUALITY },
  { label: '仓库人员', value: REGISTER_MODULE_WAREHOUSE },
] as const

const ROLE_LABEL_MAP: Record<string, string> = {
  [ROLE_ADMIN]: '管理员',
  [ROLE_PLANNER]: '生产计划人员',
  [ROLE_WORKSHOP]: '车间班组/操作人员',
  [ROLE_QUALITY]: '质量检测人员',
  [ROLE_WAREHOUSE]: '仓库人员',
  [ROLE_LEGACY_USER]: '旧普通用户',
  [ROLE_LEGACY_PRODUCTION]: '旧生产角色',
}

export function normalizeRoleName(roleName?: string | null) {
  return String(roleName || '').trim().toLowerCase()
}

export function expandRoleAliases(roleName?: string | null) {
  const normalized = normalizeRoleName(roleName)
  if (!normalized) return [] as string[]

  switch (normalized) {
    case ROLE_ADMIN:
      return [ROLE_ADMIN]
    case ROLE_LEGACY_USER:
    case ROLE_LEGACY_PRODUCTION:
      return [normalized, ROLE_PLANNER, ROLE_WORKSHOP]
    default:
      return [normalized]
  }
}

export function hasAnyRole(roleName: string | null | undefined, allowedRoles: string[] = []) {
  const normalizedAllowed = new Set(allowedRoles.map(item => normalizeRoleName(item)).filter(Boolean))
  if (!normalizedAllowed.size) return true

  return expandRoleAliases(roleName).some(item => normalizedAllowed.has(item))
}

export function getRoleLabel(roleName?: string | null, fallbackRoleId?: number | null) {
  const normalized = normalizeRoleName(roleName)
  if (ROLE_LABEL_MAP[normalized]) return ROLE_LABEL_MAP[normalized]
  if (fallbackRoleId === 1) return '管理员'
  return normalized ? normalized : '未设置'
}
