# FROM golang:1.27.4-alpine3.24
# WORKDIR /app
# COPY . .
# WORKDIR /app/cmd
# RUN go build -o main .
# CMD ["./main"]


FROM golang:1.27.4-alpine3.24 AS builder
WORKDIR /app
COPY . .
WORKDIR /app/cmd
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main .

# Этап 2: минимальный образ
FROM scratch
COPY --from=builder /app/cmd/main /app/main

CMD ["/app/main"]
