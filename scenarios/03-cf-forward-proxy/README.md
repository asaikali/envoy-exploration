# 03 Cloud Foundry forward proxy

This scenario configures Envoy as an HTTP forward proxy and deploys it to Cloud Foundry. It builds on the CF packaging from scenario 02 but replaces the direct-response behavior with dynamic forwarding to upstream targets.

## What this scenario teaches

- how to configure Envoy as an HTTP forward proxy
- how `allow_absolute_url` enables proxy-style request handling
- how the dynamic forward proxy filter and cluster work together
- why a forward proxy cannot be tested through GoRouter

## How an HTTP forward proxy works

When a client uses an HTTP proxy, it sends the full target URL in the request line:

```text
GET http://httpbin.org/get HTTP/1.1
Host: httpbin.org
```

The proxy resolves the target host, opens a connection to it, forwards the request, and relays the response back to the client.

This is different from a reverse proxy, where the client connects to the proxy's own hostname and the proxy decides where to forward based on routing rules. In forward proxy mode, the client tells the proxy where to go.

## Envoy config

Three things make this config a forward proxy:

1. **`allow_absolute_url: true`** on the HTTP connection manager tells Envoy to accept proxy-style requests with absolute URLs in the request line. Without this, Envoy would reject them.

2. **`envoy.filters.http.dynamic_forward_proxy`** resolves the target hostname from the request at runtime and caches the DNS result. The `dns_cache_config` is shared between the filter and the cluster so they use the same cache.

3. **`envoy.clusters.dynamic_forward_proxy`** is a cluster that creates upstream connections on the fly based on the DNS results from the filter. It uses `lb_policy: CLUSTER_PROVIDED` because the dynamic forward proxy cluster manages its own load balancing.

## Why you cannot test this through GoRouter

When a client sets `HTTP_PROXY`, it sends the request to the proxy address but sets the `Host` header to the **target** hostname (e.g., `Host: httpbin.org`). GoRouter sees that Host header, doesn't recognize it as a CF route, and returns 404. The request never reaches your Envoy.

This is a fundamental limitation: GoRouter is an L7 HTTP reverse proxy that routes based on the Host header. Forward proxy traffic sets the Host header to the target, not the proxy.

To test the forward proxy on CF, use `cf ssh` to reach Envoy directly on `localhost:8080` inside the container, bypassing GoRouter.

If you need external clients to reach the forward proxy, you would need CF TCP routing, which provides a raw TCP port that bypasses GoRouter entirely.

## Layout

```text
manifest.yml          ← used locally by cf push, not uploaded as an app file
fetch-envoy.sh        ← downloads the Linux Envoy binary into envoy/envoy
run.sh                ← local-only helper to start Envoy on your machine
test-proxy.sh         ← tests the proxy locally or on CF via cf ssh
envoy/
  envoy               ← Linux binary (fetched by fetch-envoy.sh, git-ignored)
  envoy.yaml          ← forward proxy config
  Procfile             ← tells CF how to start the web process
```

## Deploy

```bash
./fetch-envoy.sh      # download the Linux Envoy binary
cf push               # upload and start
```

## Test

Locally (start Envoy with `./run.sh` first):

```bash
./test-proxy.sh local
```

This sets `HTTP_PROXY=http://localhost:8080` and curls `http://httpbin.org/get` through the proxy.

On CF (after `cf push`):

```bash
./test-proxy.sh cf
```

This runs the same test inside the CF container via `cf ssh`, bypassing GoRouter.

You can override the target URL:

```bash
TARGET_URL=http://example.com ./test-proxy.sh local
```

## Health check

The manifest uses a `port` health check rather than HTTP. A forward proxy does not serve its own content at `/` — a request to `GET / HTTP/1.1` would be forwarded to whatever the Host header says, which is not useful for health checking.

## Validate and run locally

```bash
envoy --mode validate -c ./envoy/envoy.yaml   # check config
./run.sh                                       # start locally
```

## Why HTTPS proxying via CONNECT does not work on CF

Envoy supports HTTPS proxying via the HTTP CONNECT method. The client sends `CONNECT host:443`, Envoy opens a TCP tunnel to the target, and the client performs TLS through the tunnel. The Envoy config for this requires three additions:

1. `codec_type: HTTP1` on the HCM (the default `AUTO` codec rejects CONNECT with 404)
2. `upgrade_configs: [{upgrade_type: CONNECT}]` on the HCM to enable CONNECT upgrades
3. A route with `connect_matcher: {}` and `connect_config: {}` to match CONNECT requests and set up the tunnel

This works locally. On CF, it fails with `426 Upgrade Required` (DPE — Downstream Protocol Error).

The cause: TAS with route integrity uses iptables DNAT rules inside each container to redirect all inbound traffic through CF's sidecar PROXY (visible as `PROXY/0` in `cf logs`). This includes `apps.internal` c2c traffic. The sidecar handles regular HTTP requests correctly (which is why HTTP proxying works), but it does not support the CONNECT method. When the sidecar receives CONNECT, it forwards a malformed request to the app's Envoy, which sees garbled bytes and returns DPE.

The `--protocol tcp` flag on `cf add-network-policy` controls **firewall rules** on the overlay network. It does not bypass the sidecar — the sidecar interception happens via iptables inside the destination container, which is a separate mechanism.

To enable CONNECT on CF, you would need either:

- **CF TCP routing**: a raw TCP port that bypasses both GoRouter and the sidecar entirely (requires a TCP domain configured by the platform operator)
- **Disabling route integrity** for the proxy app (if the platform allows it)

## What to take away

An HTTP forward proxy requires three things in the Envoy config: absolute URL support on the listener, a dynamic forward proxy filter to resolve target hosts, and a dynamic forward proxy cluster to create upstream connections on the fly.

On Cloud Foundry, HTTP proxying works between apps via `apps.internal` with container-to-container networking. HTTPS proxying via CONNECT does not work because CF's route integrity sidecar intercepts c2c traffic and does not support the CONNECT method. External access to the forward proxy requires CF TCP routing to bypass GoRouter.
