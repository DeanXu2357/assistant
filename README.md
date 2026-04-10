# Assistant

A general-purpose agent assistant system. Provides a standardized task execution model, pluggable IO drivers, and context orchestration — allowing any agent to integrate through adapter interfaces.

Built with Go. Evaluation pipeline (DSPy/RAGAS) in Python.

## Documentation

- [Architecture](docs/architecture.md)

## Development

```bash
go build -o assistant .
go run .
go test ./...
go vet ./...
```

## License

See [LICENSE](LICENSE).
