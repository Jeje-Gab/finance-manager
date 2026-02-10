package dto

// SimulationRequest representa uma requisição de simulação
type SimulationRequest struct {
	SimulationName string  `json:"simulation_name" binding:"required"`
	TotalAmount    float64 `json:"total_amount" binding:"required,gt=0"`
	Installments   int     `json:"installments" binding:"required,gt=0"`
	StartMonth     string  `json:"start_month" binding:"required"`
}

// SimulationResponse representa a resposta da simulação
type SimulationResponse struct {
	SimulationName    string                `json:"simulation_name"`
	TotalAmount       float64               `json:"total_amount"`
	Installments      int                   `json:"installments"`
	InstallmentAmount float64               `json:"installment_amount"`
	StartMonth        string                `json:"start_month"`
	ImpactAnalysis    *SimulationImpactDTO  `json:"impact_analysis"`
}

// SimulationImpactDTO representa o impacto da simulação
type SimulationImpactDTO struct {
	MonthlyImpact     []MonthlyImpactDTO `json:"monthly_impact"`
	TotalImpact       float64            `json:"total_impact"`
	AverageSavings    float64            `json:"average_savings"`
	WorstMonthBalance float64            `json:"worst_month_balance"`
	RiskLevel         string             `json:"risk_level"`
	AffectedMonths    int                `json:"affected_months"`
}

// MonthlyImpactDTO representa o impacto mensal
type MonthlyImpactDTO struct {
	Month           string  `json:"month"`
	ExpectedIncome  float64 `json:"expected_income"`
	ExpectedExpense float64 `json:"expected_expense"`
	NewExpense      float64 `json:"new_expense"`
	TotalExpense    float64 `json:"total_expense"`
	Balance         float64 `json:"balance"`
	SavingsReduced  float64 `json:"savings_reduced"`
}
