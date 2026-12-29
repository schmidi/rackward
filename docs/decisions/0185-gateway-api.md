# 0185 — The Gateway API

Status: accepted
Date: 2026-12-29

## Context
0139 reads Ingresses and Knative domains. Clusters that use the Gateway API instead got no names, uptime checks, certificates
or lines on the Cluster page.

## Decision
- **`Gateway` and `HTTPRoute` in `gateway.networking.k8s.io/v1`**, GET like the rest. A route counts when it hangs on a
  Gateway that didn't refuse it; a mesh's route (parent: a service) answers no name from outside.
- Names: the route's, else its listeners'. HTTPS when an HTTPS listener it hangs on takes the name. A rule without backends
  (a redirect) and a backend of weight 0 are no route.
- **A Gateway's addresses** are entrances too, and its names' certificates are read there, not at the Ingress controller.
- **Filters and header matches are not decoded:** they can hold tokens.
- A cluster without the API says nothing. A refused list is a warning only when the API group exists, so a role made before
  is noticed.

## Consequences
- The role needs `gateways` and `httproutes`; existing installations recreate it.
- Not read: `GRPCRoute`, `TLSRoute`, Traefik's `IngressRoute`, `ReferenceGrant`. Not tried against a real cluster.
