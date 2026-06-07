# Contributing

Thanks for your interest in improving `skills-similarity`.

## Development

```bash
go build ./...        # compile
go test ./...         # run all tests
go test -race ./...   # run with the race detector
gofmt -l .            # list any unformatted files (should print nothing)
```

CI runs `gofmt`, `go vet`, `go build`, and `go test -race` on every pull
request. Please make sure all four pass locally before opening a PR.

## Guidelines

- Keep changes formatted with `gofmt`.
- Add or update tests for any behaviour change.
- The comparison pipeline is intentionally pluggable: new ways to load skills
  implement `loader.SkillSource`, and new similarity measures implement
  `similarity.Comparer` (optionally `similarity.VectorComparer` for cached
  all-pairs scoring). Prefer extending via these interfaces.

## License

By contributing, you agree that your contributions are licensed under the
project's [MIT License](LICENSE).