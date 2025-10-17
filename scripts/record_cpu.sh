#!/usr/bin/env bash
set -e
echo "Recording 30s CPU profile from http://localhost:6060/debug/pprof/profile"
curl -sS -o cpu.prof "http://localhost:6060/debug/pprof/profile?seconds=30"
echo "Opening pprof web UI on :8081"
go tool pprof -http=:8081 cpu.prof
