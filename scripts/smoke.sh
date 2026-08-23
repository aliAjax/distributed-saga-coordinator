#!/bin/sh
set -eu
base="${SAGA_BASE_URL:-http://127.0.0.1:8090}"
curl -fsS "$base/healthz" >/dev/null
curl -fsS -X POST "$base/api/v1/definitions" -H 'content-type: application/json' -d '{"id":"smoke-definition","name":"abstract-resource","version":1,"timeout_seconds":30,"steps":[{"id":"reserve","forward":{"name":"reserve","participant":"resource-a","timeout_seconds":1,"max_attempts":1},"compensation":{"name":"release","participant":"resource-a","timeout_seconds":1,"max_attempts":1}}]}' >/dev/null
curl -fsS -X POST "$base/api/v1/definitions/smoke-definition/validate" >/dev/null
curl -fsS -X POST "$base/api/v1/definitions/smoke-definition/publish" >/dev/null
curl -fsS -X POST "$base/api/v1/executions" -H 'content-type: application/json' -d '{"definition_id":"smoke-definition","idempotency_key":"smoke-1"}' >/dev/null
echo "smoke ok"
