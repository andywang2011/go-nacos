# go-nacos

Testable Nacos configuration client: download remote YAML, watch changes, and write local config files with MD5 verification.

## Install

```bash
go get github.com/andywang2011/go-nacos@latest
```

### Server requirements

Nacos 2.x or later. Besides the HTTP port, the gRPC port (HTTP port + 1000, or `Config.GrpcPort`) must be reachable. With the default `https` scheme the gRPC channel uses TLS too.

## Quick start

```go
if nacos.ShouldSkip("") {
	return
}
cfg, err := nacos.LoadConfigFromEnvAndMeta("./config/nacos.yaml", nacos.NamespaceFromEnv())
if err != nil {
	// handle
}
client, err := nacos.NewClient(cfg)
if err != nil {
	// handle
}
content, err := client.Download(context.Background())
_ = content
```

## Examples

```bash
cd go-nacos/examples/watch && go run .
```

## License

MIT — see [LICENSE](LICENSE).
