package controller

import (
	"erp-new/backend/service"
	"erp-new/backend/utils"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

var purchaseRequestService *service.PurchaseRequestService

func InitPurchaseRequestService(svc *service.PurchaseRequestService) {
	purchaseRequestService = svc
}

type CreatePurchaseRequestInput struct {
	Department  string                             `json:"department" binding:"required"`
	RequestDate string                             `json:"request_date"`
	Items       []CreatePurchaseRequestItemInput   `json:"items" binding:"required,min=1"`
	Remark      string                             `json:"remark"`
	ApplicantID int                                `json:"applicant_id"`
}

type CreatePurchaseRequestItemInput struct {
	MaterialName  string `json:"material_name" binding:"required"`
	Specification string `json:"specification"`
	Quantity      int    `json:"quantity" binding:"required,min=1"`
	Unit          string `json:"unit" binding:"required"`
	DeliveryDate  string `json:"delivery_date"`
	Usage         string `json:"usage"`
}

type UpdatePurchaseRequestInput struct {
	Department  string                             `json:"department"`
	RequestDate string                             `json:"request_date"`
	Items       []CreatePurchaseRequestItemInput   `json:"items"`
	Remark      string                             `json:"remark"`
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
	requests, err := purchaseRequestService.GetAllRequests()
	if err != nil {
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
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	
	serviceInput := service.CreatePurchaseRequestInput{
		Department:  input.Department,
		Items:       make([]service.CreatePurchaseRequestItemInput, len(input.Items)),
		Remark:      input.Remark,
		ApplicantID: input.ApplicantID,
	}
	
	if input.RequestDate != "" {
		if t, err := utils.ParseTime(input.RequestDate); err == nil {
			serviceInput.RequestDate = t
		}
	}
	
	for i, item := range input.Items {
		serviceInput.Items[i] = service.CreatePurchaseRequestItemInput{
			MaterialName:  item.MaterialName,
			Specification: item.Specification,
			Quantity:      item.Quantity,
			Unit:          item.Unit,
		}
		if item.DeliveryDate != "" {
			if t, err := utils.ParseTime(item.DeliveryDate); err == nil {
				serviceInput.Items[i].DeliveryDate = t
			}
		}
		serviceInput.Items[i].Usage = item.Usage
	}
	
	request, err := purchaseRequestService.CreateRequest(serviceInput)
	if err != nil {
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
		Department: input.Department,
		Remark:     input.Remark,
	}
	
	if input.RequestDate != "" {
		if t, err := utils.ParseTime(input.RequestDate); err == nil {
			serviceInput.RequestDate = t
		}
	}
	
	if len(input.Items) > 0 {
		serviceInput.Items = make([]service.CreatePurchaseRequestItemInput, len(input.Items))
		for i, item := range input.Items {
			serviceInput.Items[i] = service.CreatePurchaseRequestItemInput{
				MaterialName:  item.MaterialName,
				Specification: item.Specification,
				Quantity:      item.Quantity,
				Unit:          item.Unit,
			}
			if item.DeliveryDate != "" {
				if t, err := utils.ParseTime(item.DeliveryDate); err == nil {
					serviceInput.Items[i].DeliveryDate = t
				}
			}
			serviceInput.Items[i].Usage = item.Usage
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
	
	err = purchaseRequestService.ApproveRequest(uint(id))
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
	
	err = purchaseRequestService.RejectRequest(uint(id), "")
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
