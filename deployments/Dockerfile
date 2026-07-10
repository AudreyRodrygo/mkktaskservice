# сборка
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /taskservice ./cmd/api

# рантайм: distroless — только бинарь, без шелла и пакетов
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /taskservice /taskservice

USER nonroot
EXPOSE 8090

ENTRYPOINT ["/taskservice"]
