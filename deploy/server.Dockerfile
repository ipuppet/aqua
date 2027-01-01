# Build context is the repository root (see deploy/compose.yaml).
FROM golang:1.27.3 AS build
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download
COPY server/ ./
ARG SERVICE
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./services/${SERVICE}/cmd

FROM alpine:3.25
RUN addgroup -S app && adduser -S app -G app \
    && mkdir -p /app/server/storage/image /app/server/config \
    && chown -R app:app /app
WORKDIR /app/server
COPY --from=build /out/server ./server
COPY server/storage ./storage
USER app
ENTRYPOINT ["/app/server/server"]
