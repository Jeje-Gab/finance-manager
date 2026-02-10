package entity

import "time"

// ExpenseType representa o tipo de despesa
type ExpenseType string

const (
	ExpenseTypeFixed       ExpenseType = "FIXED"       // Fixa mensal
	ExpenseTypeOneTime     ExpenseType = "ONE_TIME"    // Pontual
	ExpenseTypeInstallment ExpenseType = "INSTALLMENT" // Parcelada
)

// PaymentMethod representa a forma de pagamento
type PaymentMethod string

const (
	PaymentMethodCreditCard   PaymentMethod = "CREDIT_CARD"
	PaymentMethodDebitCard    PaymentMethod = "DEBIT_CARD"
	PaymentMethodCash         PaymentMethod = "CASH"
	PaymentMethodBankTransfer PaymentMethod = "BANK_TRANSFER"
	PaymentMethodPix          PaymentMethod = "PIX"
	PaymentMethodOther        PaymentMethod = "OTHER"
)

// Expense representa uma despesa
type Expense struct {
	ID                int64         `json:"id"`
	Description       string        `json:"description"`
	TotalAmount       float64       `json:"total_amount"`
	ExpenseType       ExpenseType   `json:"expense_type"`
	Installments      int           `json:"installments"`
	InstallmentAmount float64       `json:"installment_amount,omitempty"`
	ExpenseDate       time.Time     `json:"expense_date"`
	EndDate           *time.Time    `json:"end_date,omitempty"`
	PaymentMethod     PaymentMethod `json:"payment_method"`
	TagID             *int64        `json:"tag_id,omitempty"`
	Tag               *Tag          `json:"tag,omitempty"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

// Validate valida os dados da despesa
func (e *Expense) Validate() error {
	if e.Description == "" {
		return ErrInvalidDescription
	}

	if e.TotalAmount <= 0 {
		return ErrInvalidAmount
	}

	if e.ExpenseType != ExpenseTypeFixed &&
		e.ExpenseType != ExpenseTypeOneTime &&
		e.ExpenseType != ExpenseTypeInstallment {
		return ErrInvalidExpenseType
	}

	if e.ExpenseDate.IsZero() {
		return ErrInvalidDate
	}

	if !isValidPaymentMethod(e.PaymentMethod) {
		return ErrInvalidPaymentMethod
	}

	// Validação específica para parcelamentos
	if e.ExpenseType == ExpenseTypeInstallment {
		if e.Installments <= 0 {
			return ErrInvalidInstallments
		}

		if e.InstallmentAmount <= 0 {
			return ErrInvalidInstallmentAmount
		}
	}

	return nil
}

// CalculateInstallmentAmount calcula o valor de cada parcela
func (e *Expense) CalculateInstallmentAmount() {
	if e.ExpenseType == ExpenseTypeInstallment && e.Installments > 0 {
		e.InstallmentAmount = e.TotalAmount / float64(e.Installments)
	}
}

// isValidPaymentMethod verifica se o método de pagamento é válido
func isValidPaymentMethod(pm PaymentMethod) bool {
	validMethods := []PaymentMethod{
		PaymentMethodCreditCard,
		PaymentMethodDebitCard,
		PaymentMethodCash,
		PaymentMethodBankTransfer,
		PaymentMethodPix,
		PaymentMethodOther,
	}

	for _, method := range validMethods {
		if pm == method {
			return true
		}
	}

	return false
}
