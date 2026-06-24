# syntax=docker/dockerfile:1

# --- Сборка ---------------------------------------------------------------
FROM golang:1.25-alpine AS build
WORKDIR /src

# Сначала только манифесты — слой с зависимостями кешируется отдельно.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Полностью статический бинарь (CGO выключен): запустится на distroless.
# Миграции встроены через //go:embed, отдельно копировать не нужно.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/api ./cmd/api

# --- Рантайм --------------------------------------------------------------
# distroless/base содержит ca-certificates (нужны для HTTPS к Telegram/Google/SMTP)
# и работает под непривилегированным пользователем nonroot.
FROM gcr.io/distroless/base-debian12:nonroot
WORKDIR /app
COPY --from=build /out/api /app/api

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/api"]
