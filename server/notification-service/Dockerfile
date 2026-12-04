# ---- build ----
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Migrations compile into the binary, so the image needs no source files.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app . \
 && mkdir -p /out/storage/logs /out/storage/app

# ---- run ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/app /app/app
COPY --from=build --chown=nonroot:nonroot /out/storage /app/storage
# SERVER_PORT and the other settings come from server/.env (see docker-compose.yml).
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0
USER nonroot:nonroot
# Serve:    docker run notification-service
# Migrate:  docker run notification-service migrate --force
ENTRYPOINT ["/app/app"]
