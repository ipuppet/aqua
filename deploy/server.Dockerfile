# Build context is the repository root (see deploy/compose.yaml).
FROM golang:1.27-alpine AS build
WORKDIR /src
RUN apk add --no-cache git
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
ARG SERVICE
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./services/${SERVICE}/cmd

FROM alpine:3.25
RUN apk upgrade --no-cache \
    && addgroup -S app && adduser -S app -G app \
    && mkdir -p /app/server/storage/image /app/server/config \
    && chown -R app:app /app
WORKDIR /app/server
COPY --from=build /out/server ./server
COPY server/scripts/entrypoint.sh ./scripts/entrypoint.sh
COPY server/storage ./storage
ENV SERVICE_BIN=/app/server/server
USER app
ENTRYPOINT ["sh", "/app/server/scripts/entrypoint.sh"]
