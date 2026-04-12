package controller

import (
	"erp-new/backend/models"
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
	"strings"
)

var customerService *service.CustomerService

func InitCustomerService(repo *repository.CustomerRepository) {
	customerService = service.NewCustomerService(repo)
}

type CreateCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	Name          string `json:"name"`
	CustomerCode  string `json:"customer_code"`
	Code          string `json:"code"`
	ContactPerson string `json:"contact_person"`
	Contact       string `json:"contact"`
	ContactPhone  string `json:"contact_phone"`
	Phone         string `json:"phone"`
	IsImport      bool   `json:"is_import"`
	Source        string `json:"source"`
}

type UpdateCustomerInput struct {
	CustomerName  string `json:"customer_name"`
	Name          string `json:"name"`
	CustomerCode  string `json:"customer_code"`
	Code          string `json:"code"`
	ContactPerson string `json:"contact_person"`
	Contact       string `json:"contact"`
	ContactPhone  string `json:"contact_phone"`
	Phone         string `json:"phone"`
	IsImport      bool   `json:"is_import"`
	Source        string `json:"source"`
}

type CustomerResponse struct {
	ID            int    `json:"id"`
	CustomerID    int    `json:"customer_id"`
	Code          string `json:"code"`
	CustomerCode  string `json:"customer_code"`
	Name          string `json:"name"`
	CustomerName  string `json:"customer_name"`
	Region        string `json:"region"`
	Contact       string `json:"contact"`
	ContactPerson string `json:"contact_person"`
	Phone         string `json:"phone"`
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
	page, _ := strconv.Atoi(c.DefaultQuery("page", "0"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "0"))
	keyword := c.Query("keyword")

	customers, total, err := customerService.ListCustomers(page, pageSize, keyword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	result := make([]CustomerResponse, 0, len(customers))
	for i := range customers {
		result = append(result, toCustomerResponse(&customers[i]))
	}
	c.JSON(http.StatusOK, gin.H{
		"code":  200,
		"data":  result,
		"total": total,
	})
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
		Name:          input.Name,
		CustomerCode:  input.CustomerCode,
		Code:          input.Code,
		ContactPerson: input.ContactPerson,
		Contact:       input.Contact,
		ContactPhone:  input.ContactPhone,
		Phone:         input.Phone,
		IsImport:      input.IsImport,
		Source:        input.Source,
	})
	if err != nil {
		if err == service.ErrCustomerNameRequired || err == service.ErrCustomerCodeExists {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer created", "data": toCustomerResponse(customer)})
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
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	customer, err := customerService.UpdateCustomerString(id, service.UpdateCustomerInput{
		CustomerName:  input.CustomerName,
		Name:          input.Name,
		CustomerCode:  input.CustomerCode,
		Code:          input.Code,
		ContactPerson: input.ContactPerson,
		Contact:       input.Contact,
		ContactPhone:  input.ContactPhone,
		Phone:         input.Phone,
		IsImport:      input.IsImport,
		Source:        input.Source,
	})
	if err != nil {
		if err == service.ErrCustomerCodeExists {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		if err.Error() == "invalid id" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer updated", "data": toCustomerResponse(customer)})
}

func DeleteCustomer(c *gin.Context) {
	id := c.Param("id")
	if err := customerService.DeleteCustomer(id); err != nil {
		if err.Error() == "invalid id" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Customer deleted"})
}

func GetCustomerByID(c *gin.Context) {
	id := c.Param("id")
	customer, err := customerService.GetCustomerByIDString(id)
	if err != nil {
		if err.Error() == "invalid id" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Customer not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": toCustomerResponse(customer)})
}

func toCustomerResponse(customer *models.Customer) CustomerResponse {
	region := ""
	code := strings.TrimSpace(customer.CustomerCode)
	if len(code) >= 2 {
		region = code[:2]
	}
	return CustomerResponse{
		ID:            customer.CustomerID,
		CustomerID:    customer.CustomerID,
		Code:          customer.CustomerCode,
		CustomerCode:  customer.CustomerCode,
		Name:          customer.CustomerName,
		CustomerName:  customer.CustomerName,
		Region:        region,
		Contact:       customer.ContactPerson,
		ContactPerson: customer.ContactPerson,
		Phone:         customer.ContactPhone,
		ContactPhone:  customer.ContactPhone,
	}
}
