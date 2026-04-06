# envoy-exploration

Envoy learning repo organized as small runnable scenarios.

Right now this repo focuses on a single starting point:

- [scenario 01: direct response](./scenarios/01-direct-response/README.md)
- [scenario 02: Cloud Foundry packaging](./scenarios/02-cf-direct-response/README.md)

The goal of scenario 01 is to build a basic mental model for how Envoy handles a request before introducing upstream services, forwarding, deployment concerns, or more advanced filters.

## Why this structure

Each scenario should live in its own directory and be self-contained:

- its own `envoy.yaml`
- its own `README.md`
- its own small helper scripts if needed

That keeps each example focused and makes it easier to learn one concept at a time.

## Repo layout

```text
scenarios/
  01-direct-response/
    envoy.yaml
    README.md
    run.sh
  02-cf-direct-response/
    README.md
    envoy/
      envoy
      envoy.yaml
    fetch-envoy.sh
    manifest.yml
    run.sh
```

## Prerequisites

- `envoy` installed and on your `PATH`
- `curl` for testing the local listener

## Learning path

### 01 Direct response

Files:

- `scenarios/01-direct-response/envoy.yaml`
- `scenarios/01-direct-response/README.md`
- `scenarios/01-direct-response/run.sh`

Learn:

- listener
- HTTP connection manager
- route matching
- direct responses

Run it:

```bash
cd ./scenarios/01-direct-response
envoy --mode validate -c ./envoy.yaml
./run.sh
curl http://127.0.0.1:10000/
```

### 02 Cloud Foundry packaging

Files:

- `scenarios/02-cf-direct-response/README.md`
- `scenarios/02-cf-direct-response/envoy/envoy.yaml`
- `scenarios/02-cf-direct-response/fetch-envoy.sh`
- `scenarios/02-cf-direct-response/manifest.yml`
- `scenarios/02-cf-direct-response/run.sh`

Learn:

- how to package Envoy for `cf push`
- how the Envoy binary gets uploaded with the app bits
- how the config file gets uploaded with the app bits
- how to package the binary and config together under one `envoy/` directory
- how to use the binary buildpack with a `Procfile`
- how local execution differs from CF execution

Run it:

```bash
cd ./scenarios/02-cf-direct-response
./fetch-envoy.sh
cf push
```

## Next

Once scenario 02 is solid, the next scenario can introduce a real upstream and forwarding behavior, or deployment concerns beyond a single direct-response process.

## Official docs

- [Bootstrap configuration](https://www.envoyproxy.io/docs/envoy/latest/configuration/overview/bootstrap.html)
- [HTTP routing](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_conn_man/route_matching)
- [Binary buildpack](https://docs.cloudfoundry.org/buildpacks/binary/index.html)
- [App manifests](https://docs.cloudfoundry.org/devguide/deploy-apps/manifest.html)
