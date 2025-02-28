package serve

import (
	"context"
	"net"

	"tools/log"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	// "google.golang.org/grpc/codes"
	// "google.golang.org/grpc/status"
)

// TODO addrbook: продумать преобразование grpc-ошибок в обычные и обратно
// TODO addrbook: вкрячить метрики
func RunGrpcService(
	ctx context.Context,
	servicePath string,
	handler Handler,
	errgrp *errgroup.Group,
	opts ...ServerOption,
) {
	var srvOpts []grpc.ServerOption
	if ln := len(opts); ln > 0 {
		srvOpts = make([]grpc.ServerOption, 0, ln)
		for _, opt := range opts {
			srvOpts = append(srvOpts, opt.serverOption())
		}
	}
	// TODO addrbook: запилить opts (как минимум, WithInsecure или Creds, в зависимости от наличия SSL)
	// TODO addrbook: запилить миддлвари
	srv := grpc.NewServer(srvOpts...)
	srv.RegisterService(handler.Desc, handler.Impl)

	log.Infof("starting grpc service at %s...", servicePath)
	lis, err := net.Listen("tcp", servicePath)
	if err != nil {
		log.Fatalf("grpc listening failed: %s", err)
	}

	errgrp.Go(func() error {
		var serverErr error
		if serverErr = srv.Serve(lis); serverErr == nil {
			log.Info("grpc service was stopped")
		} else {
			log.Errorf("grpc serve failed: %s", serverErr)
		}
		return serverErr
	})

	errgrp.Go(func() error {
		<-ctx.Done()
		log.Debug("stopping grpc service...")
		srv.GracefulStop()
		return nil
	})
}

func GetGrpcClient(host string, opts ...ClientOption) *grpc.ClientConn {
	var dialOpts []grpc.DialOption
	if ln := len(opts); ln > 0 {
		dialOpts := make([]grpc.DialOption, 0, ln)

		for _, opt := range opts {
			dialOpts = append(dialOpts, opt.dialOption())
		}
	}
	// TODO addrbook: запилить опции (WithUnaryInterceptor/WithStreamInterceptor, WithTransportCredentials (?) )
	conn, err := grpc.NewClient(host, dialOpts...)
	if err != nil {
		log.Fatalf("unable to establish grpc-connect to %s because of %s", host, err.Error())
	}

	// TODO addrbook: разобраться с conn.WaitForStateChange(ctx context.Context, sourceState connectivity.State) bool - оно тут надо?
	// TODO addrbook: разобраться с устаревшим DialContext (Connect() - experimental, мб просто пинговать готовность - conn.State() == connectivity.Ready ?)
	/*// A blocking dial blocks until the clientConn is ready.
	for {
		s := cc.GetState()
		if s == connectivity.Idle {
			cc.Connect()
		}
		if s == connectivity.Ready {
			return cc, nil
		} else if cc.dopts.copts.FailOnNonTempDialError && s == connectivity.TransientFailure {
			if err = cc.connectionError(); err != nil {
				terr, ok := err.(interface {
					Temporary() bool
				})
				if ok && !terr.Temporary() {
					return nil, err
				}
			}
		}
		if !cc.WaitForStateChange(ctx, s) {
			// ctx got timeout or canceled.
			if err = cc.connectionError(); err != nil && cc.dopts.returnLastError {
				return nil, err
			}
			return nil, ctx.Err()
		}
	}*/

	return conn
}

type (
	Handler struct {
		Desc *grpc.ServiceDesc
		Impl interface{}
	}
)

// TODO addrbook: убрать пример
/*func runGrpcClient(ctx context.Context, host string, metricsHandler commonMetricsHandler) {
	const (
		minBodySz = 10
		maxBodySz = 10240
	)

	var (
		wg   sync.WaitGroup
		opts []grpc.DialOption
	)

	defer wg.Wait()

	if metricsHandler != nil {
		// TODO B2BMAIL-3436: добавить interceptor-ы
	}
	conn, err := grpc.DialContext(ctx, host, opts...)
	if err != nil {
		log.Fatalf("grpc client creation error: %s", err)
	}
	defer func(c io.Closer) {
		if err := c.Close(); err != nil {
			log.Printf("[ERROR] grpc client close error: %s", err)
		}
	}(conn)

	testClient := generated.NewAuthenticatorClient(conn)
	randomizer := rand.New(rand.NewSource(time.Now().UnixNano()))

	wg.Add(1)
	go func() {
		defer wg.Done()

		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// Программа завершена
				return
			case <-ticker.C:
				// Пора работать
			}

			reqData := make([]byte, minBodySz+randomizer.Intn(maxBodySz))
			if _, err := randomizer.Read(reqData); err != nil {
				log.Fatalf("randomizer read failed due to: %v", err)
			}

			testClient.UnaryReqUnaryResp(ctx, &generated.Request{Data: reqData})
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()

		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				// Программа завершена
				return
			case <-ticker.C:
				// Пора работать
			}

			reqData := make([]byte, minBodySz+randomizer.Intn(maxBodySz))
			if _, err := randomizer.Read(reqData); err != nil {
				log.Fatalf("randomizer read failed due to: %v", err)
			}

			respStream, err := testClient.UnaryReqStreamResp(ctx, &generated.Request{Data: reqData})

			if err != nil {
				continue
			}

			for {
				switch _, err := respStream.Recv(); err {
				case nil:
				case io.EOF:
					break
				default:
					log.Fatalf("read from stream failed: %s", err)
				}
			}
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		// TODO B2BMAIL-3436: запилить цикл отправки стрима запросов и получения ответов (пока ответ не прилетит - новый срим не отправляем)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		// TODO B2BMAIL-3436: запилить цикл отправки стрима запросов и получения стрима ответов (? самостоятельно закрывать стрим ?)
	}()
}

func (srvImpl *GrpcService) UnaryReqUnaryResp(ctx context.Context, req *generated.Request) (resp *generated.Response, err error) {
	localCounter := srvImpl.counter.Add(1) - 1

	time.Sleep(time.Duration(srvImpl.randomizer.Int31n(1000)) * time.Millisecond)

	switch localCounter % 10 {
	case 1:
		resp.Data = []byte("what are you writing???")
		err = status.Errorf(codes.InvalidArgument, "what are you writing???")
	case 2:
		resp.Data = []byte("who are you???")
		err = status.Errorf(codes.Unauthenticated, "who are you???")
	case 3:
		resp.Data = []byte("access denied, invalid keycard/password or someone else")
		err = status.Errorf(codes.PermissionDenied, "access denied, invalid keycard/password or someone else")
	case 4:
		resp.Data = []byte("I've changed my mind")
		err = status.Errorf(codes.Aborted, "I've changed my mind")
	case 5, 6, 7:
		resp.Data = []byte("ooops, some went wrong")
		err = status.Errorf(codes.Internal, "ooops, some went wrong")
	default:
		resp.Data = req.Data
	}

	return resp, err
}

func (srvImpl *GrpcService) StreamReqUnaryResp(srv generated.Tester_StreamReqUnaryRespServer) error {
	var resp generated.Response
	ctx := srv.Context()
	localCounter := (srvImpl.counter.Add(1) - 1) % 10

	time.Sleep(time.Duration(srvImpl.randomizer.Int31n(500)) * time.Millisecond)

	if localCounter == 4 {
		return status.Errorf(codes.FailedPrecondition, "StreamReqUnaryResp: test error at begin")
	}

	for {
		select {
		case <-ctx.Done():
			return status.Errorf(codes.Canceled, "cancelled")
		default:
			time.Sleep(time.Duration(srvImpl.randomizer.Int31n(10)) * time.Millisecond)
		}

		switch req, err := srv.Recv(); err {
		case nil:
			resp.Data = append(resp.Data, req.Data...)
		case io.EOF:
			break
		default:
			log.Printf("[ERROR] StreamReqUnaryResp: Recv failed: %s", err)
			return err
		}

		if localCounter == 3 {
			return status.Errorf(codes.ResourceExhausted, "StreamReqUnaryResp: test error before response")
		}
	}

	if localCounter == 7 {
		return status.Errorf(codes.Aborted, "StreamReqUnaryResp: test error before response")
	}

	swap(resp.Data)
	if err := srv.SendAndClose(&resp); err != nil {
		log.Printf("[ERROR] StreamReqUnaryResp: SendAndClose failed: %s", err)
		return err
	}

	if localCounter == 5 {
		return status.Errorf(codes.Internal, "StreamReqUnaryResp: test error at end")
	}

	return nil
}

func (srvImpl *GrpcService) UnaryReqStreamResp(req *generated.Request, srv generated.Tester_UnaryReqStreamRespServer) error {
	ctx := srv.Context()
	localCounter := (srvImpl.counter.Add(1) - 1) % 10

	time.Sleep(time.Duration(srvImpl.randomizer.Int31n(500)) * time.Millisecond)
	// TODO B2BMAIL-3436: добавить возврат ошибки и задержку
	res := req.Data
	swap(res)

	if localCounter == 4 {
		return status.Errorf(codes.FailedPrecondition, "UnaryReqStreamResp: test error at begin")
	}

	for len(res) > 0 {
		select {
		case <-ctx.Done():
			return status.Errorf(codes.Canceled, "cancelled")
		default:
		}

		if err := srv.Send(&generated.Response{Data: res[0:1]}); err != nil {
			log.Printf("[ERROR] UnaryReqStreamResp: Send failed: %s", err)
			return err
		}

		res = res[1:]
	}

	return nil
}

func (srvImpl *GrpcService) StreamReqStreamResp(srv generated.Tester_StreamReqStreamRespServer) error {
	// TODO B2BMAIL-3436: добавить возврат ошибки и задержку
	ctx := srv.Context()

	for {
		select {
		case <-ctx.Done():
			return status.Errorf(codes.Canceled, "cancelled")
		default:
		}

		switch req, err := srv.Recv(); err {
		case nil:
			swap(req.Data)
			if err := srv.Send(&generated.Response{Data: req.Data}); err != nil {
				log.Printf("[ERROR] StreamReqStreamResp: Send failed: %s", err)
				return err
			}
		case io.EOF:
			break
		default:
			log.Printf("[ERROR] StreamReqStreamResp: Recv failed: %s", err)
			return err
		}
	}

	return nil
}

func (srvImpl *GrpcService) init() {
	srvImpl.randomizer = rand.New(rand.NewSource(time.Now().UnixMilli()))
}

func swap(sl []byte) {
	for left, right := 0, len(sl)-1; left < right; left, right = left+1, right-1 {
		b := sl[left]
		sl[left] = sl[right]
		sl[right] = b
	}
}

type (
	GrpcConfig struct {
		IsEnabled bool   `yaml:"is_enabled"`
		Port      uint16 `yaml:"port"`
	}

	GrpcService struct {
		generated.UnimplementedTesterServer

		counter    atomic.Uint64
		randomizer *rand.Rand
	}
)*/
