# Estágio 1: Build (Atualizado para Go 1.25)
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY . .

# Compila o binário estático
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ordersystem cmd/ordersystem/main.go

# Estágio 2: Runner
FROM scratch

WORKDIR /app
COPY --from=builder /app/ordersystem .

# Expõe as portas (Web, gRPC, GraphQL)
EXPOSE 8000 50051 8080

# Roda o binário
CMD ["./ordersystem"]