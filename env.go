package nacos

// Deployment environment variable names shared by all services using go-nacos.
// Callers must not read these keys directly; use LoadConfigFromEnvAndMeta,
// NamespaceFromEnv, and ShouldSkip instead.
const (
	EnvNamespace = "NACOS_NAMESPACE"
	EnvServer    = "NACOS_SERVER"
	EnvPort      = "NACOS_PORT"
	EnvUsername  = "NACOS_USERNAME"
	EnvPassword  = "NACOS_PASSWORD"
	EnvSkip      = "NACOS_SKIP"
	// EnvScheme selects the server scheme ("https" or "http"). Unset means https;
	// plaintext http must be requested explicitly.
	EnvScheme = "NACOS_SCHEME"
	// EnvGrpcPort overrides the gRPC port (default: NACOS_PORT+1000).
	EnvGrpcPort = "NACOS_GRPC_PORT"
	// EnvTLSCAFile names the CA file for an https server with a private CA.
	EnvTLSCAFile = "NACOS_TLS_CA_FILE"
)
