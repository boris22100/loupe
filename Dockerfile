FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS builder
ARG TARGETOS=linux
ARG TARGETARCH=amd64
WORKDIR /src
COPY go.mod ./
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -ldflags="-s -w" -o /loupe ./cmd/loupe

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 1000 loupe
WORKDIR /app
COPY --from=builder /loupe /usr/local/bin/loupe
RUN mkdir -p /app/data && chown -R loupe:loupe /app
USER loupe
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/loupe"]
