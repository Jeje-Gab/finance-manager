# 🚀 Guia de Início Rápido

## ✅ Pré-requisitos Verificados

- ✅ PostgreSQL instalado em `127.0.0.1:5432`
- ✅ Usuário: `postgres`
- ✅ Senha: `1212`
- ✅ Banco: `postgres`

---

## 📋 Opção 1: Usar Seu Banco Existente (Recomendado)

### Passo 1: Executar as Migrations

```bash
# Na raiz do projeto
cd finance-manager

# Executar migrations no seu banco existente
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

**Senha quando solicitada:** `1212`

### Passo 2: Iniciar o Backend

```bash
cd backend

# O .env já está configurado com suas credenciais
# DB_HOST=127.0.0.1
# DB_PORT=5432
# DB_USER=postgres
# DB_PASSWORD=1212
# DB_NAME=postgres

# Instalar dependências Go
go mod download

# Executar o backend
go run cmd/api/main.go
```

**Backend estará rodando em:** http://localhost:8080

### Passo 3: Testar a API

```bash
# Testar health check
curl http://localhost:8080/health

# Resposta esperada:
# {"status":"ok","message":"Finance Manager API is running"}
```

### Passo 4: Iniciar o Frontend (em outro terminal)

```bash
cd frontend

# Instalar dependências
npm install

# Executar frontend
npm run dev
```

**Frontend estará rodando em:** http://localhost:3000

---

## 📋 Opção 2: Usar Docker (Banco Isolado)

Se preferir usar um banco PostgreSQL separado via Docker:

```bash
cd finance-manager

# Inicia PostgreSQL na porta 5433 (para não conflitar com o seu)
# Backend na porta 8080
# Frontend na porta 3000
docker-compose up -d

# Ver logs
docker-compose logs -f
```

**Acessos:**
- Frontend: http://localhost:3000
- Backend: http://localhost:8080
- PostgreSQL Docker: localhost:5433

---

## 🗄️ Verificar se as Tabelas Foram Criadas

```bash
# Conectar ao banco
psql -U postgres -d postgres

# Dentro do psql, listar tabelas
\dt

# Deve mostrar:
#  tags
#  incomes
#  expenses
#  financial_goals
#  installment_history
#  financial_simulations

# Listar views
\dv

# Deve mostrar:
#  monthly_balance
#  expenses_by_tag
#  incomes_by_tag

# Sair
\q
```

---

## 📊 Testar Funcionalidades

### 1. Criar uma Tag (Categoria)

```bash
curl -X POST http://localhost:8080/api/tags \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Alimentação",
    "type": "EXPENSE",
    "color": "#F59E0B"
  }'
```

### 2. Criar uma Despesa

```bash
curl -X POST http://localhost:8080/api/expenses \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Mercado",
    "total_amount": 350.00,
    "expense_type": "ONE_TIME",
    "expense_date": "2024-01-15",
    "payment_method": "DEBIT_CARD",
    "tag_id": 1
  }'
```

### 3. Listar Todas as Despesas

```bash
curl http://localhost:8080/api/expenses
```

---

## 🎨 Acessar o Dashboard

Abra seu navegador em: **http://localhost:3000**

Você verá:
- 📊 Cards de resumo (Entradas, Despesas, Saldo)
- 🥧 Gráfico de pizza de despesas por categoria
- 📈 Gráfico de evolução mensal
- 📋 Lista de próximos parcelamentos

---

## 🐛 Troubleshooting

### Erro: "dial tcp 127.0.0.1:5432: connect: connection refused"

**Solução:** Seu PostgreSQL local não está rodando.

```bash
# Windows
# Verifique se o serviço está ativo no Gerenciador de Serviços

# Linux/Mac
sudo systemctl start postgresql
# ou
brew services start postgresql
```

### Erro: "password authentication failed for user postgres"

**Solução:** Senha incorreta. Verifique o arquivo `.env`:

```bash
cat backend/.env
# DB_PASSWORD deve ser 1212
```

### Backend não conecta ao banco

```bash
# Verificar se PostgreSQL está ouvindo
netstat -an | grep 5432

# Testar conexão manual
psql -U postgres -h 127.0.0.1 -p 5432 -d postgres
# Senha: 1212
```

### Frontend não conecta ao backend

```bash
# Verificar se o backend está rodando
curl http://localhost:8080/health

# Verificar portas em uso
netstat -an | grep 8080
```

---

## 📝 Próximos Passos

1. ✅ Executar migrations
2. ✅ Iniciar backend
3. ✅ Iniciar frontend
4. 📝 Criar tags (categorias)
5. 📝 Cadastrar suas entradas
6. 📝 Cadastrar suas despesas
7. 📊 Visualizar dashboard
8. 🔮 Testar simulações
9. 📑 Exportar extratos em Excel

---

## 🆘 Comandos Úteis

```bash
# Ver estrutura do banco
psql -U postgres -d postgres -c "\dt"

# Ver dados das tags
psql -U postgres -d postgres -c "SELECT * FROM tags;"

# Ver dados das despesas
psql -U postgres -d postgres -c "SELECT * FROM expenses;"

# Limpar todas as tabelas (CUIDADO!)
psql -U postgres -d postgres -c "TRUNCATE tags, incomes, expenses, financial_goals, installment_history CASCADE;"

# Re-executar migrations (se necessário)
psql -U postgres -d postgres -c "DROP SCHEMA public CASCADE; CREATE SCHEMA public;"
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

---

## 📞 Precisa de Ajuda?

1. Verifique os logs do backend no terminal
2. Verifique o console do navegador (F12)
3. Consulte `README.md` para documentação completa
4. Consulte `ARCHITECTURE.md` para detalhes técnicos
5. Consulte `SETUP.md` para configuração avançada

---

**Configuração pronta! Suas credenciais já estão configuradas.** 🎉

**String de conexão atual:**
```
postgres://postgres:1212@127.0.0.1:5432/postgres?sslmode=disable
```
