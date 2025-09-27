FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init probe && go get github.com/prometheus/client_golang/prometheus && go build -o probe .

FROM alpine:3.19
COPY --from=builder /app/probe /probe
EXPOSE 8080
ENTRYPOINT ["/probe"]
