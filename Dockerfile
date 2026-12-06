FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine AS builder

WORKDIR /src
RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
ARG VERSION=0.8.4
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X github.com/boris22100/loupe/internal/version.Version=${VERSION}" -o /out/loupe ./cmd/loupe && \
    mkdir -p /out/config /out/data

FROM scratch

WORKDIR /app
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder --chown=1000:1000 /out/loupe /app/loupe
COPY --from=builder --chown=1000:1000 /out/config /app/config
COPY --from=builder --chown=1000:1000 /out/data /app/data

USER 1000:1000
EXPOSE 8080

ENTRYPOINT ["/app/loupe"]
