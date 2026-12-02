# GetOrderRequest{order_id:"ord-99999999"} 的 protobuf 编码是 0a 0c + 12 字节字符串
python3 -c "
import sys
payload = bytes([0x0a, 12]) + b'ord-99999999'
sys.stdout.buffer.write(bytes([0,0,0,0,len(payload)]) + payload)
" > /tmp/grpc_frame.bin

curl -s --http2-prior-knowledge -D - -X POST \
  -H "content-type: application/grpc" -H "te: trailers" \
  --data-binary @/tmp/grpc_frame.bin \
  http://127.0.0.1:50051/order.v1.OrderService/GetOrder
