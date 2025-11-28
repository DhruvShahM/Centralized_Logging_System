FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o collector main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/collector .
EXPOSE 9000 8081
CMD ["./collector"]
