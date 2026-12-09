package api

// Buf (https://github.com/bufbuild/buf) is a protoc replacement that is
// a Golang-based tool, so it is easier to integrate with Go projects.
// It promises to be faster and more handy than the standard protoc tool.
// However it doesn't matter because protoc was working fine anyway.
// With this tool, we can maintain whole protobuf toolchain (runner + plugins)
// in a single place.
//
// Buf is configured using a buf.yaml file, which specifies the directories
// containing the protobuf files and a buf.gen.yaml file, which specifies the
// generation rules, including which plugins to use and their configurations.

//go:generate protoc "--go_prefix=go tool" "--go-grpc_prefix=go tool" --proto_path=. --go_out=. --go-grpc_out=. agent.proto
