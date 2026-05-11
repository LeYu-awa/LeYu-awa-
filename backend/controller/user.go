package controller

import (
	"erp-new/backend/core"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
)

var userService *service.UserService

func InitUserService(svc *service.UserService) {
	userService = svc
}

type UpdateUserInput struct {
	Email  string `json:"email"`
	Phone  string `json:"phone"`
	RoleID uint   `json:"role_id"`
	TeamID *int   `json:"team_id"`
	Status int    `json:"status"`
}

type CreateUserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	RoleID   uint   `json:"role_id"`
	TeamID   *int   `json:"team_id"`
	Module   string `json:"module"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// @Summary 获取用户列表
// @Description 获取所有用户列表
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /user [get]
func ListUser(c *gin.Context) {
	users, err := userService.GetAllUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": users})
}

// @Summary 创建用户
// @Description 创建新用户
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateUserInput true "用户信息"
// @Success 200 {object} map[string]interface{}
// @Router /user [post]
func CreateUser(c *gin.Context) {
	var input CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	input.Password = string(hash)

	user, err := userService.CreateUser(service.CreateUserInput{
		Username: input.Username,
		Password: input.Password,
		Email:    input.Email,
		Phone:    input.Phone,
		RoleID:   input.RoleID,
		TeamID:   input.TeamID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User created", "data": user})
}

// @Summary 注册用户
// @Description 公开注册接口
func RegisterUser(c *gin.Context) {
	var input CreateUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	resolvedRoleID, resolvedTeamID, err := userService.ResolveRegisterIdentity(input.Module)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	input.RoleID = resolvedRoleID
	input.TeamID = resolvedTeamID

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	input.Password = string(hash)

	user, err := userService.CreateUser(service.CreateUserInput{
		Username: input.Username,
		Password: input.Password,
		Email:    input.Email,
		Phone:    input.Phone,
		RoleID:   input.RoleID,
		TeamID:   input.TeamID,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "??????: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "??????", "data": user})
}

// @Summary 更新用户
// @Description 更新指定用户信息
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "用户ID"
// @Param request body UpdateUserInput true "用户信息"
// @Success 200 {object} map[string]interface{}
// @Router /user/{id} [put]
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var input UpdateUserInput
	c.ShouldBindJSON(&input)

	user, err := userService.UpdateUserUser(id, service.UpdateUserInput{
		Email:  input.Email,
		Phone:  input.Phone,
		RoleID: input.RoleID,
		TeamID: input.TeamID,
		Status: input.Status,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User updated", "data": user})
}

// @Summary 修改密码
// @Description 修改当前用户密码
// @Tags user
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object true "密码信息"
// @Success 200 {object} map[string]interface{}
// @Router /user/set_password [post]
func SetPassword(c *gin.Context) {
	var input struct {
		Username    string `json:"username"`
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
		Confirm     string `json:"confirm" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	if input.NewPassword != input.Confirm {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "两次输入的新密码不一致"})
		return
	}

	uidValue, ok := c.Get("user_id")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "用户未登录"})
		return
	}

	var userID uint
	switch v := uidValue.(type) {
	case uint:
		userID = v
	case int:
		if v < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效用户ID"})
			return
		}
		userID = uint(v)
	case int64:
		if v < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效用户ID"})
			return
		}
		userID = uint(v)
	case float64:
		if v < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效用户ID"})
			return
		}
		userID = uint(v)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效用户ID"})
		return
	}

	err := userService.ChangePassword(service.ChangePasswordInput{
		UserID:      userID,
		OldPassword: input.OldPassword,
		NewPassword: input.NewPassword,
	})
	if err != nil {
		if err.Error() == "old password is incorrect" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "旧密码错误"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "密码修改成功"})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := userService.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User deleted"})
}

func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	user, err := userService.GetUserByIDString(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": user})
}

func Login(c *gin.Context) {
	var input service.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	user, err := userService.Login(service.LoginInput{
		Username: input.Username,
		Password: input.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "用户名或密码错误"})
		return
	}

	token, _ := core.GenerateToken(user.ID, user.Username, user.RoleID, user.Role.RoleName)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"user":  user,
			"token": token,
		},
	})
}
