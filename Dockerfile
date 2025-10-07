FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod init goawscicd  || true
RUN go mod tidy
RUN go build -o app main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/app .
EXPOSE 900
CMD ["./app"]
