package entity

import "time"

// IncomeType representa o tipo de entrada
type IncomeType string

const (
	IncomeTypeRecurring   IncomeType = "RECURRING"   // Recorrente mensal
	IncomeTypeOneTime     IncomeType = "ONE_TIME"    // Pontual
	IncomeTypeInstallment IncomeType = "INSTALLMENT" // Parcelada
)

// Income representa uma entrada/receita
type Income struct {
	ID                int64      `json:"id"`
	Description       string     `json:"description"`
	TotalAmount       float64    `json:"total_amount"`
	IncomeType        IncomeType `json:"income_type"`
	Installments      int        `json:"installments"`
	InstallmentAmount float64    `json:"installment_amount,omitempty"`
	StartDate         time.Time  `json:"start_date"`
	EndDate           *time.Time `json:"end_date,omitempty"`
	TagID             *int64     `json:"tag_id,omitempty"`
	Tag               *Tag       `json:"tag,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// Validate valida os dados da entrada
func (i *Income) Validate() error {
	if i.Description == "" {
		return ErrInvalidDescription
	}

	if i.TotalAmount <= 0 {
		return ErrInvalidAmount
	}

	if i.IncomeType != IncomeTypeRecurring &&
		i.IncomeType != IncomeTypeOneTime &&
		i.IncomeType != IncomeTypeInstallment {
		return ErrInvalidIncomeType
	}

	if i.StartDate.IsZero() {
		return ErrInvalidDate
	}

	// Validação específica para parcelamentos
	if i.IncomeType == IncomeTypeInstallment {
		if i.Installments <= 0 {
			return ErrInvalidInstallments
		}

		if i.InstallmentAmount <= 0 {
			return ErrInvalidInstallmentAmount
		}
	}

	return nil
}

// CalculateInstallmentAmount calcula o valor de cada parcela
func (i *Income) CalculateInstallmentAmount() {
	if i.IncomeType == IncomeTypeInstallment && i.Installments > 0 {
		i.InstallmentAmount = i.TotalAmount / float64(i.Installments)
	}
}
