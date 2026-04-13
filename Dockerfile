# syntax=docker/dockerfile:1.7

FROM node:20-alpine AS web-builder
WORKDIR /web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.23-alpine AS go-builder
WORKDIR /src
RUN apk add --no-cache ca-certificates
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/file-manager ./cmd/server

FROM alpine:3.20
WORKDIR /app
RUN addgroup -S app && adduser -S app -G app
COPY --from=go-builder /out/file-manager /app/file-manager
COPY --from=web-builder /web/dist /app/web/dist
RUN mkdir -p /app/data && chown -R app:app /app
USER app
EXPOSE 8080
ENV APP_PORT=8080
ENV ROOT_PATH=/app/data
ENV MAX_UPLOAD_SIZE=100MB
ENV ALLOW_HIDDEN_FILES=false
ENV AUTH_ENABLED=false
ENV STATIC_DIR=/app/web/dist
ENTRYPOINT ["/app/file-manager"]
