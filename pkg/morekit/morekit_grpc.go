/* morekit_grpc.go gRPC 客户端与服务端门面 by:Leftyer dt:2026-11-16 */

package morekit

import (
	"gitee.com/Leftyer/more-kit/internal/kitgrpc"
	"google.golang.org/grpc"
)

/*---------------  GRPC Area ---------------*/

/* GRPC-CallOptions by:Leftyer dt:2026-10-13 */
func GrpcCallOptions(maxMsgSize int) []grpc.CallOption {
	return kitgrpc.CallOptions(maxMsgSize)
}

/* GRPC-NewClient by:Leftyer dt:2026-10-13 */
func GrpcNewClient(target string, maxMsgSize int) (*grpc.ClientConn, error) {
	return kitgrpc.NewClient(target, maxMsgSize)
}

/* GRPC-NewServer by:Leftyer dt:2026-10-13 */
func GrpcNewServer() *grpc.Server {
	return kitgrpc.NewServer()
}
