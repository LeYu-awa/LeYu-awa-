package middleware

import (
	"erp-new/backend/core"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Missing token"})
			c.Abort()
			return
		}

		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		}

		claims, err := core.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role_id", claims.RoleID)
		c.Set("role_name", claims.RoleName)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleID, exists := c.Get("role_id")
		normalizedRoleID, ok := normalizeRoleID(roleID)
		if !exists || !ok || normalizedRoleID != 1 {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "Admin access required"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func RoleOnly(roleIDs ...uint) gin.HandlerFunc {
	allowed := make(map[uint]struct{}, len(roleIDs))
	for _, roleID := range roleIDs {
		allowed[roleID] = struct{}{}
	}

	return func(c *gin.Context) {
		roleID, exists := c.Get("role_id")
		normalizedRoleID, ok := normalizeRoleID(roleID)
		if !exists || !ok {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "Role access required"})
			c.Abort()
			return
		}
		if _, matched := allowed[normalizedRoleID]; !matched {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "Insufficient role permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func RoleNameOnly(roleNames ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roleNames))
	for _, roleName := range roleNames {
		allowed[roleName] = struct{}{}
	}

	return func(c *gin.Context) {
		roleName, exists := c.Get("role_name")
		normalizedRoleName := normalizeRoleName(roleName)
		if !exists || normalizedRoleName == "" {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "Role access required"})
			c.Abort()
			return
		}
		if _, matched := allowed[normalizedRoleName]; !matched {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "Insufficient role permissions"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func normalizeRoleID(value any) (uint, bool) {
	switch v := value.(type) {
	case uint:
		return v, true
	case uint8:
		return uint(v), true
	case uint16:
		return uint(v), true
	case uint32:
		return uint(v), true
	case uint64:
		return uint(v), true
	case int:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int8:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int16:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int32:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case float32:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case float64:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case string:
		parsed, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return 0, false
		}
		return uint(parsed), true
	case fmt.Stringer:
		parsed, err := strconv.ParseUint(v.String(), 10, 64)
		if err != nil {
			return 0, false
		}
		return uint(parsed), true
	default:
		return 0, false
	}
}

func normalizeRoleName(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return ""
	}
}
