# 0135 — A container image next to the native install

Status: proposed
Date: 2026-12-26
Amends: 0002 (native deployment: "no container image in v1")

## Context
Decision 0002 chose a native binary under systemd and said "no container image in v1". Rackward is now past v1.20, and a
number of homelabs run everything else on Kubernetes or Docker and have no host to put a systemd unit on. The binary is already
static (`CGO_ENABLED=0`), embeds the web UI and needs no runtime files, so an image is a thin wrapper.

## Decision
- **A `Dockerfile` in the repository root**, three stages: the web UI (`node:22-alpine`), the binary (`golang`, cross-compiled on the build platform
  for `TARGETARCH`, same flags as `make build`) and a runtime on `gcr.io/distroless/static-debian12:nonroot`.
- **Runs as UID/GID 65532**, nothing else in the image: no shell, no package manager. CA certificates and tzdata come with the base.
- **Config and data are mounted, not baked in:** `RACKWARD_CONFIG=/config/config.yaml`, data in the volume `/data` (set `storage.path: /data/rackward.db`).
  Secrets are `RACKWARD_*` environment variables, as with the systemd `EnvironmentFile`.
- **Ports:** `8080/tcp` (UI, API, `/healthz`) and `5514` UDP + TCP (syslog). The image has no `HEALTHCHECK` (no shell or curl in it); orchestrators use
  `GET /healthz`.
- **Works with `--read-only --cap-drop ALL --security-opt no-new-privileges`.** Demo mode additionally needs a writable `/tmp`.
- **ICMP service checks** need `net.ipv4.ping_group_range` to include the container's GID (unprivileged ping, see `internal/checks/probe.go`), or `CAP_NET_RAW`.
  The image does not add the capability.
- The native install stays the primary, documented way. Publishing the image (registry, tags, signing) is a separate step.

## Consequences
- The Dockerfile is a new thing to keep working: `make dist` and the image share the build flags, so a change to one needs the other checked.
- Rackward must be reachable from the container to the devices it reads (LLDP-free: it only uses IP, SNMP and the vendor APIs), so host
  networking is not needed, but the container network must route to the lab's VLANs.
