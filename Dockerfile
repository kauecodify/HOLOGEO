FROM golang:1.27-alpine AS build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -o /out/hologeo ./cmd/hologeo

FROM alpine:3.20
RUN adduser -D -H -u 10001 hologeo
WORKDIR /app
COPY --from=build /out/hologeo /usr/local/bin/hologeo
COPY index.html ./
COPY assets ./assets
USER hologeo
ENV HOLOGEO_ADDR=0.0.0.0:8080
ENV HOLOGEO_WEB_DIR=/app
EXPOSE 8080
HEALTHCHECK CMD wget -qO- http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["/usr/local/bin/hologeo"]
