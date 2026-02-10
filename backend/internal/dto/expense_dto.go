package dto

import "time"

// CreateExpenseRequest representa uma requisição para criar despesa
type CreateExpenseRequest struct {
	Description   string  `json:"description" binding:"required"`
	TotalAmount   float64 `json:"total_amount" binding:"required,gt=0"`
	ExpenseType   string  `json:"expense_type" binding:"required,oneof=FIXED ONE_TIME INSTALLMENT"`
	Installments  int     `json:"installments,omitempty"`
	ExpenseDate   string  `json:"expense_date" binding:"required"`
	PaymentMethod string  `json:"payment_method" binding:"required"`
	TagID         *int64  `json:"tag_id,omitempty"`
}

// UpdateExpenseRequest representa uma requisição para atualizar despesa
type UpdateExpenseRequest struct {
	Description   string  `json:"description"`
	TotalAmount   float64 `json:"total_amount" binding:"gt=0"`
	ExpenseType   string  `json:"expense_type"`
	Installments  int     `json:"installments,omitempty"`
	ExpenseDate   string  `json:"expense_date"`
	PaymentMethod string  `json:"payment_method"`
	TagID         *int64  `json:"tag_id,omitempty"`
}

// ExpenseResponse representa a resposta com dados de despesa
type ExpenseResponse struct {
	ID                int64              `json:"id"`
	Description       string             `json:"description"`
	TotalAmount       float64            `json:"total_amount"`
	ExpenseType       string             `json:"expense_type"`
	Installments      int                `json:"installments"`
	InstallmentAmount float64            `json:"installment_amount,omitempty"`
	ExpenseDate       string             `json:"expense_date"`
	EndDate           string             `json:"end_date,omitempty"`
	PaymentMethod     string             `json:"payment_method"`
	Tag               *TagResponse       `json:"tag,omitempty"`
	CreatedAt         time.Time          `json:"created_at"`
	UpdatedAt         time.Time          `json:"updated_at"`
}
