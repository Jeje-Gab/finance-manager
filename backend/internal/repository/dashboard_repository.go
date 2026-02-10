package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// DashboardData representa os dados agregados do dashboard
type DashboardData struct {
	TotalIncome          float64            `json:"total_income"`
	TotalExpense         float64            `json:"total_expense"`
	Balance              float64            `json:"balance"`
	CreditCardTotal      float64            `json:"credit_card_total"`
	ExpensesByTag        []TagSummary       `json:"expenses_by_tag"`
	IncomesByTag         []TagSummary       `json:"incomes_by_tag"`
	MonthlyEvolution     []MonthlyBalance   `json:"monthly_evolution"`
	UpcomingInstallments []InstallmentInfo  `json:"upcoming_installments"`
}

type TagSummary struct {
	TagName string  `json:"tag_name"`
	Color   string  `json:"color"`
	Total   float64 `json:"total"`
}

type MonthlyBalance struct {
	Month        string  `json:"month"`
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	Balance      float64 `json:"balance"`
}

type InstallmentInfo struct {
	Description string    `json:"description"`
	Amount      float64   `json:"amount"`
	Date        time.Time `json:"date"`
	Type        string    `json:"type"` // INCOME ou EXPENSE
}

// DashboardRepository interface
type DashboardRepository interface {
	GetDashboardData(ctx context.Context, startDate, endDate time.Time) (*DashboardData, error)
	GetMonthlyBalance(ctx context.Context, year int) ([]MonthlyBalance, error)
	GetExpensesByTag(ctx context.Context, startDate, endDate time.Time) ([]TagSummary, error)
	GetIncomesByTag(ctx context.Context, startDate, endDate time.Time) ([]TagSummary, error)
	GetUpcomingInstallments(ctx context.Context, months int) ([]InstallmentInfo, error)
}

type dashboardRepository struct {
	db *sql.DB
}

func NewDashboardRepository(db *sql.DB) DashboardRepository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) GetDashboardData(ctx context.Context, startDate, endDate time.Time) (*DashboardData, error) {
	data := &DashboardData{}

	// Total de entradas
	queryIncome := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM incomes
		WHERE start_date >= $1 AND start_date <= $2
	`
	err := r.db.QueryRowContext(ctx, queryIncome, startDate, endDate).Scan(&data.TotalIncome)
	if err != nil {
		return nil, fmt.Errorf("erro ao calcular total de entradas: %w", err)
	}

	// Total de despesas
	queryExpense := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM expenses
		WHERE expense_date >= $1 AND expense_date <= $2
	`
	err = r.db.QueryRowContext(ctx, queryExpense, startDate, endDate).Scan(&data.TotalExpense)
	if err != nil {
		return nil, fmt.Errorf("erro ao calcular total de despesas: %w", err)
	}

	// Saldo
	data.Balance = data.TotalIncome - data.TotalExpense

	// Total em cartão de crédito
	queryCreditCard := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM expenses
		WHERE payment_method = 'CREDIT_CARD'
		AND expense_date >= $1 AND expense_date <= $2
	`
	err = r.db.QueryRowContext(ctx, queryCreditCard, startDate, endDate).Scan(&data.CreditCardTotal)
	if err != nil {
		return nil, fmt.Errorf("erro ao calcular total do cartão: %w", err)
	}

	// Despesas por tag
	data.ExpensesByTag, err = r.GetExpensesByTag(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Entradas por tag
	data.IncomesByTag, err = r.GetIncomesByTag(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Parcelamentos futuros
	data.UpcomingInstallments, err = r.GetUpcomingInstallments(ctx, 6)
	if err != nil {
		return nil, err
	}

	return data, nil
}

func (r *dashboardRepository) GetMonthlyBalance(ctx context.Context, year int) ([]MonthlyBalance, error) {
	query := `
		SELECT * FROM monthly_balance
		WHERE EXTRACT(YEAR FROM month) = $1
		ORDER BY month ASC
	`

	rows, err := r.db.QueryContext(ctx, query, year)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar saldo mensal: %w", err)
	}
	defer rows.Close()

	var balances []MonthlyBalance
	for rows.Next() {
		var balance MonthlyBalance
		var month time.Time

		err := rows.Scan(
			&month,
			&balance.TotalIncome,
			&balance.TotalExpense,
			&balance.Balance,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear saldo mensal: %w", err)
		}

		balance.Month = month.Format("2006-01")
		balances = append(balances, balance)
	}

	return balances, nil
}

func (r *dashboardRepository) GetExpensesByTag(ctx context.Context, startDate, endDate time.Time) ([]TagSummary, error) {
	query := `
		SELECT t.name, t.color, COALESCE(SUM(e.total_amount), 0) as total
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		WHERE e.expense_date >= $1 AND e.expense_date <= $2
		GROUP BY t.name, t.color
		ORDER BY total DESC
	`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar despesas por tag: %w", err)
	}
	defer rows.Close()

	var summaries []TagSummary
	for rows.Next() {
		var summary TagSummary
		var tagName, color sql.NullString

		err := rows.Scan(&tagName, &color, &summary.Total)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear despesas por tag: %w", err)
		}

		if tagName.Valid {
			summary.TagName = tagName.String
		} else {
			summary.TagName = "Sem categoria"
		}

		if color.Valid {
			summary.Color = color.String
		} else {
			summary.Color = "#6B7280"
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func (r *dashboardRepository) GetIncomesByTag(ctx context.Context, startDate, endDate time.Time) ([]TagSummary, error) {
	query := `
		SELECT t.name, t.color, COALESCE(SUM(i.total_amount), 0) as total
		FROM incomes i
		LEFT JOIN tags t ON i.tag_id = t.id
		WHERE i.start_date >= $1 AND i.start_date <= $2
		GROUP BY t.name, t.color
		ORDER BY total DESC
	`

	rows, err := r.db.QueryContext(ctx, query, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar entradas por tag: %w", err)
	}
	defer rows.Close()

	var summaries []TagSummary
	for rows.Next() {
		var summary TagSummary
		var tagName, color sql.NullString

		err := rows.Scan(&tagName, &color, &summary.Total)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear entradas por tag: %w", err)
		}

		if tagName.Valid {
			summary.TagName = tagName.String
		} else {
			summary.TagName = "Sem categoria"
		}

		if color.Valid {
			summary.Color = color.String
		} else {
			summary.Color = "#6B7280"
		}

		summaries = append(summaries, summary)
	}

	return summaries, nil
}

func (r *dashboardRepository) GetUpcomingInstallments(ctx context.Context, months int) ([]InstallmentInfo, error) {
	query := `
		SELECT
			CASE
				WHEN ih.entity_type = 'INCOME' THEN i.description
				WHEN ih.entity_type = 'EXPENSE' THEN e.description
			END as description,
			ih.amount,
			ih.installment_date,
			ih.entity_type
		FROM installment_history ih
		LEFT JOIN incomes i ON ih.entity_type = 'INCOME' AND ih.entity_id = i.id
		LEFT JOIN expenses e ON ih.entity_type = 'EXPENSE' AND ih.entity_id = e.id
		WHERE ih.installment_date >= CURRENT_DATE
		AND ih.installment_date <= CURRENT_DATE + ($1 || ' months')::INTERVAL
		AND ih.status = 'PENDING'
		ORDER BY ih.installment_date ASC
	`

	rows, err := r.db.QueryContext(ctx, query, months)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar parcelamentos futuros: %w", err)
	}
	defer rows.Close()

	var installments []InstallmentInfo
	for rows.Next() {
		var info InstallmentInfo

		err := rows.Scan(
			&info.Description,
			&info.Amount,
			&info.Date,
			&info.Type,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao escanear parcelamento: %w", err)
		}

		installments = append(installments, info)
	}

	return installments, nil
}
