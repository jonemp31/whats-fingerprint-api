# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copia dependências
COPY go.mod go.sum* ./
RUN go mod download

# Copia código fonte
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copia binário
COPY --from=builder /app/main .

# Copia dados
COPY --from=builder /app/data ./data

# Expõe porta
EXPOSE 3000

# Variável de ambiente
ENV PORT=3000

# Comando de execução
CMD ["./main"]
