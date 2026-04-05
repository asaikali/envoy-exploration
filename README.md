# envoy-exploration

Envoy learning repo organized as small runnable scenarios.

Right now this repo focuses on a single starting point:

- [scenario 01: direct response](./scenarios/01-direct-response/README.md)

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

## Next

Once scenario 01 is solid, the next scenario can introduce a real upstream and forwarding behavior, or deployment concerns such as how to run Envoy in a target platform environment.

## Official docs

- [Bootstrap configuration](https://www.envoyproxy.io/docs/envoy/latest/configuration/overview/bootstrap.html)
- [HTTP routing](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_conn_man/route_matching)
