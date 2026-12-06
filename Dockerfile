# syntax=docker/dockerfile:1
# One image, one binary: the React app is built, embedded into the Go binary with embed.FS, and
# the binary also embeds migrations, content and config. The final stage holds nothing else.

# 1. Frontend → internal/webui/dist
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY config/app.json /src/config/app.json
COPY web/ ./
RUN npm run build

# 2. Go binary with the frontend embedded (-tags embedweb)
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/webui/dist ./internal/webui/dist
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -tags embedweb -trimpath \
      -ldflags="-s -w -X main.version=${VERSION}" -o /out/logicle ./cmd/logicle

# 3. Runtime: distroless, non-root, no shell
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/logicle /app/logicle
ENV PORT=8080 LOG_FORMAT=json
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/logicle"]
CMD ["serve"]
