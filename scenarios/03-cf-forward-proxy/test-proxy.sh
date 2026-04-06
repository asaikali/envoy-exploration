#!/bin/sh
#
# Test the forward proxy locally or on CF.
#
# Local (after ./run.sh in another terminal):
#   ./test-proxy.sh local
#
# CF (after cf push of both the proxy and the test app):
#   ./test-proxy.sh cf

set -e

TARGET_URL="${TARGET_URL:-http://httpbin.org/get}"

case "${1:-local}" in
  local)
    echo "--- testing forward proxy at localhost:8080 ---"
    HTTP_PROXY=http://localhost:8080 curl -s -D - "$TARGET_URL"
    ;;
  cf)
    TEST_APP="${TEST_APP:-proxy-test-client}"
    echo "--- testing forward proxy via $TEST_APP ---"
    curl -s "https://${TEST_APP}.apps.tas-ndc.kuhn-labs.com/fetch?url=${TARGET_URL}" | jq
    ;;
  *)
    echo "Usage: $0 [local|cf]"
    echo ""
    echo "  local   test against localhost:8080 (default)"
    echo "  cf      test via the proxy-test-client app on CF"
    exit 1
    ;;
esac
