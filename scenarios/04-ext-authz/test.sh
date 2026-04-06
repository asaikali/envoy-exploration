#!/bin/sh
set -e

echo "=== test 1: no Authorization header (expect 403) ==="
echo ""
curl -s -w "\nHTTP status: %{http_code}\n" http://127.0.0.1:10000/headers

echo ""
echo "=== test 2: with Authorization header (expect 200, reversed value) ==="
echo ""
curl -s http://127.0.0.1:10000/headers -H "Authorization: Bearer MySecretToken" | python3 -m json.tool
