FROM golang:1.24.5-alpine
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./main.go
ENTRYPOINT ["/app/main"]

