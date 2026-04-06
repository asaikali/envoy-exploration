# 04 External authorization

This scenario introduces Envoy's external authorization filter (`ext_authz`). A Go gRPC server implements the authorization check: it denies requests without an `Authorization` header and appends `_updated` to the header value on requests that have one.

The upstream is httpbin.org, which echoes request headers back as JSON so you can see the manipulated header in the response.

## What this scenario teaches

- how the `ext_authz` HTTP filter integrates with the request pipeline
- how to implement the `CheckService` gRPC API in Go
- how the authz server can deny requests or modify headers before they reach the upstream
- how to configure a gRPC cluster for ext_authz (HTTP/2 required)
- how to configure an HTTPS upstream cluster with TLS and SNI

## Request flow

```text
client
  |
  v
listener (port 10000)
  |
  v
HTTP connection manager
  |
  v
ext_authz filter ──── gRPC ────> authz server (port 10003)
  |                                  |
  |  <── deny (403) ────────────────-+  (no Authorization header)
  |  <── allow + replace header ────-+  (Authorization header present)
  |
  v
router
  |
  v
httpbin cluster (httpbin.org:443)
  |
  v
response (echoed headers show reversed Authorization value)
```

## How ext_authz works

The `ext_authz` filter sits before the router in the HTTP filter chain. When a request arrives, the filter pauses it and makes a gRPC call to the authz server with the request attributes (method, path, headers).

The authz server returns one of two responses:

- **Denied**: Envoy returns the denied response directly to the client. The request never reaches the upstream.
- **OK**: Envoy continues processing the request. The authz server can include header modifications in the OK response — Envoy applies them to the request before forwarding it upstream.

The `failure_mode_allow: false` setting means that if the authz server is unreachable, Envoy denies the request (fail closed).

## The authz server

The Go server implements the `envoy.service.auth.v3.Authorization/Check` gRPC method.

- If the request has no `authorization` header (Envoy normalizes header keys to lowercase), the server returns a denied response with HTTP 403.
- If the header exists, the server appends `_updated` to the value and returns an OK response with a header override that replaces `authorization` with the result.

The header replacement works through `OkHttpResponse.Headers` — each entry specifies a header key and value that Envoy sets on the request before forwarding upstream.

## Envoy config details

Two clusters are defined:

- **ext_authz_cluster**: a static cluster pointing at `127.0.0.1:10003` (the Go gRPC server). It uses `http2_protocol_options` because gRPC requires HTTP/2.
- **httpbin**: a `STRICT_DNS` cluster pointing at `httpbin.org:443` with a TLS transport socket and `sni: httpbin.org` for TLS SNI negotiation.

The route uses `host_rewrite_literal: httpbin.org` so the upstream sees the correct Host header instead of `127.0.0.1:10000`.

## Layout

```text
envoy.yaml              ← Envoy config with ext_authz filter and two clusters
run-envoy.sh             ← starts Envoy
run-authz.sh             ← starts the Go authz server
test.sh                  ← curl commands to exercise both deny and allow paths
authz-server/
  main.go                ← Go gRPC server implementing CheckService
  go.mod                 ← Go module definition
  go.sum                 ← dependency checksums
```

## Run

In one terminal, start the authz server:

```bash
./run-authz.sh
```

In a second terminal, start Envoy:

```bash
./run-envoy.sh
```

## Test

In a third terminal:

```bash
./test.sh
```

Test 1 sends a request with no `Authorization` header and expects a 403:

```text
missing authorization header
HTTP status: 403
```

Test 2 sends `Authorization: Bearer MySecretToken` and expects httpbin to echo back the modified value:

```json
{
    "headers": {
        "Authorization": "Bearer MySecretToken_updated",
        ...
    }
}
```

## What to take away

The ext_authz filter lets you delegate authorization decisions and request transformations to an external service without modifying Envoy's core routing. The authz server sees the full request context and can deny, allow, or modify headers before the request reaches the upstream.
