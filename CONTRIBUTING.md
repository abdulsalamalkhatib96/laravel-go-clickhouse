# Contributing

With Go 1.27.5 run the following from the module root.

```sh
test -z "$(gofmt -l .)"
go mod tidy -diff
go mod verify
go vet ./...
go test ./...
go test -race ./...
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
govulncheck ./...
go test -fuzz=FuzzParseURL -fuzztime=10s .
```

Use the disposable server and both environment variables in the README. Integration requires permission to create and drop generated test databases. Never target production. The tests create random names and clean them up. The benchmark repeats a synthetic batch with stable IDs to measure append cost.

```sh
go test -count=1 -race -tags integration -coverpkg=./... ./...
go test -tags integration -run '^$' -bench=BenchmarkIngest -benchtime=5x -benchmem .
GOOS=darwin GOARCH=arm64 go build ./...
```

Test changes to failure behavior with explicit error assertions. Release tags require owner approval, verified CI, release notes and public clean-consumer checks. Stable releases also require workload-specific capacity measurements, crash recovery validation and security review.
