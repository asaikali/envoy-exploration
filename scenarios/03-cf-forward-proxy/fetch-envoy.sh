#!/bin/sh

ENVOY_VERSION="${ENVOY_VERSION:-1.37.1}"
ENVOY_ASSET="${ENVOY_ASSET:-envoy-${ENVOY_VERSION}-linux-x86_64}"
ENVOY_URL="${ENVOY_URL:-https://github.com/envoyproxy/envoy/releases/download/v${ENVOY_VERSION}/${ENVOY_ASSET}}"

mkdir -p ./envoy
curl -fL "${ENVOY_URL}" -o ./envoy/envoy
chmod +x ./envoy/envoy
