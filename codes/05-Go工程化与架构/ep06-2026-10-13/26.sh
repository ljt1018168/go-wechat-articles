# 1) 列出所有服务
grpcurl -plaintext 127.0.0.1:50051 list
grpc.health.v1.Health
grpc.reflection.v1.ServerReflection
grpc.reflection.v1alpha.ServerReflection
order.v1.OrderService

# 2) 看消息结构
grpcurl -plaintext 127.0.0.1:50051 describe order.v1.CreateOrderRequest
order.v1.CreateOrderRequest is a message:
message CreateOrderRequest {
  string user_id = 1;
  repeated .order.v1.OrderItem items = 2;
}

# 3) 直接调
grpcurl -plaintext -d '{"user_id":"u-grpcurl","items":[
      {"sku":"SKU-1","quantity":2,"price_cents":1999},
      {"sku":"SKU-2","quantity":1,"price_cents":500}]}' \
    127.0.0.1:50051 order.v1.OrderService/CreateOrder
{
  "order": {
    "orderId": "ord-00000001",
    "userId": "u-grpcurl",
    "items": [
      { "sku": "SKU-1", "quantity": 2, "priceCents": "1999" },
      { "sku": "SKU-2", "quantity": 1, "priceCents": "500" }
    ],
    "totalCents": "4498",
    "status": "STATUS_CREATED",
    "createdAtUnix": "1791851224"
  }
}
