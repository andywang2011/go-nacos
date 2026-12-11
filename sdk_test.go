package nacos

import "testing"

// C10: SDK v2 talks gRPC; the transport must stay encrypted whenever the scheme
// is https.
func TestSDKConfigTransport(t *testing.T) {
	base := Config{Address: "n.example", Port: 8848, Username: "u", Password: "p", NamespaceID: "ns", DataID: "d", Group: "g"}
	for _, tc := range []struct {
		scheme   string
		grpc     uint64
		tls      bool
		wantGRPC uint64
	}{
		{"", 0, true, 0},
		{"http", 0, false, 0},
		{"https", 19848, true, 19848},
	} {
		cfg := base
		cfg.Scheme, cfg.GrpcPort, cfg.TLSCAFile = tc.scheme, tc.grpc, "/ca.pem"
		if err := cfg.Validate(); err != nil {
			t.Fatal(err)
		}
		client, server := sdkConfig(cfg)
		if !client.TLSCfg.Appointed || client.TLSCfg.Enable != tc.tls || client.TLSCfg.TrustAll || server.GrpcPort != tc.wantGRPC {
			t.Errorf("%q: tls=%+v grpc=%d", tc.scheme, client.TLSCfg, server.GrpcPort)
		}
		if tc.tls && client.TLSCfg.CaFile != "/ca.pem" {
			t.Errorf("%q: ca=%q", tc.scheme, client.TLSCfg.CaFile)
		}
	}
}
