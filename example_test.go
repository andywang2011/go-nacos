package nacos_test

import (
	"context"

	"github.com/andywang2011/go-nacos"
)

func ExampleNewClient() {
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
		return
	}
	content, err := client.Download(context.Background())
	if err != nil {
		return
	}
	_ = content
}
