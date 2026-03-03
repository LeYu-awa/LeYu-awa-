package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

var customerService *service.CustomerService

func InitCustomerService(repo *repository.CustomerRepository) {
	customerService = service.NewCustomerService(repo)
}

type CreateCustomerInput struct {
	CustomerName  string `json:"customer_name" binding:"required"`
	CustomerCode  string `json:"customer_code"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}

type UpdateCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	ContactPerson string `json:"contact_person"`
	ContactPhone  string `json:"contact_phone"`
}

// @Summary 获取客户列表
// @Description 获取所有客户列表
// @Tags customer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /customer [get]
func ListCustomer(c *gin.Context) {
	customers, err := customerService.GetAllCustomers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": customers})
}

// @Summary 创建客户
// @Description 创建新客户，自动生成客户编号
// @Tags customer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateCustomerInput true "客户信息"
// @Success 200 {object} map[string]interface{}
// @Router /customer [post]
func CreateCustomer(c *gin.Context) {
	var input CreateCustomerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	customer, err := customerService.CreateCustomer(service.CreateCustomerInput{
		CustomerName:  input.CustomerName,
		CustomerCode:  input.CustomerCode,
		ContactPerson: input.ContactPerson,
		ContactPhone:  input.ContactPhone,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer created", "data": customer})
}

// @Summary 更新客户
// @Description 更新指定客户信息
// @Tags customer
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "客户ID"
// @Param request body UpdateCustomerInput true "客户信息"
// @Success 200 {object} map[string]interface{}
// @Router /customer/{id} [put]
func UpdateCustomer(c *gin.Context) {
	id := c.Param("id")
	var input UpdateCustomerInput
	c.ShouldBindJSON(&input)

	customer, err := customerService.UpdateCustomerString(id, service.UpdateCustomerInput{
		CustomerName:  input.CustomerName,
		ContactPerson: input.ContactPerson,
		ContactPhone:  input.ContactPhone,
	})
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer updated", "data": customer})
}

func DeleteCustomer(c *gin.Context) {
	id := c.Param("id")
	if err := customerService.DeleteCustomer(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer deleted"})
}

func GetCustomerByID(c *gin.Context) {
	id := c.Param("id")
	customer, err := customerService.GetCustomerByIDString(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": customer})
}
