# Builds the Prostuti server as one small image: the Go program, its web assets and nothing else.

FROM node:22-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -mod=mod -trimpath -ldflags="-s -w" -o /out/prostuti .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata && rm -rf /var/lib/apt/lists/* \
    && useradd --system --home /app prostuti
WORKDIR /app
COPY --from=binary /out/prostuti /app/prostuti
COPY --from=assets /src/public /app/public
RUN mkdir -p storage/app/public storage/app/private/books storage/app/private/book-pages storage/framework storage/logs && chown -R prostuti /app/storage
USER prostuti
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr
EXPOSE 8000
CMD ["/app/prostuti"]
