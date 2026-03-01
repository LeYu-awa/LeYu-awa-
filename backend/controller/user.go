// @title ERP API
// @version 1.0
// @description ERP系统 API 文档
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.example.com/support
// @contact.email support@example.com

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api
package controller

import (
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"net/http"
)

type UserHandler struct{}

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

func NewUserHandler() *UserHandler {
	return &UserHandler{}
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
	var users []models.User
	global.DB.Preload("Role").Find(&users)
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
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Email    string `json:"email"`
		Phone    string `json:"phone"`
		RoleID   uint   `json:"role_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	user := models.User{
		Username: input.Username,
		Password: string(hash),
		Email:    input.Email,
		Phone:    input.Phone,
		RoleID:   input.RoleID,
		Status:   1,
	}

	if user.RoleID == 0 {
		user.RoleID = 2
	}

	global.DB.Create(&user)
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
	var user models.User
	if err := global.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "User not found"})
		return
	}

	var input struct {
		Email  string `json:"email"`
		Phone  string `json:"phone"`
		RoleID uint   `json:"role_id"`
		Status int    `json:"status"`
	}

	c.ShouldBindJSON(&input)
	global.DB.Model(&user).Updates(input)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User updated", "data": user})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	global.DB.Delete(&models.User{}, id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "User deleted"})
}

func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := global.DB.Preload("Role").Preload("Role.Permissions").First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "User not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": user})
}

func Login(c *gin.Context) {
	var input struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	var user models.User
	if err := global.DB.Preload("Role").Preload("Role.Permissions").Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "Invalid credentials"})
		return
	}

	if user.Status != 1 {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "User disabled"})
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
