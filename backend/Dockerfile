# ====================================================
# Dockerfile - Backend Go
# ====================================================

# Stage 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Instalar dependências necessárias
RUN apk add --no-cache git

# Copiar go.mod e go.sum
COPY go.mod go.sum ./

# Download de dependências
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Stage 2: Runtime
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copiar binário do stage de build
COPY --from=builder /app/main .

# Copiar migrations
COPY --from=builder /app/migrations ./migrations

# Expor porta
EXPOSE 8080

# Comando para executar a aplicação
CMD ["./main"]
