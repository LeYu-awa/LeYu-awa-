export type NormalizedEmployee = {
  id: number
  name: string
  employeeNo: string
  teamId?: number
  teamName: string
  position: string
}

function normalizeTeamId(value: any): number | undefined {
  const teamId = Number(value)
  return Number.isFinite(teamId) && teamId > 0 ? teamId : undefined
}

export function normalizeEmployee(item: any): NormalizedEmployee {
  return {
    id: Number(item?.id || item?.employee_id || 0),
    name: String(item?.name || item?.employee_name || item?.username || '').trim(),
    employeeNo: String(item?.employeeId || item?.employee_no || '').trim(),
    teamId: normalizeTeamId(item?.teamId || item?.team_id || item?.team?.team_id),
    teamName: String(item?.teamName || item?.team_name || item?.team?.team_name || '').trim(),
    position: String(item?.position || '').trim()
  }
}

export function isAssignedEmployee(item: any): boolean {
  return Boolean(normalizeEmployee(item).teamId)
}

export function normalizeAssignedEmployees(items: any[]): NormalizedEmployee[] {
  const seen = new Set<string>()
  return (items || [])
    .map(normalizeEmployee)
    .filter(item => {
      if (!item.name || !item.teamId) {
        return false
      }
      const key = item.id > 0 ? `id:${item.id}` : `name:${item.name}`
      if (seen.has(key)) {
        return false
      }
      seen.add(key)
      return true
    })
}
