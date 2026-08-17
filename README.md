# go-tools-kit

Reusable Go packages for common service infrastructure, including HTTP and gRPC helpers, middleware, logging, tracing, storage clients, authentication, metrics, and integrations.

## Requirements

- Go 1.23 or newer

## Install

```bash
go get github.com/observer-mimiron/go-tools-kit
```

Import only the packages your service needs, for example:

```go
import "github.com/observer-mimiron/go-tools-kit/reqid"
```

## Development

```bash
go test ./...
```

The project is released under the MIT License. See [LICENSE](LICENSE).
