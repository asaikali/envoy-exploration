# envoy-exploration

Minimal local Envoy setup for learning the basics.

## What you need

- `envoy` installed and on your `PATH`
- A bootstrap config file: `envoy.yaml`
- Optional convenience script: `run-envoy.sh`

## Run it

Validate the config:

```bash
envoy --mode validate -c ./envoy.yaml
```

Start Envoy from this repo:

```bash
./run-envoy.sh
```

Then hit the listener:

```bash
curl http://127.0.0.1:10000/
```

Check the admin interface:

```bash
curl http://127.0.0.1:9901/server_info
curl http://127.0.0.1:9901/config_dump
```

## What this config does

- Opens an HTTP listener on `127.0.0.1:10000`
- Returns a fixed response without needing any upstream service
- Opens the Envoy admin interface on `127.0.0.1:9901`

This is the smallest useful starting point. Once you want Envoy to proxy to a real backend, the next thing to add is a `clusters` section and a `route` that points to that cluster.
