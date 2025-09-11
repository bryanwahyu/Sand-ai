FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod .
RUN go env -w GOPROXY=https://proxy.golang.org,direct
COPY . .
ENV GOTOOLCHAIN=auto
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/api

FROM alpine:3.20
RUN adduser -D -g '' app
USER app
WORKDIR /app
COPY --from=builder /out/server ./server
COPY --chown=app:app . .
EXPOSE 8080
ENTRYPOINT ["/app/server"]
