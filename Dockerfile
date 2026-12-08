# syntax=docker/dockerfile:1

ARG GO_VERSION=1.27

FROM node:22-alpine AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.js svelte.config.js ./
COPY resources ./resources
COPY public ./public
RUN npm run build

FROM golang:${GO_VERSION}-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/public/build ./public/build

ARG APP_VERSION=dev
ARG GIT_COMMIT=none
ARG BUILD_TIME=unknown

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags "-s -w -X app/buildinfo.Version=${APP_VERSION} -X app/buildinfo.Commit=${GIT_COMMIT} -X app/buildinfo.BuildTime=${BUILD_TIME}" \
    -o /out/app .

FROM alpine:3.21 AS runtime
RUN apk add --no-cache ca-certificates tzdata mariadb-client wget \
    && addgroup -g 1000 wms \
    && adduser -D -u 1000 -G wms wms

WORKDIR /srv/app
RUN mkdir -p \
        storage/app/private \
        storage/app/public \
        storage/backups \
        storage/framework/sessions \
        storage/logs \
    && chown -R wms:wms /srv/app

COPY --from=builder --chown=wms:wms /out/app ./app
COPY --from=builder --chown=wms:wms /src/public ./public
COPY --from=builder --chown=wms:wms /src/resources ./resources

USER wms
EXPOSE 8000

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8000/up >/dev/null || exit 1

CMD ["./app", "serve", "--host", "0.0.0.0", "--port", "8000"]
