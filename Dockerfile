# ---- Build stage ----
ARG GO_VERSION=1.26
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION} AS builder

WORKDIR /src
ENV CGO_ENABLED=0

# Cache go modules
COPY Makefile go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod make deps

# Copy source
COPY . .

# Build with cache; respect buildx TARGETOS/TARGETARCH
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN --mount=type=cache,target=/root/.cache/go-build \
  GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} make VERSION=${VERSION} build

# ---- Final stage ----
FROM gcr.io/distroless/static:nonroot AS final
ARG VERSION=dev

LABEL org.opencontainers.image.title="trackd" \
      org.opencontainers.image.description="Multi-tenant GPS tracking server" \
      org.opencontainers.image.source="https://github.com/vivasoft-ltd/trackd" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}"

# Place binary away from /app to avoid bind-mount collisions
COPY --from=builder /src/bin/trackd /usr/local/bin/trackd

USER nonroot:nonroot
EXPOSE 8989
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/trackd", "healthcheck"]
ENTRYPOINT ["/usr/local/bin/trackd"]
# Pass "serve" or "migrate" as CMD
