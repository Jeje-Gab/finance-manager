# 🗄️ Setup do Schema FinanceManager

## 📝 Sobre o Schema

Todas as tabelas do sistema são criadas no schema **`financemanager`** para:
- ✅ Organização e isolamento de dados
- ✅ Evitar conflitos com outras aplicações no mesmo banco
- ✅ Melhor controle de permissões
- ✅ Estrutura profissional e escalável

---

## 🚀 Executar Migrations

### Opção 1: Primeiro Setup (Recomendado)

```bash
# Na raiz do projeto
cd C:\work\selFinancial\finance-manager

# Executar migration que cria schema e tabelas
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

**Senha:** `1212`

### Opção 2: Re-executar (Se Necessário)

Se precisar limpar e recriar tudo:

```bash
# Conectar ao banco
psql -U postgres -d postgres

# Dentro do psql, dropar o schema
DROP SCHEMA IF EXISTS financemanager CASCADE;

# Sair
\q

# Re-executar migration
psql -U postgres -d postgres -f backend/migrations/001_create_initial_schema.sql
```

---

## ✅ Verificar Schema e Tabelas

```bash
# Conectar ao banco
psql -U postgres -d postgres

# Listar schemas
\dn

# Deve aparecer: financemanager

# Definir schema padrão
SET search_path TO financemanager;

# Listar tabelas no schema
\dt

# Deve mostrar:
#  financemanager | expenses
#  financemanager | financial_goals
#  financemanager | financial_simulations
#  financemanager | incomes
#  financemanager | installment_history
#  financemanager | tags

# Listar views
\dv

# Deve mostrar:
#  financemanager | expenses_by_tag
#  financemanager | incomes_by_tag
#  financemanager | monthly_balance

# Listar funções
\df financemanager.*

# Ver dados das tags iniciais
SELECT * FROM financemanager.tags;

# Sair
\q
```

---

## 🔧 Configuração do Backend

O backend já está configurado para usar o schema `financemanager` automaticamente.

**Arquivo:** `backend/config/config.go`

```go
func (c *Config) GetDSN() string {
    return fmt.Sprintf(
        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s search_path=financemanager",
        // ... parâmetros
    )
}
```

O parâmetro `search_path=financemanager` garante que todas as queries usem o schema correto.

---

## 📊 Estrutura Criada

### Tabelas

1. **financemanager.tags** - Categorias/Tags
2. **financemanager.incomes** - Entradas/Receitas
3. **financemanager.expenses** - Despesas
4. **financemanager.financial_goals** - Objetivos Financeiros
5. **financemanager.installment_history** - Histórico de Parcelamentos
6. **financemanager.financial_simulations** - Simulações

### Views

1. **financemanager.monthly_balance** - Saldo mensal consolidado
2. **financemanager.expenses_by_tag** - Despesas agrupadas por tag
3. **financemanager.incomes_by_tag** - Entradas agrupadas por tag

### Funções

1. **financemanager.update_updated_at_column()** - Atualiza timestamp automaticamente
2. **financemanager.create_installment_history()** - Cria histórico de parcelamentos

### Triggers

- Atualização automática de `updated_at`
- Criação automática de histórico de parcelamentos

---

## 🧪 Testar Schema

### 1. Verificar Search Path

```sql
-- Conectar
psql -U postgres -d postgres

-- Ver search_path atual
SHOW search_path;
-- Deve retornar: financemanager, public

-- Testar criação de tag
INSERT INTO tags (name, type, color) VALUES ('Teste', 'EXPENSE', '#FF0000');

-- Verificar
SELECT * FROM tags WHERE name = 'Teste';

-- Limpar teste
DELETE FROM tags WHERE name = 'Teste';
```

### 2. Testar com Backend

```bash
# Iniciar backend
cd backend
go run cmd/api/main.go
```

**Log esperado:**
```
✓ Conectado ao banco de dados PostgreSQL
```

### 3. Testar API

```bash
# Health check
curl http://localhost:8080/health

# Listar tags (deve mostrar as 16 tags padrão)
curl http://localhost:8080/api/tags
```

---

## 📝 Queries Úteis

### Ver todas as tabelas do schema

```sql
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'financemanager';
```

### Ver todas as colunas de uma tabela

```sql
SELECT column_name, data_type, is_nullable
FROM information_schema.columns
WHERE table_schema = 'financemanager'
AND table_name = 'expenses';
```

### Ver foreign keys

```sql
SELECT
    tc.constraint_name,
    tc.table_name,
    kcu.column_name,
    ccu.table_name AS foreign_table_name,
    ccu.column_name AS foreign_column_name
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
  ON tc.constraint_name = kcu.constraint_name
  AND tc.table_schema = kcu.table_schema
JOIN information_schema.constraint_column_usage AS ccu
  ON ccu.constraint_name = tc.constraint_name
  AND ccu.table_schema = tc.table_schema
WHERE tc.constraint_type = 'FOREIGN KEY'
  AND tc.table_schema = 'financemanager';
```

### Ver índices

```sql
SELECT
    indexname,
    indexdef
FROM pg_indexes
WHERE schemaname = 'financemanager'
ORDER BY tablename, indexname;
```

---

## 🔐 Permissões (Opcional - Para Produção)

Se quiser criar um usuário específico para a aplicação:

```sql
-- Criar usuário
CREATE USER finance_app WITH PASSWORD 'senha_segura_aqui';

-- Dar permissões no schema
GRANT USAGE ON SCHEMA financemanager TO finance_app;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA financemanager TO finance_app;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA financemanager TO finance_app;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA financemanager TO finance_app;

-- Permissões para tabelas futuras
ALTER DEFAULT PRIVILEGES IN SCHEMA financemanager
GRANT ALL ON TABLES TO finance_app;

ALTER DEFAULT PRIVILEGES IN SCHEMA financemanager
GRANT ALL ON SEQUENCES TO finance_app;
```

Depois atualizar `.env`:
```
DB_USER=finance_app
DB_PASSWORD=senha_segura_aqui
```

---

## 🗑️ Limpeza (Desenvolvimento)

### Limpar dados mas manter estrutura

```sql
TRUNCATE financemanager.expenses CASCADE;
TRUNCATE financemanager.incomes CASCADE;
TRUNCATE financemanager.financial_goals CASCADE;
TRUNCATE financemanager.installment_history CASCADE;
TRUNCATE financemanager.financial_simulations CASCADE;
TRUNCATE financemanager.tags CASCADE;

-- Re-inserir tags padrão
-- (copie os INSERTs da migration)
```

### Dropar schema completo

```sql
DROP SCHEMA financemanager CASCADE;
```

Depois re-executar a migration.

---

## ✅ Checklist de Setup

- [ ] Migration executada com sucesso
- [ ] Schema `financemanager` criado
- [ ] 6 tabelas criadas no schema
- [ ] 3 views criadas
- [ ] 2 funções criadas
- [ ] Triggers configurados
- [ ] 16 tags padrão inseridas
- [ ] Backend conecta ao banco com sucesso
- [ ] API responde aos requests
- [ ] Queries usam o schema correto

---

**Schema configurado e pronto para uso!** 🎉
