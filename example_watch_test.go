package nacos_test

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"

	"github.com/andywang2011/go-nacos"
)

// Watch remote Nacos config and rewrite conf.yaml on change (needs a Nacos
// server, so it is compiled but not run). The caller supplies every setting;
// this package never reads environment variables.
func ExampleClient_Watch() {
	meta, err := nacos.LoadMetaFromYAML("./config/nacos.yaml", "prod")
	if err != nil {
		fmt.Println("meta:", err)
		return
	}
	cfg := meta.Apply(nacos.Config{
		Address:     "nacos.example.com",
		Port:        8848,
		Username:    "app",
		Password:    "from-your-secret-store",
		NamespaceID: "prod",
	})
	client, err := nacos.NewClient(cfg)
	if err != nil {
		fmt.Println("client:", err)
		return
	}
	defer func() { _ = client.Close() }()

	out := "./config/conf.yaml"
	if content, err := client.Download(context.Background()); err == nil {
		_ = nacos.WriteConfigFile(out, []byte(content))
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if err := client.Watch(ctx, func(data []byte) error {
		return nacos.WriteConfigFile(out, data)
	}); err != nil {
		fmt.Println("watch:", err)
		return
	}
	<-ctx.Done() // Watch returns immediately; block until a signal arrives.
}
