# syntax=docker/dockerfile:1
# Rackward container image (decision 0135). Same static binary as `make build`, in a
# distroless image: no shell, runs as UID/GID 65532, CA certificates and tzdata included.
#
#   docker build -t rackward .
#   docker run --rm -p 8080:8080 -v rackward-data:/data rackward serve --demo -listen :8080
#
# Mount the config at /config/config.yaml and a volume at /data (set storage.path to
# /data/rackward.db). Secrets go in as RACKWARD_* environment variables.

ARG NODE_VERSION=22
ARG GO_VERSION=1.27.5

# --- Web UI (embedded into the binary by go:embed) ---
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

# --- Static binary, built natively on the build platform and cross-compiled ---
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath \
      -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.date=${DATE}" \
      -o /out/rackward ./cmd/rackward \
    && mkdir -p /out/data /out/config

# --- Runtime ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/rackward /usr/local/bin/rackward
COPY --from=build --chown=65532:65532 /out/data /data
COPY --from=build /out/config /config
WORKDIR /data
ENV RACKWARD_CONFIG=/config/config.yaml
EXPOSE 8080/tcp 5514/udp 5514/tcp
VOLUME ["/data"]
USER 65532:65532
# Liveness/readiness: GET /healthz on the server port (the image has no shell or curl,
# so use an httpGet probe in Kubernetes).
ENTRYPOINT ["/usr/local/bin/rackward"]
CMD ["serve"]
