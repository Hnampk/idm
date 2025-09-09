install-tools-macos:
	brew install bufbuild/buf/buf
	brew install protoc
	brew install protobuf

	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.34.2
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.4.0
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.20.0
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.20.0
	go install github.com/envoyproxy/protoc-gen-validate@v1.0.2

generate:
	buf dep update protos
	buf generate \
		--template ./protos/buf.gen.yaml \
		--path ./protos/idm \
		-o ./protos/
	
start:
	go run cmd/*.go
