package models

import "strings"

const (
	RoleAdmin            = "admin"
	RoleLegacyUser       = "user"
	RoleLegacyProduction = "production"
	RolePlanner          = "planner"
	RoleWorkshop         = "workshop"
	RoleQuality          = "quality"
	RoleWarehouse        = "warehouse"

	RegisterModuleLegacyProduction = "production"
	RegisterModulePlanner          = "planner"
	RegisterModuleWorkshop         = "workshop"
	RegisterModuleQuality          = "quality"
	RegisterModuleWarehouse        = "warehouse"

	TeamPlanning         = "生产计划部"
	TeamWorkshop         = "车间班组"
	TeamLegacyProduction = "生产一部"
	TeamQuality          = "质检部"
	TeamWarehouse        = "仓库"
)

type RoleSeed struct {
	RoleName        string
	Description     string
	PermissionCodes []string
}

type RegisterIdentity struct {
	RoleName  string
	TeamNames []string
}

func NormalizeRoleName(roleName string) string {
	return strings.TrimSpace(strings.ToLower(roleName))
}

func ExpandRoleAliases(roleName string) []string {
	normalized := NormalizeRoleName(roleName)
	if normalized == "" {
		return nil
	}

	switch normalized {
	case RoleAdmin:
		return []string{RoleAdmin}
	case RoleLegacyUser, RoleLegacyProduction:
		return []string{normalized, RolePlanner, RoleWorkshop}
	default:
		return []string{normalized}
	}
}

func RoleMatchesAllowed(roleName string, allowed ...string) bool {
	normalizedRole := NormalizeRoleName(roleName)
	if normalizedRole == "" {
		return false
	}
	if normalizedRole == RoleAdmin {
		return true
	}

	allowedSet := make(map[string]struct{}, len(allowed))
	for _, item := range allowed {
		normalized := NormalizeRoleName(item)
		if normalized == "" {
			continue
		}
		allowedSet[normalized] = struct{}{}
	}

	for _, effectiveRole := range ExpandRoleAliases(normalizedRole) {
		if _, ok := allowedSet[effectiveRole]; ok {
			return true
		}
	}

	return false
}

func DefaultRoleSeeds() []RoleSeed {
	return []RoleSeed{
		{RoleName: RoleAdmin, Description: "Administrator"},
		{
			RoleName:    RolePlanner,
			Description: "Production Planner",
			PermissionCodes: []string{
				"production",
				"production:plan",
				"production:task",
				"basic:product",
				"basic:equipment",
				"basic:team",
			},
		},
		{
			RoleName:    RoleWorkshop,
			Description: "Workshop Operator",
			PermissionCodes: []string{
				"production",
				"production:task",
				"basic:equipment",
				"basic:team",
			},
		},
		{
			RoleName:    RoleQuality,
			Description: "Quality Inspector",
			PermissionCodes: []string{
				"quality",
				"production:task",
			},
		},
		{
			RoleName:    RoleWarehouse,
			Description: "Warehouse Staff",
			PermissionCodes: []string{
				"inventory",
			},
		},
	}
}

func LegacyRoleSeeds() []RoleSeed {
	return []RoleSeed{
		{
			RoleName:    RoleLegacyUser,
			Description: "Legacy User",
			PermissionCodes: []string{
				"production",
				"production:plan",
				"production:task",
				"basic:equipment",
				"basic:team",
			},
		},
		{
			RoleName:    RoleLegacyProduction,
			Description: "Legacy Production User",
			PermissionCodes: []string{
				"production",
				"production:plan",
				"production:task",
				"basic:equipment",
				"basic:team",
			},
		},
	}
}

func DefaultRegisterIdentities() map[string]RegisterIdentity {
	return map[string]RegisterIdentity{
		RegisterModuleLegacyProduction: {
			RoleName:  RoleWorkshop,
			TeamNames: []string{TeamWorkshop, TeamLegacyProduction},
		},
		RegisterModulePlanner: {
			RoleName:  RolePlanner,
			TeamNames: []string{TeamPlanning},
		},
		RegisterModuleWorkshop: {
			RoleName:  RoleWorkshop,
			TeamNames: []string{TeamWorkshop, TeamLegacyProduction},
		},
		RegisterModuleQuality: {
			RoleName:  RoleQuality,
			TeamNames: []string{TeamQuality},
		},
		RegisterModuleWarehouse: {
			RoleName:  RoleWarehouse,
			TeamNames: []string{TeamWarehouse},
		},
	}
}

func DefaultRegisterTeamNames() []string {
	return []string{
		TeamPlanning,
		TeamWorkshop,
		TeamLegacyProduction,
		TeamQuality,
		TeamWarehouse,
	}
}

func DefaultUserRoleLookupNames() []string {
	return []string{
		RoleWorkshop,
		RoleLegacyProduction,
		RoleLegacyUser,
	}
}
