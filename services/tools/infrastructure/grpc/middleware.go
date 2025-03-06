package grpc

import (
	"context"

	"tools/log"
	"tools/observability/tracing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func ErrorConvUnaryServerMiddleware() grpc.UnaryServerInterceptor {
	res := func(
		ctx context.Context,
		req interface{},
		_ *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		resp, err := handler(ctx, req)
		return resp, ErrorToGrpc(err)
	}

	return grpc.UnaryServerInterceptor(res)
}

func ErrorConvUnaryClientMiddleware() grpc.UnaryClientInterceptor {
	res := func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		return ErrorFromGrpc(invoker(ctx, method, req, reply, cc, opts...))
	}
	return grpc.UnaryClientInterceptor(res)
}

func ErrorConvStreamServerMiddleware() grpc.StreamServerInterceptor {
	res := func(
		srv any,
		ss grpc.ServerStream,
		_ *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		return ErrorToGrpc(handler(srv, ss))
	}
	return grpc.StreamServerInterceptor(res)
}

func ErrorConvStreamClientMiddleware() grpc.StreamClientInterceptor {
	res := func(
		ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		stream, err := streamer(ctx, desc, cc, method, opts...)
		err = ErrorToGrpc(err)
		return stream, err
	}
	return grpc.StreamClientInterceptor(res)
}

// ---------------------------- observability ----------------------------

// TODO addrbook: добавить метрики
// TODO addrbook: ? добавить логгирование ?
func ObservabilityUnaryServerMiddleware() grpc.UnaryServerInterceptor {
	res := func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		operationID := tracing.NewOperationID()
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			operationID, _ = getOperationIdFromMD(md)
		}

		var resp interface{}
		err := tracing.SpanWrap(ctx, info.FullMethod, func(ctx context.Context) (err error) {
			resp, err = handler(ctx, req)
			return
		}, tracing.WithSpanKind(tracing.SpanKindServer), tracing.WithNewRoot(), tracing.WithOperationID(operationID))
		return resp, err
	}

	return grpc.UnaryServerInterceptor(res)
}

func ObservabilityUnaryClientMiddleware() grpc.UnaryClientInterceptor {
	res := func(
		ctx context.Context,
		method string,
		req, reply interface{},
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		return tracing.SpanWrap(ctx, method, func(ctx context.Context) error {
			if operationID, ok := tracing.OperationIDFromContext(ctx); ok {
				md := metadata.MD{mdHeaderOperationID: []string{operationID.String()}}
				ctx = metadata.NewOutgoingContext(ctx, md)
			}

			return invoker(ctx, method, req, reply, cc, opts...)
		}, tracing.WithSpanKind(tracing.SpanKindClient))
	}
	return grpc.UnaryClientInterceptor(res)
}

// TODO addrbook: сделать создание спана опциональным
func ObservabilityStreamServerMiddleware() grpc.StreamServerInterceptor {
	res := func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		ctx := ss.Context()
		operationID := tracing.NewOperationID()
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			operationID, _ = getOperationIdFromMD(md)
		}
		return tracing.SpanWrap(ctx, info.FullMethod, func(ctx context.Context) error {
			ss = &serverStreamWrap{ServerStream: ss, ctx: ctx}
			return handler(srv, ss)
		}, tracing.WithSpanKind(tracing.SpanKindServer), tracing.WithNewRoot(), tracing.WithOperationID(operationID))
	}
	return grpc.StreamServerInterceptor(res)
}

func ObservabilityStreamClientMiddleware() grpc.StreamClientInterceptor {
	res := func(
		ctx context.Context,
		desc *grpc.StreamDesc,
		cc *grpc.ClientConn,
		method string,
		streamer grpc.Streamer,
		opts ...grpc.CallOption,
	) (grpc.ClientStream, error) {
		var stream grpc.ClientStream

		err := tracing.SpanWrap(ctx, method, func(ctx context.Context) (err error) {
			operationID := tracing.NewOperationID()
			if id, ok := tracing.OperationIDFromContext(ctx); ok {
				operationID = id
			}

			md := metadata.MD{mdHeaderOperationID: []string{operationID.String()}}
			ctx = metadata.NewOutgoingContext(ctx, md)
			stream, err = streamer(ctx, desc, cc, method, opts...)

			return
		}, tracing.WithSpanKind(tracing.SpanKindClient))

		return stream, err
	}
	return grpc.StreamClientInterceptor(res)
}

func (ss serverStreamWrap) Context() context.Context {
	return ss.ctx
}

func getOperationIdFromMD(md metadata.MD) (id tracing.OperationID, ok bool) {
	if val, ok := md[mdHeaderOperationID]; ok && len(val) == 1 {
		if err := id.FromString(val[0]); err != nil {
			log.Warnf("invalid operation ID (%s): unable to parse due to %s", val[0], err.Error())
		}
	}

	return
}

type (
	serverStreamWrap struct {
		grpc.ServerStream

		ctx context.Context
	}
)

const (
	mdHeaderOperationID = "operation.id"
)
