# 01 Direct response

This is the smallest useful Envoy bootstrap.

We are going to follow a single request as it moves through Envoy and see how each part of the configuration affects what happens.

This file is Envoy's bootstrap configuration. It is loaded at startup and defines the behavior used in this example.

In this example, everything is defined inline using `static_resources`, which means Envoy does not fetch configuration from an external control plane.

## What this example does

Run Envoy and send a request:

```bash
curl http://127.0.0.1:10000/
```

Envoy responds with:

```text
Hello from Envoy
```

There is no backend service involved. Envoy receives the request and generates the response itself.

For this example, the request-handling behavior comes from this file. As you read, we will walk through the parts of `envoy.yaml` that participate in handling this request.

## The request flow

Envoy processes requests as a pipeline. A request enters, passes through a series of stages, and results in a response.

```text
client
  |
  v
listener (port 10000)
  |
  v
filter chain
  |
  v
HTTP connection manager
  |
  v
route match
  |
  v
direct response ("Hello from Envoy")
```

For this example, the important request-handling steps are explicitly defined in the configuration.

## Terminology diagram

```text
downstream                                               upstream

[ client ]
    |
    | HTTP request
    v
[ Envoy listener :10000 ]
    |
    | filter chain
    v
[ HTTP connection manager ]
    |
    | route decision
    +-------------------------------> [ cluster ] -------> [ backend service ]
    |
    +-------------------------------> [ direct response ]
```

In this first scenario, the request takes the `direct response` path, so there is no cluster and no upstream service.

## Minimum structure

To run Envoy for this example, you need:

- a listener, to accept traffic
- a filter chain, to process it
- an HTTP connection manager, to understand HTTP
- a route, to decide what to do

Everything else builds on top of this structure.

## Where the request enters

The request first reaches Envoy through a listener. A listener is simply a port Envoy opens to accept incoming traffic.

```yaml
listeners:
  - name: local_listener
    address:
      socket_address:
        address: 127.0.0.1
        port_value: 10000
```

When the client sends a request to `127.0.0.1:10000`, the traffic becomes downstream traffic, meaning traffic coming into Envoy.

## How the request is processed

Once the request enters the listener, it is passed into a filter chain. The filter chain is the core of Envoy's processing model: every request flows through an ordered set of filters.

```yaml
filter_chains:
  - filters:
      - name: envoy.filters.network.http_connection_manager
```

At this point, Envoy is still dealing with raw network traffic. It has not yet interpreted the request as HTTP. That happens in the next step.

## Turning bytes into HTTP

The HTTP connection manager is the component that allows Envoy to understand HTTP. It is implemented as a network filter in the filter chain.

```yaml
- name: envoy.filters.network.http_connection_manager
  typed_config:
    "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
```

When the request reaches this stage, Envoy parses the incoming bytes into an HTTP request. From this point on, Envoy can reason about paths, headers, and methods.

Inside the HTTP connection manager, Envoy runs HTTP filters. These operate at the HTTP level. In this example, the most important one is the router filter, which is responsible for executing the routing decision.

Now that the request is understood as HTTP, Envoy can decide what to do with it.

## Deciding what to do

Envoy uses routing rules to match the request. Routes are grouped under virtual hosts, which match requests based on the Host header and apply a set of routes.

```yaml
route_config:
  virtual_hosts:
    - name: local_service
      domains: ["*"]
      routes:
        - match:
            prefix: "/"
```

This configuration matches any request whose path starts with `/`.

Once a route matches, Envoy must take an action.

## Returning a response directly

Instead of forwarding the request to an upstream service, this example uses a direct response. This is a routing action where Envoy generates the HTTP response itself.

```yaml
direct_response:
  status: 200
  body:
    inline_string: "Hello from Envoy\n"
```

When the route matches, Envoy immediately returns the response. The request never leaves Envoy.

Because this example uses a direct response, no cluster is needed.

Even though no upstream call is made, the router filter is still required. It is responsible for executing the route action, including direct responses.

## What is not happening

In this example:

- no upstream service is called
- no cluster is defined
- no external network request is made

Envoy receives the request and responds immediately.

## A note on `typed_config`

You will notice parts of the configuration that use `typed_config`. These appear whenever Envoy is configuring a pluggable component, such as a filter or an access logger.

```yaml
typed_config:
  "@type": <protobuf type URL>
```

The `name` identifies which extension is being used, while the `@type` specifies the exact protobuf schema Envoy should use to interpret the configuration. The remaining fields must match that schema.

If you see `typed_config`, you are looking at an extension point.

## Try it

Change the response body:

```yaml
inline_string: "Changed response\n"
```

Restart Envoy and run:

```bash
curl http://127.0.0.1:10000/
```

You should see your updated response.

## Run it

```bash
envoy --mode validate -c ./envoy.yaml
./run.sh
curl http://127.0.0.1:10000/
```

## What to take away

Envoy is entirely driven by configuration. A request enters through a listener, passes through a filter chain, is interpreted as a protocol, matched by routing rules, and results in an action.

In real systems, that action is usually forwarding the request to a backend service. That is the next step.
