package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

var contractReviewService *service.ContractReviewService

func InitContractReviewService(repo *repository.ContractReviewRepository) {
	contractReviewService = service.NewContractReviewService(repo)
}

func ListContractReview(c *gin.Context) {
	purchaseOrderNo := c.Query("purchaseOrderNo")
	customerName := c.Query("customerName")
	isIssued := c.Query("isIssued")
	isApproved := c.Query("isApproved")

	list, err := contractReviewService.ListContractReviews(purchaseOrderNo, customerName, isIssued, isApproved)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": list})
}

func GetContractReviewByID(c *gin.Context) {
	id := c.Param("id")
	item, err := contractReviewService.GetContractReviewByID(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": item})
}

func CreateContractReview(c *gin.Context) {
	var input service.ContractReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := normalizeContractReviewInput(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	item, err := contractReviewService.CreateContractReview(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Contract review created", "data": item})
}

func UpdateContractReview(c *gin.Context) {
	id := c.Param("id")
	var input service.ContractReviewInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := normalizeContractReviewInput(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	item, err := contractReviewService.UpdateContractReview(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Contract review updated", "data": item})
}

func DeleteContractReview(c *gin.Context) {
	id := c.Param("id")
	if err := contractReviewService.DeleteContractReview(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Contract review deleted"})
}

type updateIssueInput struct {
	IsIssued          bool   `json:"isIssued"`
	ProductionOrderNo string `json:"productionOrderNo"`
}

func UpdateContractReviewIssue(c *gin.Context) {
	id := c.Param("id")
	var input updateIssueInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	item, err := contractReviewService.UpdateIssuedStatus(id, input.IsIssued, input.ProductionOrderNo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Issue status updated", "data": item})
}
