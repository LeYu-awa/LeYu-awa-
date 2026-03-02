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
	Status int    `json:"status"`
}

type CreateUserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	RoleID   uint   `json:"role_id"`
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
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User created", "data": user})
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
		Status: input.Status,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User updated", "data": user})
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
	var input LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	user, err := userService.Login(service.LoginInput{
		Username: input.Username,
		Password: input.Password,
	})
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Invalid credentials"})
		return
	}

	token, _ := core.GenerateToken(user.ID, user.Username, user.RoleID)

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"user":  user,
			"token": token,
		},
	})
}
