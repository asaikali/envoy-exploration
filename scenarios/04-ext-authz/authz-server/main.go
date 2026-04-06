// Package main implements a gRPC server for Envoy's ext_authz filter.
//
// Envoy calls the Check method on every incoming request before forwarding
// it to the upstream. This server makes two decisions:
//
//   - If the request has no Authorization header, deny it with HTTP 403.
//   - If the header exists, allow the request and append "_updated" to the
//     Authorization value to demonstrate header manipulation.
//
// The modified header is visible in the upstream response when the upstream
// is httpbin.org/headers, which echoes all received headers as JSON.
//
// References:
//   - ext_authz filter overview:
//     https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/ext_authz_filter
//   - ext_authz filter API (ExtAuthz config proto):
//     https://www.envoyproxy.io/docs/envoy/latest/api-v3/extensions/filters/http/ext_authz/v3/ext_authz.proto
//   - CheckRequest / CheckResponse gRPC service definition:
//     https://www.envoyproxy.io/docs/envoy/latest/api-v3/service/auth/v3/external_auth.proto
//   - Go types for the service (go-control-plane):
//     https://pkg.go.dev/github.com/envoyproxy/go-control-plane/envoy/service/auth/v3
package main

import (
	"context"
	"log"
	"net"

	corev3 "github.com/envoyproxy/go-control-plane/envoy/config/core/v3"
	authv3 "github.com/envoyproxy/go-control-plane/envoy/service/auth/v3"
	typev3 "github.com/envoyproxy/go-control-plane/envoy/type/v3"
	"google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
)

const expectedSecret = "shared-secret-for-authz"

// authServer implements envoy.service.auth.v3.Authorization.
type authServer struct{}

// Check is called by Envoy's ext_authz filter for every request.
// The request attributes (method, path, headers) arrive in req.
// The returned CheckResponse tells Envoy to either deny or allow
// the request, optionally modifying headers before forwarding.
func (s *authServer) Check(ctx context.Context, req *authv3.CheckRequest) (*authv3.CheckResponse, error) {
	// Verify the shared secret sent by Envoy via gRPC initial_metadata.
	// This ensures only the trusted Envoy instance can call this server.
	if !verifySecret(ctx) {
		log.Println("DENIED: invalid or missing x-authz-secret metadata")
		return &authv3.CheckResponse{
			Status: &status.Status{Code: int32(codes.PermissionDenied)},
			HttpResponse: &authv3.CheckResponse_DeniedResponse{
				DeniedResponse: &authv3.DeniedHttpResponse{
					Status: &typev3.HttpStatus{
						Code: typev3.StatusCode_Forbidden,
					},
					Body: "unauthorized authz client\n",
				},
			},
		}, nil
	}

	// Envoy normalizes header keys to lowercase before sending them
	// to the ext_authz server, so look up "authorization" not "Authorization".
	headers := req.GetAttributes().GetRequest().GetHttp().GetHeaders()
	authHeader, exists := headers["authorization"]

	if !exists {
		log.Println("DENIED: no authorization header")
		// DeniedHttpResponse sends an HTTP 403 directly to the client.
		// The request never reaches the upstream.
		return &authv3.CheckResponse{
			Status: &status.Status{Code: int32(codes.PermissionDenied)},
			HttpResponse: &authv3.CheckResponse_DeniedResponse{
				DeniedResponse: &authv3.DeniedHttpResponse{
					Status: &typev3.HttpStatus{
						Code: typev3.StatusCode_Forbidden,
					},
					Body: "missing authorization header\n",
				},
			},
		}, nil
	}

	updated := authHeader + "_updated"
	log.Printf("ALLOWED: %q -> %q", authHeader, updated)

	// OkHttpResponse tells Envoy to continue processing the request.
	// Headers listed here replace the corresponding request headers
	// before Envoy forwards the request to the upstream.
	return &authv3.CheckResponse{
		Status: &status.Status{Code: int32(codes.OK)},
		HttpResponse: &authv3.CheckResponse_OkResponse{
			OkResponse: &authv3.OkHttpResponse{
				Headers: []*corev3.HeaderValueOption{
					{
						Header: &corev3.HeaderValue{
							Key:   "authorization",
							Value: updated,
						},
					},
				},
			},
		},
	}, nil
}

// verifySecret checks that the gRPC metadata contains the expected
// shared secret. Envoy sends this via initial_metadata on every call.
func verifySecret(ctx context.Context) bool {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return false
	}
	values := md.Get("x-authz-secret")
	return len(values) == 1 && values[0] == expectedSecret
}

func main() {
	lis, err := net.Listen("tcp", "127.0.0.1:10003")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	// Register the authServer as the implementation of the
	// envoy.service.auth.v3.Authorization gRPC service.
	grpcServer := grpc.NewServer()
	authv3.RegisterAuthorizationServer(grpcServer, &authServer{})

	log.Println("ext_authz gRPC server listening on 127.0.0.1:10003")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
