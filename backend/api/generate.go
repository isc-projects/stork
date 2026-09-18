package api

// Ensure that the plugins are installed.
// Then, generate the Protoc files.
//go:generate go tool protoc-gen-go-grpc --version
//go:generate go tool protoc-gen-go --version
//go:generate go tool buf generate
