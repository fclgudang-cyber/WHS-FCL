package server

import (
	"github.com/dtm-labs/dtm/client/workflow"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/rpc"

	"github.com/Mikdad-Force/Ghost/pkg/middleware/ent"
	serviceName "github.com/Mikdad-Force/Ghost/pkg/serviceid"
)

type GrpcMiddlewares []middleware.Middleware

func NewGrpcMiddleware(ctx *bootstrap.Context) GrpcMiddlewares {
	var ms GrpcMiddlewares
	ms = append(ms, logging.Server(ctx.GetLogger()))
	ms = append(ms, ent.Server())
	return ms
}

// NewGrpcServer creates a gRPC server.
func NewGrpcServer(
	ctx *bootstrap.Context,
	middlewares GrpcMiddlewares,
) (*grpc.Server, error) {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Grpc == nil {
		return nil, nil
	}

	srv, err := rpc.CreateGrpcServer(cfg, middlewares...)
	if err != nil {
		return nil, err
	}

	en, err := srv.Endpoint()
	if err != nil {
		return nil, err
	}

	log.Infof("grpc server listening on: %s", en.String())

	// Registration must happen after the business service starts, because if the process crashes, DTM will call back into the business server to resume unfinished tasks
	workflow.InitGrpc(serviceName.DtmServiceAddress, en.String(), srv.Server)

	return srv, nil
}
