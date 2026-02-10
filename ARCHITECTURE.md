# 🏛️ Arquitetura do Sistema Financeiro

## Visão Geral Arquitetural

Este documento descreve as decisões arquiteturais, fluxos de dados e padrões utilizados no sistema de gerenciamento financeiro pessoal.

---

## 📐 Princípios Arquiteturais

### 1. Clean Architecture

O backend segue os princípios da Clean Architecture:

```
┌─────────────────────────────────────────────────┐
│              External Interfaces                │
│         (HTTP, Database, Files, etc.)           │
└─────────────────┬───────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────┐
│            Interface Adapters                   │
│        (Handlers, DTOs, Repositories)           │
└─────────────────┬───────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────┐
│             Use Cases Layer                     │
│         (Business Rules, Usecases)              │
└─────────────────┬───────────────────────────────┘
                  │
┌─────────────────▼───────────────────────────────┐
│             Entities Layer                      │
│        (Domain Models, Business Logic)          │
└─────────────────────────────────────────────────┘
```

**Benefícios:**
- Independência de frameworks
- Testabilidade
- Manutenibilidade
- Separação clara de responsabilidades

### 2. Separação Frontend/Backend

O monorepo mantém backend e frontend totalmente separados:

```
Frontend (React)         Backend (Go)          Database (PostgreSQL)
     │                        │                        │
     │   HTTP/JSON           │   SQL Queries          │
     ├───────────────────────►├───────────────────────►│
     │                        │                        │
     │   JSON Response        │   Result Set           │
     ◄───────────────────────┤◄───────────────────────┤
```

**Responsabilidades:**
- **Frontend**: Apresentação, UX, validações básicas
- **Backend**: Regras de negócio, validações complexas, persistência
- **Database**: Armazenamento, integridade, queries otimizadas

---

## 🔄 Fluxo de Dados

### Exemplo: Criar uma Despesa

```
┌──────────┐       ┌──────────┐       ┌──────────┐       ┌──────────┐       ┌──────────┐
│  User    │       │ Frontend │       │ Handler  │       │ UseCase  │       │Repository│
└────┬─────┘       └────┬─────┘       └────┬─────┘       └────┬─────┘       └────┬─────┘
     │                  │                  │                  │                  │
     │ Preenche form    │                  │                  │                  │
     ├─────────────────►│                  │                  │                  │
     │                  │                  │                  │                  │
     │                  │ POST /expenses   │                  │                  │
     │                  ├─────────────────►│                  │                  │
     │                  │                  │                  │                  │
     │                  │                  │ Validate DTO     │                  │
     │                  │                  ├──────────────┐   │                  │
     │                  │                  │              │   │                  │
     │                  │                  │◄─────────────┘   │                  │
     │                  │                  │                  │                  │
     │                  │                  │ Create UseCase   │                  │
     │                  │                  ├─────────────────►│                  │
     │                  │                  │                  │                  │
     │                  │                  │                  │ Validate Entity  │
     │                  │                  │                  ├──────────────┐   │
     │                  │                  │                  │              │   │
     │                  │                  │                  │◄─────────────┘   │
     │                  │                  │                  │                  │
     │                  │                  │                  │ Calculate        │
     │                  │                  │                  ├──────────────┐   │
     │                  │                  │                  │              │   │
     │                  │                  │                  │◄─────────────┘   │
     │                  │                  │                  │                  │
     │                  │                  │                  │ Save to DB       │
     │                  │                  │                  ├─────────────────►│
     │                  │                  │                  │                  │
     │                  │                  │                  │                  │ INSERT
     │                  │                  │                  │                  ├────►DB
     │                  │                  │                  │                  │
     │                  │                  │                  │ Expense Created  │
     │                  │                  │                  │◄─────────────────┤
     │                  │                  │ Success          │                  │
     │                  │                  │◄─────────────────┤                  │
     │                  │ 201 Created      │                  │                  │
     │                  │◄─────────────────┤                  │                  │
     │ Success Message  │                  │                  │                  │
     │◄─────────────────┤                  │                  │                  │
     │                  │                  │                  │                  │
```

---

## 🗄️ Modelagem de Dados

### Entidades Principais

#### 1. Tag (Categoria)
- **Propósito**: Categorização de entradas e despesas
- **Relacionamentos**: 1:N com Incomes e Expenses
- **Validações**: Nome único por tipo

#### 2. Income (Entrada)
- **Tipos**: RECURRING, ONE_TIME, INSTALLMENT
- **Relacionamentos**: N:1 com Tag
- **Trigger**: Cria histórico de parcelamentos automaticamente

#### 3. Expense (Despesa)
- **Tipos**: FIXED, ONE_TIME, INSTALLMENT
- **Formas de Pagamento**: 6 opções (Cartão, Dinheiro, PIX, etc.)
- **Relacionamentos**: N:1 com Tag
- **Trigger**: Cria histórico de parcelamentos automaticamente

#### 4. FinancialGoal (Objetivo)
- **Tipos**: MONTHLY, ANNUAL, CUSTOM
- **Status**: ACTIVE, COMPLETED, CANCELLED
- **Cálculos**: Progresso, valor restante, percentual

#### 5. InstallmentHistory (Histórico de Parcelamentos)
- **Propósito**: Rastrear cada parcela individual
- **Relacionamentos**: Polimórfico com Incomes e Expenses
- **Status**: PENDING, PAID, CANCELLED

### Views Materializadas

```sql
-- Saldo Mensal Consolidado
monthly_balance
  - month
  - total_income
  - total_expense
  - balance

-- Despesas por Tag
expenses_by_tag
  - tag_name
  - color
  - month
  - total_amount

-- Entradas por Tag
incomes_by_tag
  - tag_name
  - color
  - month
  - total_amount
```

---

## 🔐 Segurança

### Validações em Camadas

1. **Frontend**: Validação de formulários (React Hook Form)
2. **DTO**: Validação de tipos e formatos (Gin binding)
3. **Entity**: Validação de regras de negócio
4. **Database**: Constraints e checks SQL

### Prevenção de Vulnerabilidades

- **SQL Injection**: Uso de prepared statements
- **XSS**: Sanitização no frontend
- **CORS**: Configuração restrita
- **Input Validation**: Múltiplas camadas

---

## 📊 Performance

### Backend

```go
// Uso de prepared statements
stmt, _ := db.Prepare("SELECT * FROM expenses WHERE id = $1")
defer stmt.Close()

// Paginação
LIMIT $1 OFFSET $2

// Índices estratégicos
CREATE INDEX idx_expenses_date ON expenses(expense_date);
```

### Frontend

```typescript
// Code splitting
const Dashboard = lazy(() => import('./pages/Dashboard'));

// Memoization
const memoizedValue = useMemo(() => calculateTotal(data), [data]);

// React Query para cache
const { data } = useQuery('expenses', fetchExpenses, {
  staleTime: 5 * 60 * 1000 // 5 minutos
});
```

### Database

- **Índices**: Em todas as chaves estrangeiras e campos de filtro
- **Views**: Pré-calculadas para queries complexas
- **Triggers**: Otimizados para inserções

---

## 🧪 Testabilidade

### Backend

```go
// Interface para fácil mock
type ExpenseRepository interface {
    Create(ctx context.Context, expense *entity.Expense) error
    // ...
}

// Testes unitários
func TestCreateExpense(t *testing.T) {
    mockRepo := &MockExpenseRepository{}
    usecase := NewExpenseUseCase(mockRepo)
    // ...
}
```

### Frontend

```typescript
// Componentes puros
export const ExpenseCard: React.FC<ExpenseCardProps> = ({ expense }) => {
    // Sem lógica, apenas apresentação
}

// Custom hooks testáveis
export const useExpenses = () => {
    // Lógica isolada
}
```

---

## 📦 Geração de Excel

### Estratégia

```go
// 1. Buscar dados do período
expenses := repository.FindByPeriod(startDate, endDate)
incomes := repository.FindByPeriod(startDate, endDate)

// 2. Agregar por categorias
expensesByTag := aggregateByTag(expenses)
incomesByTag := aggregateByTag(incomes)

// 3. Criar arquivo Excel
file := excelize.NewFile()

// 4. Criar múltiplas abas
createSummarySheet(file, data)
createExpensesSheet(file, expenses)
createIncomesSheet(file, incomes)
createTagAnalysisSheet(file, expensesByTag, incomesByTag)

// 5. Aplicar estilos
applyStyles(file)

// 6. Retornar como stream
return file.Write(w)
```

### Estrutura do Excel

```
Extrato.xlsx
├── Resumo
│   ├── Total Entradas: R$ X
│   ├── Total Despesas: R$ Y
│   └── Saldo: R$ Z
├── Despesas
│   └── [Tabela com todas as despesas]
├── Entradas
│   └── [Tabela com todas as entradas]
└── Análise por Categoria
    ├── Despesas por Tag (gráfico)
    └── Entradas por Tag (gráfico)
```

---

## 🔮 Simulação Financeira

### Algoritmo

```go
func (uc *simulationUseCase) SimulateInstallment(simulation *FinancialSimulation) (*SimulationImpact, error) {
    impact := &SimulationImpact{}

    // Para cada mês afetado
    for month := 0; month < simulation.Installments; month++ {
        currentMonth := simulation.StartMonth.AddDate(0, month, 0)

        // Buscar dados existentes do mês
        income := repository.GetTotalByMonth(currentMonth)
        expense := repository.GetTotalByMonth(currentMonth)

        // Calcular impacto
        newExpense := expense + simulation.InstallmentAmount
        balance := income - newExpense
        savingsReduced := (income - expense) - balance

        // Registrar impacto do mês
        impact.MonthlyImpact = append(impact.MonthlyImpact, MonthlyImpact{
            Month: currentMonth,
            Balance: balance,
            SavingsReduced: savingsReduced,
        })

        // Atualizar métricas
        if balance < impact.WorstMonthBalance {
            impact.WorstMonthBalance = balance
        }
    }

    // Determinar nível de risco
    if impact.WorstMonthBalance < 0 {
        impact.RiskLevel = "RISK"
    } else if impact.WorstMonthBalance < 500 {
        impact.RiskLevel = "ATTENTION"
    } else {
        impact.RiskLevel = "OK"
    }

    return impact, nil
}
```

---

## 🚀 Escalabilidade

### Horizontal

```yaml
# Múltiplas instâncias do backend
services:
  backend:
    deploy:
      replicas: 3

  # Load balancer
  nginx:
    image: nginx
    depends_on:
      - backend
```

### Vertical

- Otimização de queries
- Cache em memória (Redis)
- Connection pooling no banco

### Melhorias Futuras

- [ ] Implementar cache Redis
- [ ] Message queue para tarefas assíncronas
- [ ] CDN para assets estáticos
- [ ] Database read replicas

---

## 📈 Monitoramento

### Métricas Importantes

```go
// Latência de requests
histogram.Observe(duration.Seconds())

// Taxa de erros
errorCounter.Inc()

// Usuários ativos
activeUsers.Set(count)
```

### Logging

```go
log.WithFields(log.Fields{
    "user_id": userID,
    "action": "create_expense",
    "amount": expense.TotalAmount,
}).Info("Expense created successfully")
```

---

## 🔄 CI/CD Pipeline Sugerido

```yaml
# .github/workflows/main.yml
name: CI/CD

on: [push, pull_request]

jobs:
  backend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Setup Go
        uses: actions/setup-go@v2
      - name: Run tests
        run: cd backend && go test ./...

  frontend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - name: Setup Node
        uses: actions/setup-node@v2
      - name: Run tests
        run: cd frontend && npm test

  deploy:
    needs: [backend-tests, frontend-tests]
    runs-on: ubuntu-latest
    steps:
      - name: Deploy to production
        run: docker-compose up -d
```

---

## 💡 Decisões Técnicas

### Por que Go no Backend?

- Performance superior
- Concorrência nativa (goroutines)
- Compilação estática
- Baixo consumo de memória
- Excelente para APIs REST

### Por que React no Frontend?

- Ecossistema maduro
- Component-based architecture
- Virtual DOM para performance
- Grande comunidade
- Fácil integração com bibliotecas

### Por que PostgreSQL?

- ACID compliant
- Suporte a JSON (para futuras extensões)
- Triggers e procedures
- Views materializadas
- Open source e robusto

### Por que Monorepo?

- Versionamento unificado
- Facilita refatorações
- Compartilhamento de tipos (futuramente)
- Deploy simplificado

---

## 📚 Referências

- [Clean Architecture - Robert C. Martin](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Golang Project Layout](https://github.com/golang-standards/project-layout)
- [React Best Practices](https://react.dev/learn)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)

---

**Documento mantido e atualizado pela equipe de desenvolvimento**
