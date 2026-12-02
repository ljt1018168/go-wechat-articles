package order

import (
	"context"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	orderv1 "grpclab/gen/order/v1"
)

type Service struct {
	orderv1.UnimplementedOrderServiceServer // 前向兼容：以后加方法不会编译失败

	mu   sync.RWMutex
	byID map[string]*orderv1.Order
	seq  atomic.Int64
}

func (s *Service) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id 不能为空")
	}
	if len(req.GetItems()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "items 不能为空")
	}
	o := s.build(req.GetUserId(), req.GetItems())

	s.mu.Lock()
	s.byID[o.GetOrderId()] = o
	s.mu.Unlock()

	return &orderv1.CreateOrderResponse{Order: o}, nil
}

func (s *Service) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	s.mu.RLock()
	o, ok := s.byID[req.GetOrderId()]
	s.mu.RUnlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "订单 %s 不存在", req.GetOrderId())
	}
	return &orderv1.GetOrderResponse{Order: o}, nil
}

// 服务端流式：签名用的是 protoc-gen-go-grpc v1.6 生成的泛型流
func (s *Service) WatchOrders(req *orderv1.WatchOrdersRequest, stream grpc.ServerStreamingServer[orderv1.Order]) error {
	// ... 从存储里挑出该用户的订单
	for _, o := range ordered {
		if err := stream.Context().Err(); err != nil {
			// 客户端断开/超时，必须立刻退出，否则就是 goroutine 泄漏
			return status.FromContextError(err).Err()
		}
		if err := stream.Send(o); err != nil {
			return err
		}
	}
	return nil
}
