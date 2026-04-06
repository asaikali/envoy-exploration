import os
import sys

from flask import Flask, request, jsonify
import requests as http_client

app = Flask(__name__)


@app.route("/")
def health():
    return {"status": "ok", "http_proxy": os.environ.get("HTTP_PROXY", "")}


@app.route("/fetch")
def fetch():
    url = request.args.get("url")
    if not url:
        return jsonify({"error": "url query parameter is required"}), 400

    resp = http_client.get(url)

    print(f"--- proxied request to {url} ---", file=sys.stdout)
    print(f"status: {resp.status_code}", file=sys.stdout)
    for name, value in resp.headers.items():
        print(f"{name}: {value}", file=sys.stdout)
    print("", file=sys.stdout)
    print(resp.text, file=sys.stdout)
    print("--- end ---", file=sys.stdout)
    sys.stdout.flush()

    try:
        body = resp.json()
    except ValueError:
        body = resp.text

    return jsonify(
        {
            "proxied_url": url,
            "status_code": resp.status_code,
            "body": body,
        }
    )
