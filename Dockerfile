# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Instala dependências necessárias para SQLite
RUN apk add --no-cache gcc musl-dev sqlite-dev

# Copia dependências
COPY go.mod ./
RUN go mod download

# Copia código fonte
COPY . .

# Build com CGO habilitado para SQLite
RUN CGO_ENABLED=1 GOOS=linux go build -a -o main .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata sqlite-libs

WORKDIR /app

# Cria diretório data
RUN mkdir -p /app/data

# Copia binário
COPY --from=builder /app/main .

# Copia arquivos estáticos (dashboard)
COPY --from=builder /app/static ./static

# Expõe porta
EXPOSE 3000

# Variável de ambiente
ENV PORT=3000

# Comando de execução
CMD ["./main"]
