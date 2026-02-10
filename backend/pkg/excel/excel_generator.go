package excel

import (
	"fmt"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExpenseData representa dados de despesa para o Excel
type ExpenseData struct {
	Description   string
	Amount        float64
	Date          time.Time
	Type          string
	PaymentMethod string
	Tag           string
}

// IncomeData representa dados de entrada para o Excel
type IncomeData struct {
	Description string
	Amount      float64
	Date        time.Time
	Type        string
	Tag         string
}

// StatementData representa um extrato completo
type StatementData struct {
	Period          string
	TotalIncome     float64
	TotalExpense    float64
	Balance         float64
	Expenses        []ExpenseData
	Incomes         []IncomeData
	ExpensesByTag   map[string]float64
	IncomesByTag    map[string]float64
}

// ExcelGenerator gera arquivos Excel
type ExcelGenerator struct{}

// NewExcelGenerator cria uma nova instância do gerador
func NewExcelGenerator() *ExcelGenerator {
	return &ExcelGenerator{}
}

// GenerateStatement gera um extrato em formato Excel
func (g *ExcelGenerator) GenerateStatement(data *StatementData) (*excelize.File, error) {
	f := excelize.NewFile()

	// Criar aba de resumo
	if err := g.createSummarySheet(f, data); err != nil {
		return nil, err
	}

	// Criar aba de despesas
	if err := g.createExpensesSheet(f, data.Expenses); err != nil {
		return nil, err
	}

	// Criar aba de entradas
	if err := g.createIncomesSheet(f, data.Incomes); err != nil {
		return nil, err
	}

	// Criar aba de análise por tags
	if err := g.createTagAnalysisSheet(f, data); err != nil {
		return nil, err
	}

	// Definir aba ativa como resumo
	f.SetActiveSheet(0)

	return f, nil
}

// createSummarySheet cria a aba de resumo
func (g *ExcelGenerator) createSummarySheet(f *excelize.File, data *StatementData) error {
	sheetName := "Resumo"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	// Cabeçalho
	f.SetCellValue(sheetName, "A1", "EXTRATO FINANCEIRO")
	f.SetCellValue(sheetName, "A2", "Período:")
	f.SetCellValue(sheetName, "B2", data.Period)

	// Estilo do cabeçalho
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 16},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	f.SetCellStyle(sheetName, "A1", "B1", headerStyle)

	// Resumo financeiro
	f.SetCellValue(sheetName, "A4", "Total de Entradas")
	f.SetCellValue(sheetName, "B4", data.TotalIncome)

	f.SetCellValue(sheetName, "A5", "Total de Despesas")
	f.SetCellValue(sheetName, "B5", data.TotalExpense)

	f.SetCellValue(sheetName, "A6", "Saldo")
	f.SetCellValue(sheetName, "B6", data.Balance)

	// Formatar como moeda
	currencyStyle, _ := f.NewStyle(&excelize.Style{
		NumFmt: 4, // Formato de moeda
	})
	f.SetCellStyle(sheetName, "B4", "B6", currencyStyle)

	// Destacar saldo
	balanceStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 14},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#70AD47"}, Pattern: 1},
		NumFmt: 4,
	})
	f.SetCellStyle(sheetName, "A6", "B6", balanceStyle)

	// Ajustar largura das colunas
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 20)

	f.SetActiveSheet(index)
	return nil
}

// createExpensesSheet cria a aba de despesas
func (g *ExcelGenerator) createExpensesSheet(f *excelize.File, expenses []ExpenseData) error {
	sheetName := "Despesas"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	// Cabeçalhos
	headers := []string{"Data", "Descrição", "Valor", "Tipo", "Forma Pagamento", "Categoria"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// Estilo do cabeçalho
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#ED7D31"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	f.SetCellStyle(sheetName, "A1", "F1", headerStyle)

	// Dados
	for i, expense := range expenses {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), expense.Date.Format("02/01/2006"))
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), expense.Description)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), expense.Amount)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), expense.Type)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), expense.PaymentMethod)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), expense.Tag)
	}

	// Formatar coluna de valores
	currencyStyle, _ := f.NewStyle(&excelize.Style{NumFmt: 4})
	f.SetCellStyle(sheetName, "C2", fmt.Sprintf("C%d", len(expenses)+1), currencyStyle)

	// Ajustar larguras
	f.SetColWidth(sheetName, "A", "A", 12)
	f.SetColWidth(sheetName, "B", "B", 35)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 18)
	f.SetColWidth(sheetName, "F", "F", 20)

	return nil
}

// createIncomesSheet cria a aba de entradas
func (g *ExcelGenerator) createIncomesSheet(f *excelize.File, incomes []IncomeData) error {
	sheetName := "Entradas"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	// Cabeçalhos
	headers := []string{"Data", "Descrição", "Valor", "Tipo", "Categoria"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}

	// Estilo do cabeçalho
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#70AD47"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	f.SetCellStyle(sheetName, "A1", "E1", headerStyle)

	// Dados
	for i, income := range incomes {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), income.Date.Format("02/01/2006"))
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), income.Description)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), income.Amount)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), income.Type)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), income.Tag)
	}

	// Formatar coluna de valores
	currencyStyle, _ := f.NewStyle(&excelize.Style{NumFmt: 4})
	f.SetCellStyle(sheetName, "C2", fmt.Sprintf("C%d", len(incomes)+1), currencyStyle)

	// Ajustar larguras
	f.SetColWidth(sheetName, "A", "A", 12)
	f.SetColWidth(sheetName, "B", "B", 35)
	f.SetColWidth(sheetName, "C", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 15)
	f.SetColWidth(sheetName, "E", "E", 20)

	return nil
}

// createTagAnalysisSheet cria análise por categorias
func (g *ExcelGenerator) createTagAnalysisSheet(f *excelize.File, data *StatementData) error {
	sheetName := "Análise por Categoria"
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	// Despesas por tag
	f.SetCellValue(sheetName, "A1", "Despesas por Categoria")
	f.SetCellValue(sheetName, "A2", "Categoria")
	f.SetCellValue(sheetName, "B2", "Valor")

	row := 3
	for tag, amount := range data.ExpensesByTag {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), tag)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), amount)
		row++
	}

	// Entradas por tag
	row += 2
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Entradas por Categoria")
	row++
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Categoria")
	f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "Valor")
	row++

	for tag, amount := range data.IncomesByTag {
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), tag)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), amount)
		row++
	}

	// Ajustar larguras
	f.SetColWidth(sheetName, "A", "A", 25)
	f.SetColWidth(sheetName, "B", "B", 20)

	return nil
}
