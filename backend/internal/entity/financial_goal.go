package entity

import "time"

// GoalType representa o tipo de objetivo
type GoalType string

const (
	GoalTypeMonthly GoalType = "MONTHLY"
	GoalTypeAnnual  GoalType = "ANNUAL"
	GoalTypeCustom  GoalType = "CUSTOM"
)

// GoalStatus representa o status do objetivo
type GoalStatus string

const (
	GoalStatusActive    GoalStatus = "ACTIVE"
	GoalStatusCompleted GoalStatus = "COMPLETED"
	GoalStatusCancelled GoalStatus = "CANCELLED"
)

// FinancialGoal representa um objetivo financeiro
type FinancialGoal struct {
	ID            int64      `json:"id"`
	Description   string     `json:"description"`
	TargetAmount  float64    `json:"target_amount"`
	CurrentAmount float64    `json:"current_amount"`
	GoalType      GoalType   `json:"goal_type"`
	StartDate     time.Time  `json:"start_date"`
	EndDate       time.Time  `json:"end_date"`
	Status        GoalStatus `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// Validate valida os dados do objetivo
func (g *FinancialGoal) Validate() error {
	if g.Description == "" {
		return ErrInvalidDescription
	}

	if g.TargetAmount <= 0 {
		return ErrInvalidAmount
	}

	if g.CurrentAmount < 0 {
		return ErrInvalidCurrentAmount
	}

	if g.GoalType != GoalTypeMonthly &&
		g.GoalType != GoalTypeAnnual &&
		g.GoalType != GoalTypeCustom {
		return ErrInvalidGoalType
	}

	if g.StartDate.IsZero() || g.EndDate.IsZero() {
		return ErrInvalidDate
	}

	if g.EndDate.Before(g.StartDate) {
		return ErrInvalidDateRange
	}

	return nil
}

// CalculateProgress calcula o progresso do objetivo em percentual
func (g *FinancialGoal) CalculateProgress() float64 {
	if g.TargetAmount == 0 {
		return 0
	}
	progress := (g.CurrentAmount / g.TargetAmount) * 100
	if progress > 100 {
		return 100
	}
	return progress
}

// RemainingAmount calcula quanto falta para atingir o objetivo
func (g *FinancialGoal) RemainingAmount() float64 {
	remaining := g.TargetAmount - g.CurrentAmount
	if remaining < 0 {
		return 0
	}
	return remaining
}

// IsCompleted verifica se o objetivo foi completado
func (g *FinancialGoal) IsCompleted() bool {
	return g.CurrentAmount >= g.TargetAmount
}

// UpdateStatus atualiza o status baseado no valor atual
func (g *FinancialGoal) UpdateStatus() {
	if g.IsCompleted() && g.Status == GoalStatusActive {
		g.Status = GoalStatusCompleted
	}
}
