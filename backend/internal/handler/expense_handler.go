package handler

import (
	"net/http"
	"strconv"
	"time"

	"finance-manager/internal/dto"
	"finance-manager/internal/entity"
	"finance-manager/internal/usecase"

	"github.com/gin-gonic/gin"
)

// ExpenseHandler gerencia requisições HTTP para despesas
type ExpenseHandler struct {
	expenseUC usecase.ExpenseUseCase
}

// NewExpenseHandler cria uma nova instância do handler
func NewExpenseHandler(expenseUC usecase.ExpenseUseCase) *ExpenseHandler {
	return &ExpenseHandler{expenseUC: expenseUC}
}

// Create cria uma nova despesa
// @Summary Criar despesa
// @Tags expenses
// @Accept json
// @Produce json
// @Param expense body dto.CreateExpenseRequest true "Dados da despesa"
// @Success 201 {object} dto.ExpenseResponse
// @Router /api/expenses [post]
func (h *ExpenseHandler) Create(c *gin.Context) {
	var req dto.CreateExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	expenseDate, err := time.Parse("2006-01-02", req.ExpenseDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "formato de data inválido"})
		return
	}

	expense := &entity.Expense{
		Description:   req.Description,
		TotalAmount:   req.TotalAmount,
		ExpenseType:   entity.ExpenseType(req.ExpenseType),
		Installments:  req.Installments,
		ExpenseDate:   expenseDate,
		PaymentMethod: entity.PaymentMethod(req.PaymentMethod),
		TagID:         req.TagID,
	}

	if err := h.expenseUC.Create(c.Request.Context(), expense); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, expense)
}

// GetByID busca uma despesa por ID
// @Summary Buscar despesa por ID
// @Tags expenses
// @Produce json
// @Param id path int true "ID da despesa"
// @Success 200 {object} dto.ExpenseResponse
// @Router /api/expenses/{id} [get]
func (h *ExpenseHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	expense, err := h.expenseUC.GetByID(c.Request.Context(), id)
	if err != nil {
		if err == entity.ErrExpenseNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Despesa não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expense)
}

// GetAll lista todas as despesas
// @Summary Listar todas as despesas
// @Tags expenses
// @Produce json
// @Success 200 {array} dto.ExpenseResponse
// @Router /api/expenses [get]
func (h *ExpenseHandler) GetAll(c *gin.Context) {
	expenses, err := h.expenseUC.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

// GetByPeriod lista despesas por período
// @Summary Listar despesas por período
// @Tags expenses
// @Produce json
// @Param start_date query string true "Data inicial (YYYY-MM-DD)"
// @Param end_date query string true "Data final (YYYY-MM-DD)"
// @Success 200 {array} dto.ExpenseResponse
// @Router /api/expenses/period [get]
func (h *ExpenseHandler) GetByPeriod(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data inicial inválida"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Data final inválida"})
		return
	}

	expenses, err := h.expenseUC.GetByPeriod(c.Request.Context(), startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, expenses)
}

// Delete remove uma despesa
// @Summary Deletar despesa
// @Tags expenses
// @Param id path int true "ID da despesa"
// @Success 204
// @Router /api/expenses/{id} [delete]
func (h *ExpenseHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	if err := h.expenseUC.Delete(c.Request.Context(), id); err != nil {
		if err == entity.ErrExpenseNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Despesa não encontrada"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
