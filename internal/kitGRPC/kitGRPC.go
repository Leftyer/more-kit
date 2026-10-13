/*
 * kitGRPC.go gRPC-difine
 * by:Leftyer
 * dt:2026-10-13
 */
package kitGRPC

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

/* GRPC-CallOptions 返回带消息大小限制的调用选项 by:Leftyer dt:2026-10-13 */
func CallOptions(maxMsgSize int) []grpc.CallOption {
	return []grpc.CallOption{
		grpc.MaxCallRecvMsgSize(maxMsgSize),
		grpc.MaxCallSendMsgSize(maxMsgSize),
	}
}

/* GRPC-NewClient 创建带消息大小限制拦截器的 insecure 客户端连接 by:Leftyer dt:2026-10-13 */
func NewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	sizeInterceptor := func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		opts = append(opts, CallOptions(maxMsgSize)...)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
	streamInterceptor := func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		opts = append(opts, CallOptions(maxMsgSize)...)
		return streamer(ctx, desc, cc, method, opts...)
	}
	return grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(sizeInterceptor),
		grpc.WithStreamInterceptor(streamInterceptor),
	)
}

/* GRPC-NewServer 创建带默认一元/流拦截器扩展点的服务端 by:Leftyer dt:2026-10-13 */
func NewServer() *grpc.Server {
	unaryInterceptor := func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		return handler(ctx, req)
	}
	streamInterceptor := func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		return handler(srv, ss)
	}
	return grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor),
		grpc.StreamInterceptor(streamInterceptor),
	)
}
