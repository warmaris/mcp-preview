FROM golang:1.24-alpine as builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o mcpserver ./cmd/mcp-server

FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /root/
COPY --from=builder /app/mcpserver .
EXPOSE 32900
EXPOSE 32901
ENTRYPOINT ["./mcpserver"]