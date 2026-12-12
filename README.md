# go-nacos

Testable Nacos configuration client: download remote YAML, watch changes, and write local config files with read-back verification.

## Install

```bash
go get github.com/andywang2011/go-nacos@latest
```

### Server requirements

Nacos 2.x or later. This package never reads environment variables: the caller builds `Config` (from its own env, flags or secret store), optionally using `LoadMetaFromYAML(...).Apply(cfg)` for data id and group. Besides the HTTP port, the gRPC port (HTTP port + 1000, or `Config.GrpcPort`) must be reachable. With the default `https` scheme the gRPC channel uses TLS too.

## Quick start

```go
	cfg := nacos.Config{
		Address:     "nacos.example.com",
		Port:        8848,
		Username:    "app",
		Password:    "from-your-secret-store",
		NamespaceID: "prod",
		DataID:      "app.yaml",
		Group:       "DEFAULT_GROUP",
	}
	client, err := nacos.NewClient(cfg)
	if err != nil {
		// handle
	}
	content, err := client.Download(context.Background())
	_ = content
```

## Examples

Runnable, compile-checked examples live in the `example_test.go` files and render on pkg.go.dev: see `ExampleClient_Watch` and the other `Example*` functions. Examples that need a live server are compiled but not run.

## License

MIT — see [LICENSE](LICENSE).
