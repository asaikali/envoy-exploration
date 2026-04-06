# 02 Cloud Foundry packaging

This scenario keeps the same direct-response behavior as scenario 01, but changes the focus from "how Envoy handles a request" to "how Envoy gets packaged and launched on Cloud Foundry."

The deployed app still just returns:

```text
Hello from Envoy
```

The new part is how the binary and config reach the platform.

## What this scenario teaches

- how to deploy Envoy with the binary buildpack
- how `cf push` uploads both the Envoy binary and the config files
- how to keep the binary and config together in an `envoy/` directory
- how to start Envoy through a `Procfile`

## Layout

```text
manifest.yml          ← used locally by cf push, not uploaded as an app file
fetch-envoy.sh        ← downloads the Linux Envoy binary into envoy/envoy
run.sh                ← local-only helper to start Envoy on your machine
envoy/
  envoy               ← Linux binary (fetched by fetch-envoy.sh, git-ignored)
  envoy.yaml          ← Envoy config (same direct-response as scenario 01)
  Procfile             ← tells CF how to start the web process
```

The `manifest.yml` points `cf push` at the `envoy/` directory and selects the `binary_buildpack`. Cloud Foundry uploads everything in `envoy/` as the app root — the binary, the config, and the Procfile travel together.

Note: `.gitignore` does not control which files `cf push` uploads. If you want to exclude files from upload, use `.cfignore`.

## Port assumption

`envoy/envoy.yaml` uses a fixed listener port of `8080`. This assumes your Cloud Foundry foundation routes HTTP traffic to app port `8080`.

## Deploy

```bash
./fetch-envoy.sh      # download the Linux Envoy binary
cf push               # upload and start
```

`fetch-envoy.sh` downloads an Envoy release binary from GitHub into `envoy/envoy`. See the script for version and override options.

By default the manifest uses the app name `envoy-direct-response-cf`. Change that in `manifest.yml` if needed.

## What happens during cf push

```text
1. cf push reads manifest.yml and uploads the envoy/ directory
2. Binary buildpack stages the app
3. CF reads the Procfile and starts the web process
4. Envoy starts with the uploaded config
```

The Procfile starts Envoy with two flags beyond the config path:

- `--disable-hot-restart`: CF injects its own Envoy sidecar (visible as `PROXY/0` in `cf logs`) into every app container for route integrity. That sidecar uses the default hot restart domain socket at `base_id=0`. Without this flag, the app's Envoy tries to bind the same socket and crashes with `unable to bind domain socket ... errno=98`. This flag skips the shared memory and domain socket setup entirely, avoiding the collision. It is also correct for the deployment model: CF manages restarts by destroying and recreating containers, so there is never a second Envoy process to hand off connections to.
- `--log-level warning`: Envoy logs its full extension inventory at `info` level on startup. CF enforces a per-instance log rate limit (16KB/sec by default), and the inventory output can exceed that limit, hiding real startup errors behind `app instance exceeded log rate limit`. Setting the level to `warning` keeps the inventory out of the logs so actual errors remain visible.

## Health check

The manifest configures an HTTP health check against `/` on the app port (8080). CF's HTTP health check can only reach the app's main port — there is no way to specify a different port.

Envoy has a built-in `/ready` endpoint on its admin interface, which is the standard readiness check used on Kubernetes. However, the admin interface runs on a separate port (typically 9901), so CF's health check cannot reach it. For this scenario, the direct-response route at `/` returns 200 and proves the HTTP stack is working, which is sufficient. In later scenarios with upstream clusters, the admin `/ready` endpoint becomes more useful because it reflects whether clusters have finished initializing — at that point it may be worth enabling the admin interface and using `cf ssh` to check `/ready` manually.

## Validate and run locally

```bash
envoy --mode validate -c ./envoy/envoy.yaml   # check config
./run.sh                                       # start locally
```

`run.sh` uses the Envoy binary on your machine (not the downloaded Linux binary) and the config from `./envoy/envoy.yaml`.

## What to take away

For Cloud Foundry, the problem is not just "what should Envoy do?" It is also "how do the binary and config arrive in the app container, and how does the platform start them?"

This scenario gives the minimum answer:

- download the Linux Envoy binary into the app directory
- keep the config next to the binary
- use the binary buildpack
- start Envoy through `Procfile`
