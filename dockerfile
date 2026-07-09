FROM golang:alpine AS builder

WORKDIR /app

COPY . .

RUN go mod tidy
RUN go build -o goroutine-pesanan main.go


FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/goroutine-pesanan /app

CMD ["/app/goroutine-pesanan"]