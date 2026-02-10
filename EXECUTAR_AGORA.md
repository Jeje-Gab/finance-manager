# 🚀 Executar Finance Manager - Schema FinanceManager

## ⚡ Início Rápido (3 Passos)

### 1️⃣ Executar Migration (Criar Schema e Tabelas)

```bash
cd C:\work\selFinancial\finance-manager

# Criar schema financemanager e todas as tabelas
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

**Senha:** `1212`

**O que isso faz:**
- ✅ Cria schema `financemanager`
- ✅ Cria 6 tabelas (tags, incomes, expenses, financial_goals, installment_history, financial_simulations)
- ✅ Cria 3 views (monthly_balance, expenses_by_tag, incomes_by_tag)
- ✅ Cria 2 funções e triggers automáticos
- ✅ Insere 16 tags padrão (6 de entrada + 10 de despesa)

---

### 2️⃣ Verificar Schema (Opcional mas Recomendado)

```bash
# Verificar se tudo foi criado corretamente
psql -U postgres -d postgres -f backend/migrations/verify_schema.sql
```

**Saída esperada:**
```
1. Verificando se schema existe:
   financemanager

2. Tabelas no schema financemanager:
   expenses
   financial_goals
   financial_simulations
   incomes
   installment_history
   tags

3. Views no schema financemanager:
   expenses_by_tag
   incomes_by_tag
   monthly_balance

4. Total de tags cadastradas:
   EXPENSE | 10
   INCOME  | 6

5. Funções no schema:
   create_installment_history
   update_updated_at_column

6. Total de índices criados:
   12
```

---

### 3️⃣ Iniciar Backend

```bash
cd backend

# Iniciar servidor (já configurado para usar schema financemanager)
go run cmd/api/main.go
```

**Log esperado:**
```
✓ Conectado ao banco de dados PostgreSQL
🚀 Servidor iniciado em http://0.0.0.0:8080
📊 API Endpoints disponíveis em http://0.0.0.0:8080/api
```

---

## 🧪 Testar Funcionamento

### Teste 1: Health Check

```bash
curl http://localhost:8080/health
```

**Resposta esperada:**
```json
{"status":"ok","message":"Finance Manager API is running"}
```

### Teste 2: Listar Tags do Schema

```bash
curl http://localhost:8080/api/tags
```

**Deve retornar 16 tags** (array JSON com tags de INCOME e EXPENSE)

### Teste 3: Criar Tag no Schema

```bash
curl -X POST http://localhost:8080/api/tags -H "Content-Type: application/json" -d "{\"name\":\"Investimentos\",\"type\":\"INCOME\",\"color\":\"#10B981\"}"
```

### Teste 4: Verificar no Banco

```bash
# Conectar ao banco
psql -U postgres -d postgres

# Dentro do psql
SET search_path TO financemanager;
SELECT * FROM tags;

# Deve mostrar todas as tags no schema financemanager
\q
```

---

## 📊 Estrutura do Schema

Todas as operações agora usam o schema **`financemanager`**:

```
postgres (database)
  └── financemanager (schema)
      ├── tags
      ├── incomes
      ├── expenses
      ├── financial_goals
      ├── installment_history
      ├── financial_simulations
      ├── monthly_balance (view)
      ├── expenses_by_tag (view)
      ├── incomes_by_tag (view)
      ├── update_updated_at_column() (function)
      └── create_installment_history() (function)
```

---

## 🔧 Configuração Automática

O backend está configurado automaticamente para usar o schema `financemanager`:

**Arquivo:** `backend/config/config.go:51`

```go
func (c *Config) GetDSN() string {
    return fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s search_path=financemanager",
        // ...
    )
}
```

Todas as queries SQL serão executadas no schema `financemanager` automaticamente! 🎉

---

## ❌ Se Algo Der Errado

### Erro: "schema financemanager does not exist"

**Solução:** Execute a migration novamente

```bash
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

### Erro: "relation tags already exists"

**Solução:** Limpe e recrie o schema

```bash
# Conectar ao banco
psql -U postgres -d postgres

# Dropar schema e recriar
DROP SCHEMA IF EXISTS financemanager CASCADE;
\q

# Re-executar migration
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

### Erro: "backend não conecta ao banco"

**Solução:** Verifique as credenciais no `.env`

```bash
cat backend/.env

# Deve mostrar:
DB_HOST=localhost  # ou 127.0.0.1
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=1212
DB_NAME=postgres
```

---

## 📝 Comandos Úteis

```bash
# Ver schema atual
psql -U postgres -d postgres -c "SHOW search_path;"

# Listar tabelas do schema
psql -U postgres -d postgres -c "SET search_path TO financemanager; \dt"

# Ver dados de uma tabela
psql -U postgres -d postgres -c "SELECT * FROM financemanager.tags;"

# Limpar dados (manter estrutura)
psql -U postgres -d postgres -c "TRUNCATE financemanager.tags CASCADE;"
```

---

## ✅ Checklist

- [ ] Migration executada com sucesso
- [ ] Schema `financemanager` criado
- [ ] Tabelas visíveis no schema
- [ ] Tags padrão inseridas (16 total)
- [ ] Backend iniciado sem erros
- [ ] Health check respondendo
- [ ] API `/tags` retorna dados
- [ ] Queries usam schema correto

---

## 🎯 Próximos Passos

1. ✅ **Backend rodando** → Inicie o frontend
2. 📊 **Crie despesas e entradas** via API
3. 🌐 **Acesse dashboard** em http://localhost:3000
4. 📈 **Visualize gráficos** com seus dados

---

**Tudo configurado para usar o schema `financemanager`!** 🎉

String de conexão completa:
```
postgres://postgres:1212@127.0.0.1:5432/postgres?sslmode=disable&search_path=financemanager
```
