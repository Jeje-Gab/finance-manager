package dto

// DashboardResponse representa os dados do dashboard
type DashboardResponse struct {
	TotalIncome          float64               `json:"total_income"`
	TotalExpense         float64               `json:"total_expense"`
	Balance              float64               `json:"balance"`
	CreditCardTotal      float64               `json:"credit_card_total"`
	ExpensesByTag        []TagSummaryDTO       `json:"expenses_by_tag"`
	IncomesByTag         []TagSummaryDTO       `json:"incomes_by_tag"`
	MonthlyEvolution     []MonthlyBalanceDTO   `json:"monthly_evolution"`
	UpcomingInstallments []InstallmentInfoDTO  `json:"upcoming_installments"`
}

// TagSummaryDTO representa um resumo por tag
type TagSummaryDTO struct {
	TagName string  `json:"tag_name"`
	Color   string  `json:"color"`
	Total   float64 `json:"total"`
}

// MonthlyBalanceDTO representa o saldo mensal
type MonthlyBalanceDTO struct {
	Month        string  `json:"month"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
}

// InstallmentInfoDTO representa informações de parcelamento
type InstallmentInfoDTO struct {
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
	Date        string  `json:"date"`
	Type        string  `json:"type"`
}
