FROM golang:1-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal

RUN CGO_ENABLED=0 go build -o /stress-test-cli ./cmd/stress-test-cli

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY --from=builder /stress-test-cli /usr/local/bin/stress-test-cli

ENTRYPOINT ["stress-test-cli"]
