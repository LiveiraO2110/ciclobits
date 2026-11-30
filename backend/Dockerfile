# Etapa de build: compila a API e o programa de migração (SQLite puro-Go, sem CGO).
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api \
 && CGO_ENABLED=0 go build -o /out/migrate ./internal/db/migrations

# Etapa final: roda a migração (cria tabelas + seed se vazio) e, em seguida, a API.
FROM alpine:3.22
WORKDIR /app
COPY --from=build /out/api /out/migrate ./
RUN mkdir -p /app/dados
ENV DB_DSN=/app/dados/ciclobits.db \
    PORT=8080 \
    GIN_MODE=release
EXPOSE 8080
CMD ["sh", "-c", "./migrate && exec ./api"]
