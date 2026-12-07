FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY main.go ./
RUN go mod tidy && go build -o chat-server .

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/chat-server .
EXPOSE 8080
CMD ["./chat-server"]
