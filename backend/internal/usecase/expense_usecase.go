package usecase

import (
	"context"
	"finance-manager/internal/entity"
	"finance-manager/internal/repository"
	"time"
)

// ExpenseUseCase interface
type ExpenseUseCase interface {
	Create(ctx context.Context, expense *entity.Expense) error
	GetByID(ctx context.Context, id int64) (*entity.Expense, error)
	GetAll(ctx context.Context) ([]*entity.Expense, error)
	GetByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Expense, error)
	Update(ctx context.Context, expense *entity.Expense) error
	Delete(ctx context.Context, id int64) error
	GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error)
}

type expenseUseCase struct {
	expenseRepo repository.ExpenseRepository
}

func NewExpenseUseCase(expenseRepo repository.ExpenseRepository) ExpenseUseCase {
	return &expenseUseCase{expenseRepo: expenseRepo}
}

func (uc *expenseUseCase) Create(ctx context.Context, expense *entity.Expense) error {
	// Validar entidade
	if err := expense.Validate(); err != nil {
		return err
	}

	// Calcular valor da parcela se for parcelado
	if expense.ExpenseType == entity.ExpenseTypeInstallment {
		expense.CalculateInstallmentAmount()
	}

	return uc.expenseRepo.Create(ctx, expense)
}

func (uc *expenseUseCase) GetByID(ctx context.Context, id int64) (*entity.Expense, error) {
	return uc.expenseRepo.FindByID(ctx, id)
}

func (uc *expenseUseCase) GetAll(ctx context.Context) ([]*entity.Expense, error) {
	return uc.expenseRepo.FindAll(ctx)
}

func (uc *expenseUseCase) GetByPeriod(ctx context.Context, startDate, endDate time.Time) ([]*entity.Expense, error) {
	return uc.expenseRepo.FindByPeriod(ctx, startDate, endDate)
}

func (uc *expenseUseCase) Update(ctx context.Context, expense *entity.Expense) error {
	if err := expense.Validate(); err != nil {
		return err
	}

	if expense.ExpenseType == entity.ExpenseTypeInstallment {
		expense.CalculateInstallmentAmount()
	}

	return uc.expenseRepo.Update(ctx, expense)
}

func (uc *expenseUseCase) Delete(ctx context.Context, id int64) error {
	return uc.expenseRepo.Delete(ctx, id)
}

func (uc *expenseUseCase) GetTotalByPeriod(ctx context.Context, startDate, endDate time.Time) (float64, error) {
	return uc.expenseRepo.GetTotalByPeriod(ctx, startDate, endDate)
}
