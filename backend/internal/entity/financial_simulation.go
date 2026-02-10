package entity

import (
	"encoding/json"
	"time"
)

// FinancialSimulation representa uma simulação financeira
type FinancialSimulation struct {
	ID                int64                  `json:"id"`
	SimulationName    string                 `json:"simulation_name"`
	TotalAmount       float64                `json:"total_amount"`
	Installments      int                    `json:"installments"`
	InstallmentAmount float64                `json:"installment_amount"`
	StartMonth        time.Time              `json:"start_month"`
	ImpactAnalysis    *SimulationImpact      `json:"impact_analysis,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
}

// SimulationImpact representa o impacto da simulação
type SimulationImpact struct {
	MonthlyImpact       []MonthlyImpact `json:"monthly_impact"`
	TotalImpact         float64         `json:"total_impact"`
	AverageSavings      float64         `json:"average_savings"`
	WorstMonthBalance   float64         `json:"worst_month_balance"`
	RiskLevel           string          `json:"risk_level"` // OK, ATTENTION, RISK
	AffectedMonths      int             `json:"affected_months"`
}

// MonthlyImpact representa o impacto em um mês específico
type MonthlyImpact struct {
	Month           string  `json:"month"`
	ExpectedIncome  float64 `json:"expected_income"`
	ExpectedExpense float64 `json:"expected_expense"`
	NewExpense      float64 `json:"new_expense"`
	TotalExpense    float64 `json:"total_expense"`
	Balance         float64 `json:"balance"`
	SavingsReduced  float64 `json:"savings_reduced"`
}

// Validate valida os dados da simulação
func (fs *FinancialSimulation) Validate() error {
	if fs.SimulationName == "" {
		return ErrInvalidSimulationName
	}

	if fs.TotalAmount <= 0 {
		return ErrInvalidAmount
	}

	if fs.Installments <= 0 {
		return ErrInvalidInstallments
	}

	if fs.InstallmentAmount <= 0 {
		return ErrInvalidInstallmentAmount
	}

	if fs.StartMonth.IsZero() {
		return ErrInvalidDate
	}

	return nil
}

// CalculateInstallmentAmount calcula o valor de cada parcela
func (fs *FinancialSimulation) CalculateInstallmentAmount() {
	if fs.Installments > 0 {
		fs.InstallmentAmount = fs.TotalAmount / float64(fs.Installments)
	}
}

// MarshalImpactAnalysis converte o impacto para JSON
func (fs *FinancialSimulation) MarshalImpactAnalysis() ([]byte, error) {
	if fs.ImpactAnalysis == nil {
		return nil, nil
	}
	return json.Marshal(fs.ImpactAnalysis)
}

// UnmarshalImpactAnalysis converte JSON para impacto
func (fs *FinancialSimulation) UnmarshalImpactAnalysis(data []byte) error {
	if data == nil {
		return nil
	}
	fs.ImpactAnalysis = &SimulationImpact{}
	return json.Unmarshal(data, fs.ImpactAnalysis)
}
