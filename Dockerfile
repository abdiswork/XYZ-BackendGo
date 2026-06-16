FROM golang:1.22-alpine AS build
ENV GOTOOLCHAIN=auto
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /out/api /app/api
RUN mkdir -p /app/uploads && chown -R appuser /app/uploads
USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/api"]
