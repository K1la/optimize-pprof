.PHONY: run build test bench benchstat cpu-profile mem-profile trace load clean

run:
	go run ./cmd/server

build:
	go build -o bin/server ./cmd/server

test:
	go test ./... -v

bench:
	go test ./internal/handler -bench . -run none -benchmem -count 3

benchstat:
	@if exist before.txt if exist after.txt ( \
		bash -c "benchstat before.txt after.txt"; \
	) else ( \
		echo Generate before.txt and after.txt using: go test -bench . ^> before.txt; \
	)

cpu-profile:
	curl -sS -o /dev/null "http://localhost:6060/debug/pprof/profile?seconds=30"
	go tool pprof -http=:8081 http://localhost:6060/debug/pprof/profile

mem-profile:
	curl -sS -o /dev/null "http://localhost:6060/debug/pprof/heap"
	go tool pprof -http=:8082 http://localhost:6060/debug/pprof/heap

trace:
	curl -sS -o trace.out "http://localhost:6060/debug/pprof/trace?seconds=10"
	go tool trace trace.out

load:
	go run ./tools/loadgen -q 20 -d 15s -url http://localhost:8080/heavy

clean:
	rm -rf bin
