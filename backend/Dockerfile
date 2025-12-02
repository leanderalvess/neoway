# Build stage
FROM golang:1.18-alpine AS builder

WORKDIR /app

# Instala dependências do sistema
RUN apk add --no-cache git

# Copia go.mod primeiro
COPY .npmrc ./
COPY go.mod ./

# Copia o código fonte
COPY . .

# Download dependencies e gera go.sum
RUN go mod tidy && go mod download

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/api

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copia o binário do estágio de build
COPY --from=builder /app/main .

# Expõe a porta da aplicação
EXPOSE 8080

# Comando para executar a aplicação
CMD ["./main"]
