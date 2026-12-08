# syntax=docker/dockerfile:1.7

FROM node:22-alpine AS web-builder
RUN corepack enable && corepack prepare pnpm@10.18.0 --activate
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY web/package.json web/
RUN pnpm --filter @cashewblog/frontend install --frozen-lockfile
COPY web/ web/
RUN pnpm --filter @cashewblog/frontend build

FROM golang:alpine AS go-builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG VERSION=0.2.0
ENV GOTOOLCHAIN=auto
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/embed.go
COPY --from=web-builder /src/web/dist web/dist
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X main.Version=${VERSION}" -o /cashew ./cmd/cashew

FROM alpine:3.21
LABEL org.opencontainers.image.title="CashewBlog" \
      org.opencontainers.image.description="Single-binary Go + Vue 3 personal blog CMS"

RUN apk add --no-cache ca-certificates tzdata tini wget \
    && addgroup -S cashew \
    && adduser -S -G cashew cashew \
    && mkdir -p /app /data /uploads \
    && chown -R cashew:cashew /app /data /uploads

COPY --from=go-builder /cashew /app/cashew

ENV CASHEWBLOG_IN_CONTAINER=true \
    CASHEWBLOG_DATA_DIR=/data \
    CASHEWBLOG_UPLOADS_DIR=/uploads \
    CASHEWBLOG_PORT=8080 \
    GIN_MODE=release

USER cashew
WORKDIR /app
EXPOSE 8080
VOLUME ["/data", "/uploads"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health/live >/dev/null || exit 1

ENTRYPOINT ["/sbin/tini", "--", "/app/cashew"]
