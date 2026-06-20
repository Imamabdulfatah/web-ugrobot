package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"github.com/imam/webugrobot/internal/model"
)

type StatsHandler struct {
	db *gorm.DB
}

func NewStatsHandler(db *gorm.DB) *StatsHandler {
	return &StatsHandler{db: db}
}

type DashboardStats struct {
	TotalUsers       int64 `json:"total_users"`
	TotalAdmins      int64 `json:"total_admins"`
	TotalInformation int64 `json:"total_information"`
	TotalPenelitian  int64 `json:"total_penelitian"`
	TotalModul       int64 `json:"total_modul"`
}

func (h *StatsHandler) GetDashboardStats(c *gin.Context) {
	var stats DashboardStats

	h.db.Model(&model.User{}).Count(&stats.TotalUsers)
	h.db.Model(&model.User{}).Where("role = ?", "admin").Count(&stats.TotalAdmins)
	h.db.Model(&model.Information{}).Count(&stats.TotalInformation)
	h.db.Model(&model.Penelitian{}).Count(&stats.TotalPenelitian)
	h.db.Model(&model.Modul{}).Count(&stats.TotalModul)

	c.JSON(http.StatusOK, gin.H{"data": stats})
}
