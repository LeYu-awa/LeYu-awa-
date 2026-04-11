package controller

import (
	"erp-new/backend/repository"
	"erp-new/backend/service"
	"github.com/gin-gonic/gin"
	"net/http"
)

var teamService *service.TeamService

func InitTeamService(repo *repository.TeamRepository) {
	teamService = service.NewTeamService(repo)
}

type CreateTeamInput struct {
	TeamName string `json:"team_name" binding:"required"`
}

// @Summary 获取班组列表
// @Description 获取所有班组
// @Tags team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{}
// @Router /team [get]
func ListTeam(c *gin.Context) {
	teams, err := teamService.GetAllTeams()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": teams})
}

// @Summary 新增班组
// @Description 新增一个班组
// @Tags team
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateTeamInput true "班组信息"
// @Success 200 {object} map[string]interface{}
// @Router /team [post]
func CreateTeam(c *gin.Context) {
	var input CreateTeamInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	team, err := teamService.CreateTeam(service.CreateTeamInput{
		TeamName: input.TeamName,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Team created", "data": team})
}

// @Summary 删除班组
// @Description 删除一个班组
// @Tags team
// @Security BearerAuth
// @Param id path int true "班组ID"
// @Success 200 {object} map[string]interface{}
// @Router /team/{id} [delete]
func DeleteTeam(c *gin.Context) {
	var id struct {
		ID uint `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	if err := teamService.DeleteTeam(id.ID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "Team deleted"})
}
