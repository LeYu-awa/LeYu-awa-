package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

var roleService *service.RoleService

func InitRoleService(repo *repository.RoleRepository, permissionRepo *repository.PermissionRepository) {
	roleService = service.NewRoleService(repo, permissionRepo)
}

type RoleInput struct {
	RoleName    string `json:"role_name" binding:"required"`
	Description string `json:"description"`
}

type RolePermissionInput struct {
	PermissionIDs []int `json:"permission_ids"`
}

// @Summary 获取角色列表
// @Description 获取所有角色列表
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /role [get]
func ListRole(c *gin.Context) {
	roles, err := roleService.GetAllRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": roles})
}

// @Summary 创建角色
// @Description 创建新角色
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body RoleInput true "角色信息"
// @Success 200 {object} map[string]interface{}
// @Router /role [post]
func CreateRole(c *gin.Context) {
	var input RoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	role, err := roleService.CreateRole(input.RoleName, input.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Role created", "data": role})
}

// @Summary 更新角色
// @Description 更新指定角色信息
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色ID"
// @Param request body RoleInput true "角色信息"
// @Success 200 {object} map[string]interface{}
// @Router /role/{id} [put]
func UpdateRole(c *gin.Context) {
	var id struct {
		ID uint `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	var input RoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	role, err := roleService.UpdateRole(id.ID, input.RoleName, input.Description)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Role updated", "data": role})
}

// @Summary 删除角色
// @Description 删除指定角色
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色ID"
// @Success 200 {object} map[string]interface{}
// @Router /role/{id} [delete]
func DeleteRole(c *gin.Context) {
	var id struct {
		ID uint `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := roleService.DeleteRole(id.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Role deleted"})
}

// @Summary 设置角色权限
// @Description 设置角色的关联权限
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "角色ID"
// @Param request body RolePermissionInput true "权限ID列表"
// @Success 200 {object} map[string]interface{}
// @Router /role/{id}/permissions [post]
func SetRolePermissions(c *gin.Context) {
	var id struct {
		ID uint `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	var input RolePermissionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := roleService.SetRolePermissions(id.ID, input.PermissionIDs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Permissions updated"})
}

// @Summary 获取权限列表
// @Description 获取系统中定义的所有权限
// @Tags role
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /permission [get]
func ListPermission(c *gin.Context) {
	permissions, err := roleService.GetAllPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": permissions})
}
