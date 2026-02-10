package entity

import "time"

// EntityType representa o tipo de entidade (INCOME ou EXPENSE)
type EntityType string

const (
	EntityTypeIncome  EntityType = "INCOME"
	EntityTypeExpense EntityType = "EXPENSE"
)

// InstallmentStatus representa o status do parcelamento
type InstallmentStatus string

const (
	InstallmentStatusPending   InstallmentStatus = "PENDING"
	InstallmentStatusPaid      InstallmentStatus = "PAID"
	InstallmentStatusCancelled InstallmentStatus = "CANCELLED"
)

// InstallmentHistory representa o histórico de um parcelamento
type InstallmentHistory struct {
	ID                int64             `json:"id"`
	EntityType        EntityType        `json:"entity_type"`
	EntityID          int64             `json:"entity_id"`
	InstallmentNumber int               `json:"installment_number"`
	InstallmentDate   time.Time         `json:"installment_date"`
	Amount            float64           `json:"amount"`
	Status            InstallmentStatus `json:"status"`
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
}

// Validate valida os dados do histórico de parcelamento
func (ih *InstallmentHistory) Validate() error {
	if ih.EntityType != EntityTypeIncome && ih.EntityType != EntityTypeExpense {
		return ErrInvalidEntityType
	}

	if ih.EntityID <= 0 {
		return ErrInvalidEntityID
	}

	if ih.InstallmentNumber <= 0 {
		return ErrInvalidInstallmentNumber
	}

	if ih.Amount <= 0 {
		return ErrInvalidAmount
	}

	if ih.InstallmentDate.IsZero() {
		return ErrInvalidDate
	}

	return nil
}
