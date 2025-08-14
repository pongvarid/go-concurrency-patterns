# Go Concurrency Patterns — Examples

This repository contains small, runnable examples of common goroutine/channel patterns.

## Quick start

```bash
# 1) Enter the project
cd go-concurrency-patterns

# 2) (Optional) Tidy modules for errgroup example
go mod tidy

# 3) Run any example:
go run ./cmd/hello-goroutine
go run ./cmd/channel-unbuffered
go run ./cmd/channel-buffered
go run ./cmd/select-timeout
go run ./cmd/context-cancel
go run ./cmd/fanout-fanin
go run ./cmd/worker-pool
go run ./cmd/pipeline
go run ./cmd/rate-limit-ticker
go run ./cmd/semaphore
go run ./cmd/errgroup
```

## Examples

- `hello-goroutine` — minimal goroutine intro.
- `channel-unbuffered` — sync via unbuffered channels.
- `channel-buffered` — decoupling with buffered channels.
- `select-timeout` — multiplexing + timeout with `select` and `time.After`.
- `context-cancel` — cancellation propagation with `context.WithTimeout`.
- `fanout-fanin` — scatter work to N workers and gather results.
- `worker-pool` — WaitGroup + channel closing pattern.
- `pipeline` — stage-by-stage transformation via channels.
- `rate-limit-ticker` — throttle with `time.Ticker`.
- `semaphore` — limit concurrency using a buffered channel as a semaphore.
- `errgroup` — run parallel tasks and fail fast on the first error.

> All examples are small single-file programs under `cmd/<example>/main.go`.
