package dto

import "time"

// CreateIncomeRequest representa uma requisição para criar entrada
type CreateIncomeRequest struct {
	Description  string  `json:"description" binding:"required"`
	TotalAmount  float64 `json:"total_amount" binding:"required,gt=0"`
	IncomeType   string  `json:"income_type" binding:"required,oneof=RECURRING ONE_TIME INSTALLMENT"`
	Installments int     `json:"installments,omitempty"`
	StartDate    string  `json:"start_date" binding:"required"`
	TagID        *int64  `json:"tag_id,omitempty"`
}

// IncomeResponse representa a resposta com dados de entrada
type IncomeResponse struct {
	ID                int64        `json:"id"`
	Description       string       `json:"description"`
	TotalAmount       float64      `json:"total_amount"`
	IncomeType        string       `json:"income_type"`
	Installments      int          `json:"installments"`
	InstallmentAmount float64      `json:"installment_amount,omitempty"`
	StartDate         string       `json:"start_date"`
	EndDate           string       `json:"end_date,omitempty"`
	Tag               *TagResponse `json:"tag,omitempty"`
	CreatedAt         time.Time    `json:"created_at"`
	UpdatedAt         time.Time    `json:"updated_at"`
}
