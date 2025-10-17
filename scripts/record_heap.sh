#!/usr/bin/env bash
set -e
echo "Fetching heap profile"
curl -sS -o heap.prof "http://localhost:6060/debug/pprof/heap"
echo "Opening pprof web UI on :8082"
go tool pprof -http=:8082 heap.prof
