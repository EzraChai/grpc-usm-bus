gen:
	@protoc \
	--proto_path=./ \
	--go_out=./usmbus-grpc \
	--go_opt=paths=source_relative \
	--go-grpc_out=./usmbus-grpc \
	--go-grpc_opt=paths=source_relative \
	usm-bus.proto