# syntax=docker/dockerfile:1
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/logicle ./cmd/logicle

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/logicle /app/logicle
# Seed sources ship in the image so `logicle seed` can run as a release/one-off command.
COPY config /app/config
COPY content /app/content
ENV PORT=8080 LOG_FORMAT=json
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/logicle"]
CMD ["serve"]
