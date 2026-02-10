package handler

import (
	"net/http"
	"time"

	"finance-manager/internal/repository"

	"github.com/gin-gonic/gin"
)

// DashboardHandler gerencia requisições HTTP para o dashboard
type DashboardHandler struct {
	dashboardRepo repository.DashboardRepository
}

// NewDashboardHandler cria uma nova instância do handler
func NewDashboardHandler(dashboardRepo repository.DashboardRepository) *DashboardHandler {
	return &DashboardHandler{dashboardRepo: dashboardRepo}
}

// GetDashboard retorna os dados do dashboard
// @Summary Obter dados do dashboard
// @Tags dashboard
// @Produce json
// @Param start_date query string true "Data inicial (YYYY-MM-DD)"
// @Param end_date query string true "Data final (YYYY-MM-DD)"
// @Success 200 {object} repository.DashboardData
// @Router /api/dashboard [get]
func (h *DashboardHandler) GetDashboard(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	// Validar parâmetros
	if startDateStr == "" || endDateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date e end_date são obrigatórios"})
		return
	}

	// Parse das datas
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data inicial inválida. Use formato YYYY-MM-DD"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data final inválida. Use formato YYYY-MM-DD"})
		return
	}

	// Buscar dados do dashboard
	data, err := h.dashboardRepo.GetDashboardData(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao buscar dados do dashboard: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, data)
}
