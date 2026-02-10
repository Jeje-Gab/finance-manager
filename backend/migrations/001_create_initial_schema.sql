-- ====================================================
-- SISTEMA DE GERENCIAMENTO FINANCEIRO PESSOAL
-- Modelagem de Banco de Dados PostgreSQL
-- Schema: financemanager
-- ====================================================

-- Criar schema se não existir
CREATE SCHEMA IF NOT EXISTS financemanager;

-- Definir schema padrão para esta sessão
SET search_path TO financemanager, public;

-- ====================================================
-- TABELAS
-- ====================================================

-- Tabela de Tags/Categorias
CREATE TABLE financemanager.tags (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('INCOME', 'EXPENSE')),
    color VARCHAR(7), -- Hex color code para UI
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(name, type)
);

-- Índices para tags
CREATE INDEX idx_tags_type ON financemanager.tags(type);

-- Tabela de Entradas (Receitas)
CREATE TABLE financemanager.incomes (
    id SERIAL PRIMARY KEY,
    description VARCHAR(255) NOT NULL,
    total_amount DECIMAL(12, 2) NOT NULL CHECK (total_amount > 0),
    income_type VARCHAR(20) NOT NULL CHECK (income_type IN ('RECURRING', 'ONE_TIME', 'INSTALLMENT')),

    -- Para parcelamentos
    installments INTEGER DEFAULT 1 CHECK (installments > 0),
    installment_amount DECIMAL(12, 2),

    -- Datas
    start_date DATE NOT NULL,
    end_date DATE, -- Para recorrentes ou último parcelamento

    -- Categoria
    tag_id INTEGER REFERENCES financemanager.tags(id) ON DELETE SET NULL,

    -- Metadados
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Validação: se parcelado, deve ter valor de parcela
    CONSTRAINT chk_installment_amount CHECK (
        (income_type = 'INSTALLMENT' AND installment_amount IS NOT NULL) OR
        (income_type != 'INSTALLMENT' AND installment_amount IS NULL)
    )
);

-- Índices para entradas
CREATE INDEX idx_incomes_start_date ON financemanager.incomes(start_date);
CREATE INDEX idx_incomes_type ON financemanager.incomes(income_type);
CREATE INDEX idx_incomes_tag_id ON financemanager.incomes(tag_id);

-- Tabela de Despesas
CREATE TABLE financemanager.expenses (
    id SERIAL PRIMARY KEY,
    description VARCHAR(255) NOT NULL,
    total_amount DECIMAL(12, 2) NOT NULL CHECK (total_amount > 0),
    expense_type VARCHAR(20) NOT NULL CHECK (expense_type IN ('FIXED', 'ONE_TIME', 'INSTALLMENT')),

    -- Para parcelamentos
    installments INTEGER DEFAULT 1 CHECK (installments > 0),
    installment_amount DECIMAL(12, 2),

    -- Datas
    expense_date DATE NOT NULL,
    end_date DATE, -- Para fixas ou último parcelamento

    -- Forma de pagamento
    payment_method VARCHAR(50) NOT NULL CHECK (payment_method IN ('CREDIT_CARD', 'DEBIT_CARD', 'CASH', 'BANK_TRANSFER', 'PIX', 'OTHER')),

    -- Categoria
    tag_id INTEGER REFERENCES financemanager.tags(id) ON DELETE SET NULL,

    -- Metadados
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- Validação: se parcelado, deve ter valor de parcela
    CONSTRAINT chk_expense_installment CHECK (
        (expense_type = 'INSTALLMENT' AND installment_amount IS NOT NULL) OR
        (expense_type != 'INSTALLMENT' AND installment_amount IS NULL)
    )
);

-- Índices para despesas
CREATE INDEX idx_expenses_date ON financemanager.expenses(expense_date);
CREATE INDEX idx_expenses_type ON financemanager.expenses(expense_type);
CREATE INDEX idx_expenses_tag_id ON financemanager.expenses(tag_id);
CREATE INDEX idx_expenses_payment_method ON financemanager.expenses(payment_method);

-- Tabela de Objetivos Financeiros
CREATE TABLE financemanager.financial_goals (
    id SERIAL PRIMARY KEY,
    description VARCHAR(255) NOT NULL,
    target_amount DECIMAL(12, 2) NOT NULL CHECK (target_amount > 0),
    current_amount DECIMAL(12, 2) DEFAULT 0 CHECK (current_amount >= 0),
    goal_type VARCHAR(20) NOT NULL CHECK (goal_type IN ('MONTHLY', 'ANNUAL', 'CUSTOM')),

    -- Período
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,

    -- Status
    status VARCHAR(20) DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'COMPLETED', 'CANCELLED')),

    -- Metadados
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT chk_goal_dates CHECK (end_date > start_date)
);

-- Índices para objetivos
CREATE INDEX idx_goals_status ON financemanager.financial_goals(status);
CREATE INDEX idx_goals_dates ON financemanager.financial_goals(start_date, end_date);

-- Tabela de Histórico de Parcelamentos (para rastreamento)
CREATE TABLE financemanager.installment_history (
    id SERIAL PRIMARY KEY,
    entity_type VARCHAR(20) NOT NULL CHECK (entity_type IN ('INCOME', 'EXPENSE')),
    entity_id INTEGER NOT NULL,
    installment_number INTEGER NOT NULL,
    installment_date DATE NOT NULL,
    amount DECIMAL(12, 2) NOT NULL,
    status VARCHAR(20) DEFAULT 'PENDING' CHECK (status IN ('PENDING', 'PAID', 'CANCELLED')),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Índices para histórico de parcelamentos
CREATE INDEX idx_installment_history_entity ON financemanager.installment_history(entity_type, entity_id);
CREATE INDEX idx_installment_history_date ON financemanager.installment_history(installment_date);

-- Tabela de Simulações Financeiras (armazena simulações para análise futura)
CREATE TABLE financemanager.financial_simulations (
    id SERIAL PRIMARY KEY,
    simulation_name VARCHAR(255) NOT NULL,
    total_amount DECIMAL(12, 2) NOT NULL,
    installments INTEGER NOT NULL,
    installment_amount DECIMAL(12, 2) NOT NULL,
    start_month DATE NOT NULL,
    impact_analysis JSONB, -- Armazena resultado da simulação
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ====================================================
-- TRIGGERS PARA ATUALIZAÇÃO AUTOMÁTICA
-- ====================================================

-- Função para atualizar updated_at
CREATE OR REPLACE FUNCTION financemanager.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers para updated_at
CREATE TRIGGER update_tags_updated_at BEFORE UPDATE ON financemanager.tags
    FOR EACH ROW EXECUTE FUNCTION financemanager.update_updated_at_column();

CREATE TRIGGER update_incomes_updated_at BEFORE UPDATE ON financemanager.incomes
    FOR EACH ROW EXECUTE FUNCTION financemanager.update_updated_at_column();

CREATE TRIGGER update_expenses_updated_at BEFORE UPDATE ON financemanager.expenses
    FOR EACH ROW EXECUTE FUNCTION financemanager.update_updated_at_column();

CREATE TRIGGER update_goals_updated_at BEFORE UPDATE ON financemanager.financial_goals
    FOR EACH ROW EXECUTE FUNCTION financemanager.update_updated_at_column();

--
-- Função para criar histórico de parcelamentos automaticamente
CREATE OR REPLACE FUNCTION financemanager.create_installment_history()
RETURNS TRIGGER AS $$
DECLARE
    i INTEGER;
    installment_date_calc DATE;
BEGIN
    -- Apenas para parcelamentos
    IF NEW.installments > 1 THEN
        FOR i IN 1..NEW.installments LOOP
            installment_date_calc := NEW.start_date + ((i - 1) || ' months')::INTERVAL;

            IF TG_TABLE_NAME = 'incomes' THEN
                INSERT INTO financemanager.installment_history (entity_type, entity_id, installment_number, installment_date, amount)
                VALUES ('INCOME', NEW.id, i, installment_date_calc, NEW.installment_amount);
            ELSIF TG_TABLE_NAME = 'expenses' THEN
                INSERT INTO financemanager.installment_history (entity_type, entity_id, installment_number, installment_date, amount)
                VALUES ('EXPENSE', NEW.id, i, installment_date_calc, NEW.installment_amount);
            END IF;
        END LOOP;
    END IF;

    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers para criar histórico de parcelamentos
CREATE TRIGGER create_income_installments AFTER INSERT ON financemanager.incomes
    FOR EACH ROW EXECUTE FUNCTION financemanager.create_installment_history();

CREATE TRIGGER create_expense_installments AFTER INSERT ON financemanager.expenses
    FOR EACH ROW EXECUTE FUNCTION financemanager.create_installment_history();

-- ====================================================
-- DADOS INICIAIS (SEED)
-- ====================================================

-- Tags padrão para entradas
INSERT INTO financemanager.tags (name, type, color) VALUES
    ('Salário', 'INCOME', '#10B981'),
    ('Freelance', 'INCOME', '#3B82F6'),
    ('Investimentos', 'INCOME', '#8B5CF6'),
    ('Aluguel Recebido', 'INCOME', '#F59E0B'),
    ('Bônus', 'INCOME', '#EF4444'),
    ('Outros', 'INCOME', '#6B7280');

-- Tags padrão para despesas
INSERT INTO financemanager.tags (name, type, color) VALUES
    ('Moradia', 'EXPENSE', '#EF4444'),
    ('Alimentação', 'EXPENSE', '#F59E0B'),
    ('Transporte', 'EXPENSE', '#3B82F6'),
    ('Saúde', 'EXPENSE', '#10B981'),
    ('Educação', 'EXPENSE', '#8B5CF6'),
    ('Lazer', 'EXPENSE', '#EC4899'),
    ('Contas', 'EXPENSE', '#F97316'),
    ('Vestuário', 'EXPENSE', '#14B8A6'),
    ('Tecnologia', 'EXPENSE', '#6366F1'),
    ('Outros', 'EXPENSE', '#6B7280');

-- ====================================================
-- VIEWS ÚTEIS PARA DASHBOARDS
-- ====================================================

-- View para saldo mensal
CREATE OR REPLACE VIEW financemanager.monthly_balance AS
SELECT
    DATE_TRUNC('month', period)::DATE as month,
    COALESCE(SUM(income_amount), 0) as total_income,
    COALESCE(SUM(expense_amount), 0) as total_expense,
    COALESCE(SUM(income_amount), 0) - COALESCE(SUM(expense_amount), 0) as balance
FROM (
    -- Entradas recorrentes
    SELECT
        generate_series(start_date, COALESCE(end_date, CURRENT_DATE), '1 month'::interval) as period,
        total_amount as income_amount,
        0 as expense_amount
    FROM financemanager.incomes WHERE income_type = 'RECURRING'

    UNION ALL

    -- Entradas pontuais
    SELECT
        start_date as period,
        total_amount as income_amount,
        0 as expense_amount
    FROM financemanager.incomes WHERE income_type = 'ONE_TIME'

    UNION ALL

    -- Parcelamentos de entrada
    SELECT
        installment_date as period,
        amount as income_amount,
        0 as expense_amount
    FROM financemanager.installment_history WHERE entity_type = 'INCOME'

    UNION ALL

    -- Despesas fixas
    SELECT
        generate_series(expense_date, COALESCE(end_date, CURRENT_DATE), '1 month'::interval) as period,
        0 as income_amount,
        total_amount as expense_amount
    FROM financemanager.expenses WHERE expense_type = 'FIXED'

    UNION ALL

    -- Despesas pontuais
    SELECT
        expense_date as period,
        0 as income_amount,
        total_amount as expense_amount
    FROM financemanager.expenses WHERE expense_type = 'ONE_TIME'

    UNION ALL

    -- Parcelamentos de despesa
    SELECT
        installment_date as period,
        0 as income_amount,
        amount as expense_amount
    FROM financemanager.installment_history WHERE entity_type = 'EXPENSE'
) combined
GROUP BY DATE_TRUNC('month', period)
ORDER BY month DESC;

-- View para despesas por tag
CREATE OR REPLACE VIEW financemanager.expenses_by_tag AS
SELECT
    t.name as tag_name,
    t.color as tag_color,
    DATE_TRUNC('month', e.expense_date)::DATE as month,
    SUM(e.total_amount) as total_amount
FROM financemanager.expenses e
LEFT JOIN financemanager.tags t ON e.tag_id = t.id
GROUP BY t.name, t.color, DATE_TRUNC('month', e.expense_date)
ORDER BY month DESC, total_amount DESC;

-- View para entradas por tag
CREATE OR REPLACE VIEW financemanager.incomes_by_tag AS
SELECT
    t.name as tag_name,
    t.color as tag_color,
    DATE_TRUNC('month', i.start_date)::DATE as month,
    SUM(i.total_amount) as total_amount
FROM financemanager.incomes i
LEFT JOIN financemanager.tags t ON i.tag_id = t.id
GROUP BY t.name, t.color, DATE_TRUNC('month', i.start_date)
ORDER BY month DESC, total_amount DESC;
