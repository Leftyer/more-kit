/* kitgrpc.go gRPC 客户端与服务端 helper by:Leftyer dt:2026-10-13 */

package kitgrpc

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

/* defaultMsgSize 未指定（<=0）时的收发上限，与 grpc 默认 4MB 对齐，避免把 0 传给 grpc 后所有消息都被判超限 */
const defaultMsgSize = 4 << 20

/* CallOptions 返回带收发消息大小上限的调用选项 by:Leftyer dt:2026-10-13 */
func CallOptions(maxMsgSize int) []grpc.CallOption {
	size := maxMsgSize
	if size <= 0 {
		size = defaultMsgSize
	}
	return []grpc.CallOption{
		grpc.MaxCallRecvMsgSize(size),
		grpc.MaxCallSendMsgSize(size),
	}
}

/* NewClient 建非加密 gRPC 连接，注入一元与流的大小拦截器 by:Leftyer dt:2026-10-13 */
func NewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	sizeInterceptor := func(
		ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		opts = append(opts, CallOptions(maxMsgSize)...)
		return invoker(ctx, method, req, reply, cc, opts...)
	}
	streamInterceptor := func(
		ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		opts = append(opts, CallOptions(maxMsgSize)...)
		return streamer(ctx, desc, cc, method, opts...)
	}
	return grpc.NewClient(target,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(sizeInterceptor),
		grpc.WithStreamInterceptor(streamInterceptor),
	)
}

/* NewServer 创建 grpc 服务端，一元与流拦截器默认原样透传，作为扩展挂载点 by:Leftyer dt:2026-12-03 */
func NewServer() *grpc.Server {
	unaryInterceptor := func(
		ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler,
	) (resp any, err error) {
		return handler(ctx, req)
	}
	streamInterceptor := func(
		srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, handler grpc.StreamHandler,
	) error {
		return handler(srv, ss)
	}
	return grpc.NewServer(
		grpc.UnaryInterceptor(unaryInterceptor),
		grpc.StreamInterceptor(streamInterceptor),
	)
}
