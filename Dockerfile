# syntax=docker/dockerfile:1.7
# The build stage runs on the build machine and cross-compiles, so an arm64
# image needs no emulation. The binary is static and has no third-party modules.
FROM --platform=$BUILDPLATFORM golang:1.26.11-alpine@sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=$VERSION" -o /out/signpost ./cmd/signpost

# Includes CA roots (Let's Encrypt surfaces are probed over TLS) and runs as uid 65532.
FROM cgr.dev/chainguard/static@sha256:599c3cd7597b84aa149c4282beecc8c6d4e1cb5c95dc8d982e70cd0a2a9147a2
COPY --from=build /out/signpost /app/signpost
EXPOSE 8080
ENTRYPOINT ["/app/signpost"]
