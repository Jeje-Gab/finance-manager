-- ====================================================
-- Script de Verificação do Schema FinanceManager
-- Execute: psql -U postgres -d postgres -f verify_schema.sql
-- ====================================================

\echo '========================================='
\echo 'Verificando Schema FinanceManager'
\echo '========================================='
\echo ''

-- Verificar se schema existe
\echo '1. Verificando se schema existe:'
SELECT schema_name
FROM information_schema.schemata
WHERE schema_name = 'financemanager';
\echo ''

-- Definir search_path
SET search_path TO financemanager;
\echo 'Search path definido para: financemanager'
\echo ''

-- Listar tabelas
\echo '2. Tabelas no schema financemanager:'
SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'financemanager'
ORDER BY table_name;
\echo ''

-- Listar views
\echo '3. Views no schema financemanager:'
SELECT table_name as view_name
FROM information_schema.views
WHERE table_schema = 'financemanager'
ORDER BY table_name;
\echo ''

-- Contar tags
\echo '4. Total de tags cadastradas:'
SELECT type, COUNT(*) as total
FROM financemanager.tags
GROUP BY type;
\echo ''

-- Listar funções
\echo '5. Funções no schema:'
SELECT routine_name
FROM information_schema.routines
WHERE routine_schema = 'financemanager'
ORDER BY routine_name;
\echo ''

-- Verificar índices
\echo '6. Total de índices criados:'
SELECT COUNT(*) as total_indices
FROM pg_indexes
WHERE schemaname = 'financemanager';
\echo ''

\echo '========================================='
\echo 'Verificação concluída!'
\echo '========================================='
