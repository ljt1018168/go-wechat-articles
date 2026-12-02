protoc --proto_path=proto \
  --go_out=. --go_opt=module=grpclab \
  --go-grpc_out=. --go-grpc_opt=module=grpclab \
  proto/order/v1/order.proto
