package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"finance-manager/internal/entity"
)

// ExpenseRepository interface define operações para despesas
type ExpenseRepository interface {
	Create(ctx context.Context, expense *entity.Expense) error
	FindByID(ctx context.Context, id int64) (*entity.Expense, error)
	FindAll(ctx context.Context) ([]*entity.Expense, error)
	FindByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Expense, error)
	FindByType(ctx context.Context, expenseType entity.ExpenseType) ([]*entity.Expense, error)
	FindByPaymentMethod(ctx context.Context, method entity.PaymentMethod) ([]*entity.Expense, error)
	Update(ctx context.Context, expense *entity.Expense) error
	Delete(ctx context.Context, id int64) error
	GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error)
	GetTotalByPaymentMethod(ctx context.Context, method entity.PaymentMethod, startDate, endDate time.Time) (float64, error)
}

type expenseRepository struct {
	db *sql.DB
}

func NewExpenseRepository(db *sql.DB) ExpenseRepository {
	return &expenseRepository{db: db}
}

func (r *expenseRepository) Create(ctx context.Context, expense *entity.Expense) error {
	query := `
		INSERT INTO expenses (
			description, total_amount, expense_type, installments,
			installment_amount, expense_date, end_date, payment_method, tag_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		expense.Description,
		expense.TotalAmount,
		expense.ExpenseType,
		expense.Installments,
		nullableFloat(expense.InstallmentAmount),
		expense.ExpenseDate,
		nullableTime(expense.EndDate),
		expense.PaymentMethod,
		nullableInt64(expense.TagID),
	).Scan(&expense.ID, &expense.CreatedAt, &expense.UpdatedAt)

	if err != nil {
		return fmt.Errorf("erro ao criar despesa: %w", err)
	}

	return nil
}

func (r *expenseRepository) FindByID(ctx context.Context, id int64) (*entity.Expense, error) {
	query := `
		SELECT e.id, e.description, e.total_amount, e.expense_type, e.installments,
		       e.installment_amount, e.expense_date, e.end_date, e.payment_method,
		       e.tag_id, e.created_at, e.updated_at,
		       t.id, t.name, t.type, t.color
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		WHERE e.id = $1
	`

	expense := &entity.Expense{}
	var tagIDInt sql.NullInt64
	var tagName, tagTypeStr, tagColor sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&expense.ID,
		&expense.Description,
		&expense.TotalAmount,
		&expense.ExpenseType,
		&expense.Installments,
		&expense.InstallmentAmount,
		&expense.ExpenseDate,
		&expense.EndDate,
		&expense.PaymentMethod,
		&expense.TagID,
		&expense.CreatedAt,
		&expense.UpdatedAt,
		&tagIDInt,
		&tagName,
		&tagTypeStr,
		&tagColor,
	)

	if err == sql.ErrNoRows {
		return nil, entity.ErrExpenseNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar despesa: %w", err)
	}

	if tagIDInt.Valid {
		expense.Tag = &entity.Tag{
			ID:    tagIDInt.Int64,
			Name:  tagName.String,
			Type:  entity.TagType(tagTypeStr.String),
			Color: tagColor.String,
		}
	}

	return expense, nil
}

func (r *expenseRepository) FindAll(ctx context.Context) ([]*entity.Expense, error) {
	query := `
		SELECT e.id, e.description, e.total_amount, e.expense_type, e.installments,
		       e.installment_amount, e.expense_date, e.end_date, e.payment_method,
		       e.tag_id, e.created_at, e.updated_at,
		       t.id, t.name, t.type, t.color
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		ORDER BY e.expense_date DESC
	`

	return r.queryExpenses(ctx, query)
}

func (r *expenseRepository) FindByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Expense, error) {
	query := `
		SELECT e.id, e.description, e.total_amount, e.expense_type, e.installments,
		       e.installment_amount, e.expense_date, e.end_date, e.payment_method,
		       e.tag_id, e.created_at, e.updated_at,
		       t.id, t.name, t.type, t.color
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		WHERE e.expense_date >= $1 AND e.expense_date <= $2
		ORDER BY e.expense_date DESC
	`

	return r.queryExpensesWithArgs(ctx, query, startDate, endDate)
}

func (r *expenseRepository) FindByType(ctx context.Context, expenseType entity.ExpenseType) ([]*entity.Expense, error) {
	query := `
		SELECT e.id, e.description, e.total_amount, e.expense_type, e.installments,
		       e.installment_amount, e.expense_date, e.end_date, e.payment_method,
		       e.tag_id, e.created_at, e.updated_at,
		       t.id, t.name, t.type, t.color
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		WHERE e.expense_type = $1
		ORDER BY e.expense_date DESC
	`

	return r.queryExpensesWithArgs(ctx, query, expenseType)
}

func (r *expenseRepository) FindByPaymentMethod(ctx context.Context, method entity.PaymentMethod) ([]*entity.Expense, error) {
	query := `
		SELECT e.id, e.description, e.total_amount, e.expense_type, e.installments,
		       e.installment_amount, e.expense_date, e.end_date, e.payment_method,
		       e.tag_id, e.created_at, e.updated_at,
		       t.id, t.name, t.type, t.color
		FROM expenses e
		LEFT JOIN tags t ON e.tag_id = t.id
		WHERE e.payment_method = $1
		ORDER BY e.expense_date DESC
	`

	return r.queryExpensesWithArgs(ctx, query, method)
}

func (r *expenseRepository) Update(ctx context.Context, expense *entity.Expense) error {
	query := `
		UPDATE expenses
		SET description = $1, total_amount = $2, expense_type = $3,
		    installments = $4, installment_amount = $5, expense_date = $6,
		    end_date = $7, payment_method = $8, tag_id = $9,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $10
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		expense.Description,
		expense.TotalAmount,
		expense.ExpenseType,
		expense.Installments,
		nullableFloat(expense.InstallmentAmount),
		expense.ExpenseDate,
		nullableTime(expense.EndDate),
		expense.PaymentMethod,
		nullableInt64(expense.TagID),
		expense.ID,
	)

	if err != nil {
		return fmt.Errorf("erro ao atualizar despesa: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrExpenseNotFound
	}

	return nil
}

func (r *expenseRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM expenses WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("erro ao deletar despesa: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrExpenseNotFound
	}

	return nil
}

func (r *expenseRepository) GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error) {
	query := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM expenses
		WHERE expense_date >= $1 AND expense_date <= $2
	`

	var total float64
	err := r.db.QueryRowContext(ctx, query, startDate, endDate).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("erro ao calcular total de despesas: %w", err)
	}

	return total, nil
}

func (r *expenseRepository) GetTotalByPaymentMethod(ctx context.Context, method entity.PaymentMethod, startDate, endDate time.Time) (float64, error) {
	query := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM expenses
		WHERE payment_method = $1 AND expense_date >= $2 AND expense_date <= $3
	`

	var total float64
	err := r.db.QueryRowContext(ctx, query, method, startDate, endDate).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("erro ao calcular total por forma de pagamento: %w", err)
	}

	return total, nil
}

func (r *expenseRepository) queryExpenses(ctx context.Context, query string) ([]*entity.Expense, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar despesas: %w", err)
	}
	defer rows.Close()

	return r.scanExpenses(rows)
}

func (r *expenseRepository) queryExpensesWithArgs(ctx context.Context, query string, args ...interface{}) ([]*entity.Expense, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar despesas: %w", err)
	}
	defer rows.Close()

	return r.scanExpenses(rows)
}

func (r *expenseRepository) scanExpenses(rows *sql.Rows) ([]*entity.Expense, error) {
	var expenses []*entity.Expense

	for rows.Next() {
		expense := &entity.Expense{}
		var tagIDInt sql.NullInt64
		var tagName, tagTypeStr, tagColor sql.NullString

		err := rows.Scan(
			&expense.ID,
			&expense.Description,
			&expense.TotalAmount,
			&expense.ExpenseType,
			&expense.Installments,
			&expense.InstallmentAmount,
			&expense.ExpenseDate,
			&expense.EndDate,
			&expense.PaymentMethod,
			&expense.TagID,
			&expense.CreatedAt,
			&expense.UpdatedAt,
			&tagIDInt,
			&tagName,
			&tagTypeStr,
			&tagColor,
		)

		if err != nil {
			return nil, fmt.Errorf("erro ao escanear despesa: %w", err)
		}

		if tagIDInt.Valid {
			expense.Tag = &entity.Tag{
				ID:    tagIDInt.Int64,
				Name:  tagName.String,
				Type:  entity.TagType(tagTypeStr.String),
				Color: tagColor.String,
			}
		}

		expenses = append(expenses, expense)
	}

	return expenses, nil
}
