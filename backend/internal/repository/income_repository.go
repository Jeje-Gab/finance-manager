package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"finance-manager/internal/entity"
)

// IncomeRepository interface define operações para entradas
type IncomeRepository interface {
	Create(ctx context.Context, income *entity.Income) error
	FindByID(ctx context.Context, id int64) (*entity.Income, error)
	FindAll(ctx context.Context) ([]*entity.Income, error)
	FindByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Income, error)
	FindByType(ctx context.Context, incomeType entity.IncomeType) ([]*entity.Income, error)
	Update(ctx context.Context, income *entity.Income) error
	Delete(ctx context.Context, id int64) error
	GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error)
}

type incomeRepository struct {
	db *sql.DB
}

func NewIncomeRepository(db *sql.DB) IncomeRepository {
	return &incomeRepository{db: db}
}

func (r *incomeRepository) Create(ctx context.Context, income *entity.Income) error {
	query := `
		INSERT INTO incomes (
			description, total_amount, income_type, installments,
			installment_amount, start_date, end_date, tag_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		income.Description,
		income.TotalAmount,
		income.IncomeType,
		income.Installments,
		nullableFloat(income.InstallmentAmount),
		income.StartDate,
		nullableTime(income.EndDate),
		nullableInt64(income.TagID),
	).Scan(&income.ID, &income.CreatedAt, &income.UpdatedAt)

	if err != nil {
		return fmt.Errorf("erro ao criar entrada: %w", err)
	}

	return nil
}

func (r *incomeRepository) FindByID(ctx context.Context, id int64) (*entity.Income, error) {
	query := `
		SELECT i.id, i.description, i.total_amount, i.income_type, i.installments,
		       i.installment_amount, i.start_date, i.end_date, i.tag_id,
		       i.created_at, i.updated_at,
		       t.id, t.name, t.type, t.color
		FROM incomes i
		LEFT JOIN tags t ON i.tag_id = t.id
		WHERE i.id = $1
	`

	income := &entity.Income{}
	var tagIDInt sql.NullInt64
	var tagName, tagTypeStr, tagColor sql.NullString

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&income.ID,
		&income.Description,
		&income.TotalAmount,
		&income.IncomeType,
		&income.Installments,
		&income.InstallmentAmount,
		&income.StartDate,
		&income.EndDate,
		&income.TagID,
		&income.CreatedAt,
		&income.UpdatedAt,
		&tagIDInt,
		&tagName,
		&tagTypeStr,
		&tagColor,
	)

	if err == sql.ErrNoRows {
		return nil, entity.ErrIncomeNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("erro ao buscar entrada: %w", err)
	}

	// Carregar tag se existir
	if tagIDInt.Valid {
		income.Tag = &entity.Tag{
			ID:    tagIDInt.Int64,
			Name:  tagName.String,
			Type:  entity.TagType(tagTypeStr.String),
			Color: tagColor.String,
		}
	}

	return income, nil
}

func (r *incomeRepository) FindAll(ctx context.Context) ([]*entity.Income, error) {
	query := `
		SELECT i.id, i.description, i.total_amount, i.income_type, i.installments,
		       i.installment_amount, i.start_date, i.end_date, i.tag_id,
		       i.created_at, i.updated_at,
		       t.id, t.name, t.type, t.color
		FROM incomes i
		LEFT JOIN tags t ON i.tag_id = t.id
		ORDER BY i.start_date DESC
	`

	return r.queryIncomes(ctx, query)
}

func (r *incomeRepository) FindByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Income, error) {
	query := `
		SELECT i.id, i.description, i.total_amount, i.income_type, i.installments,
		       i.installment_amount, i.start_date, i.end_date, i.tag_id,
		       i.created_at, i.updated_at,
		       t.id, t.name, t.type, t.color
		FROM incomes i
		LEFT JOIN tags t ON i.tag_id = t.id
		WHERE i.start_date >= $1 AND i.start_date <= $2
		ORDER BY i.start_date DESC
	`

	return r.queryIncomesWithArgs(ctx, query, startDate, endDate)
}

func (r *incomeRepository) FindByType(ctx context.Context, incomeType entity.IncomeType) ([]*entity.Income, error) {
	query := `
		SELECT i.id, i.description, i.total_amount, i.income_type, i.installments,
		       i.installment_amount, i.start_date, i.end_date, i.tag_id,
		       i.created_at, i.updated_at,
		       t.id, t.name, t.type, t.color
		FROM incomes i
		LEFT JOIN tags t ON i.tag_id = t.id
		WHERE i.income_type = $1
		ORDER BY i.start_date DESC
	`

	return r.queryIncomesWithArgs(ctx, query, incomeType)
}

func (r *incomeRepository) Update(ctx context.Context, income *entity.Income) error {
	query := `
		UPDATE incomes
		SET description = $1, total_amount = $2, income_type = $3,
		    installments = $4, installment_amount = $5, start_date = $6,
		    end_date = $7, tag_id = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		income.Description,
		income.TotalAmount,
		income.IncomeType,
		income.Installments,
		nullableFloat(income.InstallmentAmount),
		income.StartDate,
		nullableTime(income.EndDate),
		nullableInt64(income.TagID),
		income.ID,
	)

	if err != nil {
		return fmt.Errorf("erro ao atualizar entrada: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrIncomeNotFound
	}

	return nil
}

func (r *incomeRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM incomes WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("erro ao deletar entrada: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("erro ao verificar linhas afetadas: %w", err)
	}

	if rowsAffected == 0 {
		return entity.ErrIncomeNotFound
	}

	return nil
}

func (r *incomeRepository) GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error) {
	query := `
		SELECT COALESCE(SUM(total_amount), 0)
		FROM incomes
		WHERE start_date >= $1 AND start_date <= $2
	`

	var total float64
	err := r.db.QueryRowContext(ctx, query, startDate, endDate).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("erro ao calcular total de entradas: %w", err)
	}

	return total, nil
}

// Funções auxiliares
func (r *incomeRepository) queryIncomes(ctx context.Context, query string) ([]*entity.Income, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar entradas: %w", err)
	}
	defer rows.Close()

	return r.scanIncomes(rows)
}

func (r *incomeRepository) queryIncomesWithArgs(ctx context.Context, query string, args ...interface{}) ([]*entity.Income, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar entradas: %w", err)
	}
	defer rows.Close()

	return r.scanIncomes(rows)
}

func (r *incomeRepository) scanIncomes(rows *sql.Rows) ([]*entity.Income, error) {
	var incomes []*entity.Income

	for rows.Next() {
		income := &entity.Income{}
		var tagIDInt sql.NullInt64
		var tagName, tagTypeStr, tagColor sql.NullString

		err := rows.Scan(
			&income.ID,
			&income.Description,
			&income.TotalAmount,
			&income.IncomeType,
			&income.Installments,
			&income.InstallmentAmount,
			&income.StartDate,
			&income.EndDate,
			&income.TagID,
			&income.CreatedAt,
			&income.UpdatedAt,
			&tagIDInt,
			&tagName,
			&tagTypeStr,
			&tagColor,
		)

		if err != nil {
			return nil, fmt.Errorf("erro ao escanear entrada: %w", err)
		}

		if tagIDInt.Valid {
			income.Tag = &entity.Tag{
				ID:    tagIDInt.Int64,
				Name:  tagName.String,
				Type:  entity.TagType(tagTypeStr.String),
				Color: tagColor.String,
			}
		}

		incomes = append(incomes, income)
	}

	return incomes, nil
}

// Funções helper para valores nullable
func nullableFloat(f float64) sql.NullFloat64 {
	if f == 0 {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: f, Valid: true}
}

func nullableTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{Valid: false}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func nullableInt64(i *int64) sql.NullInt64 {
	if i == nil {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: *i, Valid: true}
}
