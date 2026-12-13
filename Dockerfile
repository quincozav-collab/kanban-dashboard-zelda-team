FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20

RUN adduser -D -H -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/api /app/api
COPY --from=builder /src/frontend /app/frontend

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/api"]
