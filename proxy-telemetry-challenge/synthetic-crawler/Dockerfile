FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY main.go .
RUN go mod init crawler && go build -o crawler .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/crawler /crawler
ENTRYPOINT ["/crawler"]
