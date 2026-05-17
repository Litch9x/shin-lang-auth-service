FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN adduser -D -u 10001 appuser
COPY --from=builder /out/server /app/server
COPY --from=builder /src/i18n /app/i18n
COPY --from=builder /src/docs /app/docs
USER appuser
EXPOSE 8081
ENTRYPOINT ["/app/server"]
