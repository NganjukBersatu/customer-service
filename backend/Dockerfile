# Image server customer-service: api, akun CS (set-user), dan migrasi (perintah "migrate").
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/set-user
RUN CGO_ENABLED=0 GOBIN=/out go install -trimpath -ldflags="-s -w" \
    -tags="no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb" \
    github.com/pressly/goose/v3/cmd/goose@v3.24.3

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 10001 app \
    && mkdir -p /data/uploads && chown -R app /data \
    && printf '#!/bin/sh\nexec goose -dir /app/migrations postgres "$DATABASE_URL" up\n' > /usr/local/bin/migrate \
    && chmod +x /usr/local/bin/migrate
COPY --from=build /out/ /usr/local/bin/
COPY migrations /app/migrations
ENV APP_ADDR=:8080 UPLOAD_DIR=/data/uploads
WORKDIR /app
USER app
EXPOSE 8080
CMD ["api"]
