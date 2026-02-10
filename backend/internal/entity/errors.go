package entity

import "errors"

// Erros de validação
var (
	// Tag errors
	ErrInvalidTagName = errors.New("nome da tag inválido")
	ErrInvalidTagType = errors.New("tipo de tag inválido")
	ErrInvalidColor   = errors.New("cor inválida")

	// Common errors
	ErrInvalidDescription        = errors.New("descrição inválida")
	ErrInvalidAmount             = errors.New("valor inválido")
	ErrInvalidDate               = errors.New("data inválida")
	ErrInvalidDateRange          = errors.New("intervalo de datas inválido")
	ErrInvalidInstallments       = errors.New("número de parcelas inválido")
	ErrInvalidInstallmentAmount  = errors.New("valor da parcela inválido")

	// Income errors
	ErrInvalidIncomeType = errors.New("tipo de entrada inválido")

	// Expense errors
	ErrInvalidExpenseType     = errors.New("tipo de despesa inválido")
	ErrInvalidPaymentMethod   = errors.New("forma de pagamento inválida")

	// Goal errors
	ErrInvalidGoalType      = errors.New("tipo de objetivo inválido")
	ErrInvalidCurrentAmount = errors.New("valor atual inválido")

	// Installment History errors
	ErrInvalidEntityType         = errors.New("tipo de entidade inválido")
	ErrInvalidEntityID           = errors.New("ID da entidade inválido")
	ErrInvalidInstallmentNumber  = errors.New("número da parcela inválido")

	// Simulation errors
	ErrInvalidSimulationName = errors.New("nome da simulação inválido")

	// Not found errors
	ErrTagNotFound        = errors.New("tag não encontrada")
	ErrIncomeNotFound     = errors.New("entrada não encontrada")
	ErrExpenseNotFound    = errors.New("despesa não encontrada")
	ErrGoalNotFound       = errors.New("objetivo não encontrado")
	ErrSimulationNotFound = errors.New("simulação não encontrada")
)
