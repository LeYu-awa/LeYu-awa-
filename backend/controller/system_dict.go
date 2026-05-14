package controller

import (
	"erp-new/backend/global"
	"erp-new/backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetDictByType 根据字典类型获取字典项
func GetDictByType(c *gin.Context) {
	dictType := c.Param("type")
	var dicts []models.SystemDict

	if err := global.DB.Where("dict_type = ? AND is_enabled = ?", dictType, true).Order("sort_order asc").Find(&dicts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "获取字典失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": dicts})
}