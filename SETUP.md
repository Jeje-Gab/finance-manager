# 🚀 Guia de Configuração e Execução

Este guia fornece instruções passo a passo para configurar e executar o sistema de gerenciamento financeiro.

---

## 📋 Pré-requisitos

### Desenvolvimento Local

- **Go**: 1.21 ou superior
- **Node.js**: 18 ou superior
- **PostgreSQL**: 15 ou superior
- **Git**: Para clonar o repositório

### Produção (Docker)

- **Docker**: 20.10 ou superior
- **Docker Compose**: 2.0 ou superior

---

## 🐳 Opção 1: Execução com Docker (Recomendado)

### Passo 1: Clonar o Repositório

```bash
git clone <repository-url>
cd finance-manager
```

### Passo 2: Iniciar os Serviços

```bash
# Iniciar todos os serviços (database, backend, frontend)
docker-compose up -d

# Verificar status
docker-compose ps

# Ver logs
docker-compose logs -f
```

### Passo 3: Acessar a Aplicação

- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **Health Check**: http://localhost:8080/health

### Passo 4: Parar os Serviços

```bash
# Parar todos os serviços
docker-compose down

# Parar e remover volumes (ATENÇÃO: Remove dados do banco)
docker-compose down -v
```

---

## 💻 Opção 2: Desenvolvimento Local

### Backend (Go)

#### Passo 1: Configurar Banco de Dados

```bash
# Criar database
createdb finance_db

# Executar migrations
psql -U postgres -d finance_db -f backend/migrations/001_create_initial_schema.sql
```

#### Passo 2: Configurar Variáveis de Ambiente

```bash
cd backend
cp .env.example .env

# Editar .env com suas configurações
# DB_HOST=localhost
# DB_PORT=5432
# DB_USER=postgres
# DB_PASSWORD=postgres
# DB_NAME=finance_db
```

#### Passo 3: Instalar Dependências

```bash
go mod download
```

#### Passo 4: Executar Backend

```bash
# Modo desenvolvimento
go run cmd/api/main.go

# Build e execução
go build -o main cmd/api/main.go
./main
```

### Frontend (React)

#### Passo 1: Instalar Dependências

```bash
cd frontend
npm install
```

#### Passo 2: Configurar Variáveis de Ambiente

```bash
# Criar .env
echo "VITE_API_URL=http://localhost:8080/api" > .env
```

#### Passo 3: Executar Frontend

```bash
# Modo desenvolvimento
npm run dev

# Build para produção
npm run build
npm run preview
```

---

## 🔧 Configurações Avançadas

### Portas Personalizadas

#### Backend

```bash
# .env
SERVER_PORT=9000
```

#### Frontend

```bash
# package.json - script dev
"dev": "vite --port 4000"
```

### Database Connection Pooling

```go
// cmd/api/main.go
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
db.SetConnMaxLifetime(5 * time.Minute)
```

### CORS Configuration

```go
// cmd/api/main.go
router.Use(cors.New(cors.Config{
    AllowOrigins:     []string{"http://localhost:3000", "https://yourdomain.com"},
    AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
    AllowCredentials: true,
}))
```

---

## 🗄️ Gerenciamento do Banco de Dados

### Backup

```bash
# Backup completo
pg_dump -U postgres finance_db > backup.sql

# Backup apenas schema
pg_dump -U postgres --schema-only finance_db > schema.sql

# Backup apenas dados
pg_dump -U postgres --data-only finance_db > data.sql
```

### Restore

```bash
# Restaurar backup
psql -U postgres -d finance_db < backup.sql
```

### Migrations

```bash
# Criar nova migration
touch backend/migrations/002_add_new_feature.sql

# Executar migration
psql -U postgres -d finance_db -f backend/migrations/002_add_new_feature.sql
```

---

## 🧪 Testes

### Backend

```bash
cd backend

# Executar todos os testes
go test ./...

# Testes com coverage
go test -cover ./...

# Testes verbosos
go test -v ./...

# Testar pacote específico
go test ./internal/usecase
```

### Frontend

```bash
cd frontend

# Executar testes
npm test

# Testes com coverage
npm test -- --coverage

# Testes em modo watch
npm test -- --watch
```

---

## 📊 Monitoramento

### Logs do Backend

```bash
# Docker
docker-compose logs -f backend

# Local
tail -f backend/logs/app.log
```

### Logs do Frontend

```bash
# Docker
docker-compose logs -f frontend

# Browser console
Abrir DevTools (F12) e verificar Console
```

### Database Queries

```sql
-- Conexões ativas
SELECT * FROM pg_stat_activity;

-- Queries lentas
SELECT query, mean_exec_time, calls
FROM pg_stat_statements
ORDER BY mean_exec_time DESC
LIMIT 10;
```

---

## 🐛 Troubleshooting

### Backend não conecta ao banco

```bash
# Verificar se PostgreSQL está rodando
pg_isready -h localhost -p 5432

# Verificar credenciais
psql -U postgres -d finance_db

# Verificar variáveis de ambiente
env | grep DB_
```

### Frontend não conecta ao backend

```bash
# Verificar se backend está rodando
curl http://localhost:8080/health

# Verificar CORS
curl -H "Origin: http://localhost:3000" \
     --head http://localhost:8080/api/expenses
```

### Erro de permissão no Docker

```bash
# Linux/Mac
sudo usermod -aG docker $USER
newgrp docker

# Reiniciar Docker daemon
sudo systemctl restart docker
```

### Migrations não aplicadas

```bash
# Verificar schema atual
psql -U postgres -d finance_db -c "\dt"

# Forçar re-aplicação
psql -U postgres -d finance_db -c "DROP SCHEMA public CASCADE;"
psql -U postgres -d finance_db -c "CREATE SCHEMA public;"
psql -U postgres -d finance_db -f backend/migrations/001_create_initial_schema.sql
```

---

## 🚀 Deploy em Produção

### Preparação

1. **Configurar variáveis de ambiente de produção**

```bash
# backend/.env
SERVER_PORT=8080
DB_HOST=production-db.example.com
DB_SSLMODE=require
```

2. **Build de produção**

```bash
# Backend
cd backend
go build -ldflags="-s -w" -o main cmd/api/main.go

# Frontend
cd frontend
npm run build
```

3. **Configurar HTTPS** (Nginx/Caddy)

```nginx
server {
    listen 443 ssl http2;
    server_name yourdomain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://frontend:80;
    }

    location /api {
        proxy_pass http://backend:8080;
    }
}
```

### Docker em Produção

```bash
# Build e deploy
docker-compose -f docker-compose.prod.yml up -d

# Ver logs
docker-compose -f docker-compose.prod.yml logs -f

# Atualizar serviço específico
docker-compose -f docker-compose.prod.yml up -d --no-deps --build backend
```

---

## 📈 Performance Tuning

### PostgreSQL

```sql
-- Aumentar shared_buffers
ALTER SYSTEM SET shared_buffers = '256MB';

-- Aumentar work_mem
ALTER SYSTEM SET work_mem = '16MB';

-- Reload config
SELECT pg_reload_conf();
```

### Go Backend

```go
// Habilitar profiling
import _ "net/http/pprof"

go func() {
    log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

### React Frontend

```typescript
// Lazy loading
const Dashboard = lazy(() => import('./pages/Dashboard'));

// Code splitting
const routes = [
  { path: '/dashboard', component: lazy(() => import('./pages/Dashboard')) }
];
```

---

## 🔒 Segurança

### Checklist Pré-Produção

- [ ] Trocar senhas padrão
- [ ] Configurar HTTPS
- [ ] Habilitar firewall
- [ ] Configurar rate limiting
- [ ] Implementar autenticação
- [ ] Sanitizar inputs
- [ ] Configurar backups automáticos
- [ ] Revisar permissões de arquivos
- [ ] Atualizar dependências
- [ ] Configurar logs de auditoria

---

## 📞 Suporte

Para problemas ou dúvidas:

1. Verifique a documentação: `README.md` e `ARCHITECTURE.md`
2. Consulte os logs: `docker-compose logs -f`
3. Abra uma issue no repositório

---

**Última atualização: 2024**
