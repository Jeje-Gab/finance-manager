# 💰 Sistema de Gerenciamento Financeiro Pessoal

Sistema completo e profissional para controle de finanças pessoais, desenvolvido com arquitetura monorepo, backend em Go e frontend em React.

## 📋 Índice

- [Visão Geral](#visão-geral)
- [Funcionalidades](#funcionalidades)
- [Arquitetura](#arquitetura)
- [Stack Tecnológica](#stack-tecnológica)
- [Estrutura do Projeto](#estrutura-do-projeto)
- [Instalação](#instalação)
- [Como Usar](#como-usar)
- [API Endpoints](#api-endpoints)
- [Banco de Dados](#banco-de-dados)

---

## 🎯 Visão Geral

O **Finance Manager** é uma aplicação web completa para gerenciamento financeiro pessoal que permite:

- Controle detalhado de entradas e despesas
- Gerenciamento de parcelamentos
- Criação e acompanhamento de metas financeiras
- Dashboards visuais e interativos
- Simulação de impacto de novas despesas
- Exportação de extratos em Excel

---

## ✨ Funcionalidades

### 📈 Entradas (Receitas)

- **Entradas Recorrentes**: Salário, aluguéis recebidos, etc.
- **Entradas Pontuais**: Bônus, prêmios, vendas avulsas
- **Entradas Parceladas**: Pagamentos em parcelas

### 💸 Despesas

- **Despesas Fixas**: Aluguel, internet, academia
- **Despesas Pontuais**: Mercado, gasolina, farmácia
- **Despesas Parceladas**: Compras parceladas no cartão

### 🏷️ Tags/Categorias

- Categorização customizada para entradas e despesas
- Cores personalizadas para melhor visualização
- Base para relatórios e gráficos

### 🎯 Objetivos Financeiros

- Criação de metas mensais, anuais ou customizadas
- Acompanhamento de progresso
- Visualização de valores economizados

### 📊 Dashboard

- **Resumo Financeiro**: Total de entradas, despesas e saldo
- **Gráficos Interativos**:
  - Gastos por categoria (pizza)
  - Entradas por categoria
  - Evolução mensal (linha)
- **Análise de Cartão de Crédito**
- **Próximos Parcelamentos**

### 🔮 Simulação Financeira

- Simular impacto de novas despesas parceladas
- Análise de:
  - Impacto mensal
  - Redução de economia
  - Pior mês de saldo
  - Nível de risco (OK / ATENÇÃO / RISCO)

### 📑 Exportação

- Geração de extratos em Excel (.xlsx)
- Múltiplas abas:
  - Resumo geral
  - Listagem de despesas
  - Listagem de entradas
  - Análise por categorias

---

## 🏗️ Arquitetura

O projeto segue **Clean Architecture** e princípios **SOLID**:

### Backend (Go)

```
backend/
├── cmd/api/          # Ponto de entrada da aplicação
├── internal/
│   ├── entity/       # Entidades de domínio
│   ├── repository/   # Acesso a dados (PostgreSQL)
│   ├── usecase/      # Regras de negócio
│   ├── handler/      # HTTP handlers (Gin)
│   └── dto/          # Data Transfer Objects
├── pkg/
│   └── excel/        # Geração de arquivos Excel
├── config/           # Configurações
└── migrations/       # Migrations SQL
```

### Frontend (React)

```
frontend/
├── src/
│   ├── pages/        # Páginas da aplicação
│   ├── components/   # Componentes reutilizáveis
│   ├── services/     # Chamadas à API
│   ├── hooks/        # Custom hooks
│   ├── utils/        # Funções utilitárias
│   └── styles/       # Estilos globais
└── public/           # Arquivos estáticos
```

### Comunicação

```
┌─────────────┐      HTTP/JSON      ┌─────────────┐
│   Frontend  │ ◄─────────────────► │   Backend   │
│   (React)   │     REST API        │     (Go)    │
└─────────────┘                     └─────────────┘
                                            │
                                            ▼
                                    ┌─────────────┐
                                    │ PostgreSQL  │
                                    └─────────────┘
```

---

## 🛠️ Stack Tecnológica

### Backend
- **Linguagem**: Go 1.21+
- **Framework Web**: Gin
- **Banco de Dados**: PostgreSQL 15
- **Driver**: lib/pq
- **Excel**: excelize v2

### Frontend
- **Framework**: React 18
- **Build Tool**: Vite
- **HTTP Client**: Axios
- **Gráficos**: Recharts
- **Roteamento**: React Router DOM
- **Formulários**: React Hook Form
- **State Management**: Zustand
- **Styling**: TailwindCSS

### DevOps
- **Containerização**: Docker & Docker Compose
- **Servidor Web**: Nginx (frontend)

---

## 📁 Estrutura do Projeto

```
finance-manager/
├── backend/
│   ├── cmd/api/main.go                 # Entry point
│   ├── internal/
│   │   ├── entity/                     # Domínio
│   │   │   ├── tag.go
│   │   │   ├── income.go
│   │   │   ├── expense.go
│   │   │   ├── financial_goal.go
│   │   │   └── errors.go
│   │   ├── repository/                 # Persistência
│   │   │   ├── tag_repository.go
│   │   │   ├── income_repository.go
│   │   │   ├── expense_repository.go
│   │   │   └── dashboard_repository.go
│   │   ├── usecase/                    # Casos de uso
│   │   │   ├── expense_usecase.go
│   │   │   └── simulation_usecase.go
│   │   ├── handler/                    # HTTP handlers
│   │   │   └── expense_handler.go
│   │   └── dto/                        # DTOs
│   │       ├── expense_dto.go
│   │       ├── income_dto.go
│   │       └── dashboard_dto.go
│   ├── pkg/excel/                      # Geração Excel
│   ├── config/config.go                # Configuração
│   ├── migrations/                     # SQL migrations
│   ├── go.mod
│   └── Dockerfile
│
├── frontend/
│   ├── src/
│   │   ├── pages/
│   │   │   └── Dashboard.tsx
│   │   ├── components/
│   │   │   └── Dashboard/
│   │   │       ├── DashboardOverview.tsx
│   │   │       ├── ExpensesPieChart.tsx
│   │   │       └── MonthlyEvolutionChart.tsx
│   │   └── services/
│   │       └── api.ts                  # Serviços API
│   ├── package.json
│   ├── nginx.conf
│   └── Dockerfile
│
├── docker-compose.yml
└── README.md
```

---

## 🚀 Instalação

### Pré-requisitos

- Docker & Docker Compose
- Go 1.21+ (para desenvolvimento local)
- Node.js 18+ (para desenvolvimento local)
- PostgreSQL 15+ (para desenvolvimento local)

### Opção 1: Docker Compose (Recomendado)

```bash
# Clone o repositório
git clone <repository-url>
cd finance-manager

# Inicie todos os serviços
docker-compose up -d

# Verifique os logs
docker-compose logs -f
```

A aplicação estará disponível em:
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Database**: localhost:5432

### Opção 2: Desenvolvimento Local

#### Backend

```bash
cd backend

# Copiar arquivo de configuração
cp .env.example .env

# Instalar dependências
go mod download

# Executar migrations
psql -U postgres -d finance_db -f migrations/001_create_initial_schema.sql

# Executar aplicação
go run cmd/api/main.go
```

#### Frontend

```bash
cd frontend

# Instalar dependências
npm install

# Executar em modo desenvolvimento
npm run dev
```

---

## 📖 Como Usar

### 1. Cadastrar Tags

Antes de começar, crie categorias para suas entradas e despesas:

```bash
POST /api/tags
{
  "name": "Alimentação",
  "type": "EXPENSE",
  "color": "#F59E0B"
}
```

### 2. Cadastrar Entradas

```bash
POST /api/incomes
{
  "description": "Salário",
  "total_amount": 5000.00,
  "income_type": "RECURRING",
  "start_date": "2024-01-01",
  "tag_id": 1
}
```

### 3. Cadastrar Despesas

```bash
POST /api/expenses
{
  "description": "Mercado",
  "total_amount": 350.00,
  "expense_type": "ONE_TIME",
  "expense_date": "2024-01-15",
  "payment_method": "DEBIT_CARD",
  "tag_id": 2
}
```

### 4. Visualizar Dashboard

Acesse http://localhost:3000 para ver:
- Resumo financeiro
- Gráficos interativos
- Evolução mensal

### 5. Simular Despesas

```bash
POST /api/simulations
{
  "simulation_name": "Compra de Notebook",
  "total_amount": 3600.00,
  "installments": 12,
  "start_month": "2024-02-01"
}
```

### 6. Exportar Extrato

```bash
GET /api/export/statement?start_date=2024-01-01&end_date=2024-01-31
```

---

## 🔌 API Endpoints

### Tags

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/tags | Listar todas as tags |
| POST | /api/tags | Criar nova tag |
| GET | /api/tags/:id | Buscar tag por ID |
| PUT | /api/tags/:id | Atualizar tag |
| DELETE | /api/tags/:id | Deletar tag |

### Entradas

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/incomes | Listar todas as entradas |
| POST | /api/incomes | Criar nova entrada |
| GET | /api/incomes/:id | Buscar entrada por ID |
| PUT | /api/incomes/:id | Atualizar entrada |
| DELETE | /api/incomes/:id | Deletar entrada |
| GET | /api/incomes/period | Buscar por período |

### Despesas

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/expenses | Listar todas as despesas |
| POST | /api/expenses | Criar nova despesa |
| GET | /api/expenses/:id | Buscar despesa por ID |
| PUT | /api/expenses/:id | Atualizar despesa |
| DELETE | /api/expenses/:id | Deletar despesa |
| GET | /api/expenses/period | Buscar por período |

### Objetivos

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/goals | Listar todos os objetivos |
| POST | /api/goals | Criar novo objetivo |
| GET | /api/goals/:id | Buscar objetivo por ID |
| PUT | /api/goals/:id | Atualizar objetivo |
| DELETE | /api/goals/:id | Deletar objetivo |

### Dashboard

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/dashboard | Dados do dashboard |

### Simulações

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| POST | /api/simulations | Simular parcelamento |

### Exportação

| Método | Endpoint | Descrição |
|--------|----------|-----------|
| GET | /api/export/statement | Exportar extrato Excel |

---

## 💾 Banco de Dados

### Principais Tabelas

#### tags
```sql
- id: SERIAL PRIMARY KEY
- name: VARCHAR(100) NOT NULL
- type: VARCHAR(20) (INCOME/EXPENSE)
- color: VARCHAR(7)
- created_at, updated_at: TIMESTAMP
```

#### incomes
```sql
- id: SERIAL PRIMARY KEY
- description: VARCHAR(255)
- total_amount: DECIMAL(12,2)
- income_type: VARCHAR(20)
- installments: INTEGER
- installment_amount: DECIMAL(12,2)
- start_date: DATE
- end_date: DATE
- tag_id: INTEGER FK
- created_at, updated_at: TIMESTAMP
```

#### expenses
```sql
- id: SERIAL PRIMARY KEY
- description: VARCHAR(255)
- total_amount: DECIMAL(12,2)
- expense_type: VARCHAR(20)
- installments: INTEGER
- installment_amount: DECIMAL(12,2)
- expense_date: DATE
- end_date: DATE
- payment_method: VARCHAR(50)
- tag_id: INTEGER FK
- created_at, updated_at: TIMESTAMP
```

#### financial_goals
```sql
- id: SERIAL PRIMARY KEY
- description: VARCHAR(255)
- target_amount: DECIMAL(12,2)
- current_amount: DECIMAL(12,2)
- goal_type: VARCHAR(20)
- start_date, end_date: DATE
- status: VARCHAR(20)
- created_at, updated_at: TIMESTAMP
```

#### installment_history
```sql
- id: SERIAL PRIMARY KEY
- entity_type: VARCHAR(20)
- entity_id: INTEGER
- installment_number: INTEGER
- installment_date: DATE
- amount: DECIMAL(12,2)
- status: VARCHAR(20)
- created_at, updated_at: TIMESTAMP
```

### Views

- **monthly_balance**: Saldo mensal consolidado
- **expenses_by_tag**: Despesas agrupadas por tag
- **incomes_by_tag**: Entradas agrupadas por tag

### Triggers

- **update_updated_at**: Atualiza timestamp automaticamente
- **create_installment_history**: Cria histórico de parcelamentos automaticamente

---

## 🎨 Design Patterns Utilizados

### Backend

- **Repository Pattern**: Abstração do acesso a dados
- **Use Case Pattern**: Encapsulamento de regras de negócio
- **DTO Pattern**: Separação entre domínio e apresentação
- **Dependency Injection**: Baixo acoplamento entre camadas

### Frontend

- **Component Pattern**: Componentização reutilizável
- **Service Pattern**: Centralização de chamadas API
- **Custom Hooks**: Lógica reutilizável
- **Container/Presenter**: Separação de lógica e apresentação

---

## 📝 Próximas Melhorias

- [ ] Autenticação e autorização (JWT)
- [ ] Multi-usuário com isolamento de dados
- [ ] Notificações de vencimentos
- [ ] Importação de extratos bancários (OFX)
- [ ] Modo escuro
- [ ] Aplicativo móvel (React Native)
- [ ] Backup automático
- [ ] Testes automatizados (unitários e integração)

---

## 📄 Licença

Este projeto é de código aberto e está sob a licença MIT.

---

## 👨‍💻 Autor

Sistema desenvolvido como exemplo de arquitetura profissional e escalável para gerenciamento financeiro pessoal.

---

**Desenvolvido com 💙 usando Go e React**
