# ========================================
# Build Backend
# ========================================
FROM golang:1.25-alpine AS builder

WORKDIR /app

# 使用国内Go模块代理
ENV GOPROXY=https://goproxy.cn,direct

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o erp .

# ========================================
# Production Runtime
# ========================================
FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/erp ./
COPY backend/config.yaml ./config.yaml

EXPOSE 8080

CMD ["./erp"]
