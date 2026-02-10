package usecase

import (
	"context"
	"finance-manager/internal/entity"
	"finance-manager/internal/repository"
)

// SimulationUseCase interface
type SimulationUseCase interface {
	SimulateInstallment(ctx context.Context, simulation *entity.FinancialSimulation) (*entity.SimulationImpact, error)
}

type simulationUseCase struct {
	dashboardRepo repository.DashboardRepository
	expenseRepo   repository.ExpenseRepository
	incomeRepo    repository.IncomeRepository
}

func NewSimulationUseCase(
	dashboardRepo repository.DashboardRepository,
	expenseRepo repository.ExpenseRepository,
	incomeRepo repository.IncomeRepository,
) SimulationUseCase {
	return &simulationUseCase{
		dashboardRepo: dashboardRepo,
		expenseRepo:   expenseRepo,
		incomeRepo:    incomeRepo,
	}
}

// SimulateInstallment simula o impacto de uma nova despesa parcelada
func (uc *simulationUseCase) SimulateInstallment(
	ctx context.Context,
	simulation *entity.FinancialSimulation,
) (*entity.SimulationImpact, error) {

	if err := simulation.Validate(); err != nil {
		return nil, err
	}

	simulation.CalculateInstallmentAmount()

	impact := &entity.SimulationImpact{
		MonthlyImpact:  []entity.MonthlyImpact{},
		AffectedMonths: simulation.Installments,
	}

	totalSavingsReduced := 0.0
	worstBalance := 999999999.0

	// Simular cada mês afetado
	for i := 0; i < simulation.Installments; i++ {
		currentMonth := simulation.StartMonth.AddDate(0, i, 0)
		monthEnd := currentMonth.AddDate(0, 1, -1)

		// Buscar entradas e despesas existentes para o mês
		totalIncome, _ := uc.incomeRepo.GetTotalByPeriod(ctx, currentMonth, monthEnd)
		totalExpense, _ := uc.expenseRepo.GetTotalByPeriod(ctx, currentMonth, monthEnd)

		newTotalExpense := totalExpense + simulation.InstallmentAmount
		balance := totalIncome - newTotalExpense
		savingsReduced := totalIncome - totalExpense - balance

		monthlyImpact := entity.MonthlyImpact{
			Month:           currentMonth.Format("2006-01"),
			ExpectedIncome:  totalIncome,
			ExpectedExpense: totalExpense,
			NewExpense:      simulation.InstallmentAmount,
			TotalExpense:    newTotalExpense,
			Balance:         balance,
			SavingsReduced:  savingsReduced,
		}

		impact.MonthlyImpact = append(impact.MonthlyImpact, monthlyImpact)
		totalSavingsReduced += savingsReduced

		if balance < worstBalance {
			worstBalance = balance
		}
	}

	impact.TotalImpact = simulation.TotalAmount
	impact.AverageSavings = totalSavingsReduced / float64(simulation.Installments)
	impact.WorstMonthBalance = worstBalance

	// Determinar nível de risco
	if worstBalance < 0 {
		impact.RiskLevel = "RISK"
	} else if worstBalance < 500 {
		impact.RiskLevel = "ATTENTION"
	} else {
		impact.RiskLevel = "OK"
	}

	return impact, nil
}
