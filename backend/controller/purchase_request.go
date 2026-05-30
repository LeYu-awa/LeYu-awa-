package controller

import (
	"erp-new/backend/service"
	"erp-new/backend/utils"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var purchaseRequestService *service.PurchaseRequestService

func InitPurchaseRequestService(svc *service.PurchaseRequestService) {
	purchaseRequestService = svc
}

type CreatePurchaseRequestInput struct {
	PurchaseName   string                           `json:"purchase_name"`
	PurchaseDetail string                           `json:"purchase_detail"`
	Department     string                           `json:"department" binding:"required"`
	RequestDate    string                           `json:"request_date"`
	Items          []CreatePurchaseRequestItemInput `json:"items" binding:"required,min=1"`
	Remark         string                           `json:"remark"`
	ApplicantID    int                              `json:"applicant_id"`
}

type CreatePurchaseRequestItemInput struct {
	MaterialName  string  `json:"material_name" binding:"required"`
	Specification string  `json:"specification"`
	Quantity      int     `json:"quantity" binding:"required,min=1"`
	Unit          string  `json:"unit" binding:"required"`
	DeliveryDate  *string `json:"delivery_date,omitempty"`
	Usage         string  `json:"usage"`
}

type UpdatePurchaseRequestInput struct {
	PurchaseName   string                           `json:"purchase_name"`
	PurchaseDetail string                           `json:"purchase_detail"`
	Department     string                           `json:"department"`
	RequestDate    string                           `json:"request_date"`
	Items          []CreatePurchaseRequestItemInput `json:"items"`
	Remark         string                           `json:"remark"`
}

type ApprovePurchaseRequestInput struct {
	Remark string `json:"remark"`
}

type RejectPurchaseRequestInput struct {
	Result string `json:"result"`
	Remark string `json:"remark"`
}

// ListPurchaseRequests 获取采购申请列表
// @Summary 获取采购申请列表
// @Description 获取所有采购申请列表
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request [get]
func ListPurchaseRequests(c *gin.Context) {
	requestNo := c.Query("request_no")
	department := c.Query("department")

	requests, err := purchaseRequestService.GetAllRequests(requestNo, department)
	if err != nil {
		fmt.Printf("ListPurchaseRequests error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": requests})
}

// GetPurchaseRequestByID 根据 ID 获取采购申请
// @Summary 根据 ID 获取采购申请
// @Description 根据 ID 获取采购申请详情
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "采购申请 ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/{id} [get]
func GetPurchaseRequestByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	request, err := purchaseRequestService.GetRequestByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "Request not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": request})
}

// CreatePurchaseRequest 创建采购申请
// @Summary 创建采购申请
// @Description 创建新的采购申请
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePurchaseRequestInput true "采购申请信息"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request [post]
func CreatePurchaseRequest(c *gin.Context) {
	var input CreatePurchaseRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Printf("CreatePurchaseRequest - ShouldBindJSON error: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	fmt.Printf("CreatePurchaseRequest - input: %+v\n", input)

	// 从 JWT 中获取当前登录用户 ID 作为申请人
	uidValue, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "User not logged in"})
		return
	}

	var applicantID int
	switch v := uidValue.(type) {
	case uint:
		applicantID = int(v)
	case int:
		applicantID = v
	case float64:
		applicantID = int(v)
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "Invalid user_id type in context"})
		return
	}

	serviceInput := service.CreatePurchaseRequestInput{
		PurchaseName:   input.PurchaseName,
		PurchaseDetail: input.PurchaseDetail,
		Department:     input.Department,
		Items:          make([]service.CreatePurchaseRequestItemInput, len(input.Items)),
		Remark:         input.Remark,
		ApplicantID:    applicantID,
	}

	if input.RequestDate != "" {
		t, err := utils.ParseTime(input.RequestDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request_date format"})
			return
		}
		serviceInput.RequestDate = t
	} else {
		serviceInput.RequestDate = time.Now() // 默认当前时间
	}

	for i, item := range input.Items {
		fmt.Printf("CreatePurchaseRequest - item[%d]: %+v\n", i, item)
		serviceInput.Items[i] = service.CreatePurchaseRequestItemInput{
			MaterialName:  item.MaterialName,
			Specification: item.Specification,
			Quantity:      item.Quantity,
			Unit:          item.Unit,
			Usage:         item.Usage,
		}
		if item.DeliveryDate != nil && *item.DeliveryDate != "" {
			t, err := utils.ParseTime(*item.DeliveryDate)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid delivery_date format in items"})
				return
			}
			serviceInput.Items[i].DeliveryDate = &t
		}
	}

	request, err := purchaseRequestService.CreateRequest(serviceInput)
	if err != nil {
		fmt.Printf("CreateRequest error: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Purchase request created", "data": request})
}

// UpdatePurchaseRequest ���²ɹ�����
// @Summary ���²ɹ�����
// @Description ����ָ���ɹ�������Ϣ
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�ɹ����� ID"
// @Param request body UpdatePurchaseRequestInput true "�ɹ�������Ϣ"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/{id} [put]
func UpdatePurchaseRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input UpdatePurchaseRequestInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	serviceInput := service.UpdatePurchaseRequestInput{
		PurchaseName:   input.PurchaseName,
		PurchaseDetail: input.PurchaseDetail,
		Department:     input.Department,
		Remark:         input.Remark,
	}

	if input.RequestDate != "" {
		t, err := utils.ParseTime(input.RequestDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid request_date format"})
			return
		}
		serviceInput.RequestDate = t
	}

	if len(input.Items) > 0 {
		serviceInput.Items = make([]service.CreatePurchaseRequestItemInput, len(input.Items))
		for i, item := range input.Items {
			serviceInput.Items[i] = service.CreatePurchaseRequestItemInput{
				MaterialName:  item.MaterialName,
				Specification: item.Specification,
				Quantity:      item.Quantity,
				Unit:          item.Unit,
				Usage:         item.Usage,
			}
			if item.DeliveryDate != nil && *item.DeliveryDate != "" {
				t, err := utils.ParseTime(*item.DeliveryDate)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid delivery_date format in items"})
					return
				}
				serviceInput.Items[i].DeliveryDate = &t
			}
		}
	}

	request, err := purchaseRequestService.UpdateRequest(uint(id), serviceInput)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Purchase request updated", "data": request})
}

// DeletePurchaseRequest ɾ���ɹ�����
// @Summary ɾ���ɹ�����
// @Description ɾ��ָ���ɹ�����
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�ɹ����� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/{id} [delete]
func DeletePurchaseRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	err = purchaseRequestService.DeleteRequest(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Purchase request deleted"})
}

// ApprovePurchaseRequest ����ͨ���ɹ�����
// @Summary ����ͨ���ɹ�����
// @Description ����ͨ��ָ���ɹ�����
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�ɹ����� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/{id}/approve [post]
func ApprovePurchaseRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input ApprovePurchaseRequestInput
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err = purchaseRequestService.ApproveRequest(uint(id), input.Remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Purchase request approved"})
}

// RejectPurchaseRequest �ܾ��ɹ�����
// @Summary �ܾ��ɹ�����
// @Description �ܾ�ָ���ɹ�����
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "�ɹ����� ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/{id}/reject [post]
func RejectPurchaseRequest(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "Invalid id"})
		return
	}

	var input RejectPurchaseRequestInput
	if err := c.ShouldBindJSON(&input); err != nil && !errors.Is(err, io.EOF) {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	err = purchaseRequestService.RejectRequest(uint(id), input.Result, input.Remark)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Purchase request rejected"})
}

// GetPendingRequests ��ȡ�������Ĳɹ�����
// @Summary ��ȡ�������Ĳɹ�����
// @Description ��ȡ���д������Ĳɹ������б�
// @Tags purchase_request
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /api/purchase_request/pending [get]
func GetPendingRequests(c *gin.Context) {
	requests, err := purchaseRequestService.GetRequestsByStatus("pending")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": requests})
}
