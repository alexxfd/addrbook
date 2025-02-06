package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	apiGatewayHttp "test_service/src/api/http/gateway"
	mqConnector "test_service/src/infrastructure/kafka"
	dbConnector "test_service/src/infrastructure/postgresql"

	observabilityMetrics "test_service/src/observability/metrics"
	observabilityTracing "test_service/src/observability/tracing"

	"test_service/cmd"
	"test_service/src/log"

	"github.com/go-faster/errors"
	"golang.org/x/sync/errgroup"
)

var (
	configFilePathParam = flag.String("config_file", "", "config file path")
)

func main() {
	// TODO addrbook: проинициализировать сервис шлюза
	// 0) запилить инициализацию из файла конфига
	// 1) запустить сервер gateway API (swagger)
	// 2) запустить сервер метрик
	// 3) подключиться к  jaeger-у
	// 4) подключиться к сервисам аутентификатора, адресной книги и журнала событий (из него выцепляем события по grpc)
	// 5) не забыть про цикл пинга соединений (ожидание готовности БД и прочих при инициализации)
	flag.Parse()

	var cfg GatewayConfig
	cmd.ReadConfig(*configFilePathParam, &cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errgrp, ctx := errgroup.WithContext(ctx)
	defer errgrp.Wait()

	/*servicePort := validatePortValue(*servicePortParameter, "service port")

	adapters := initializeAdapters(ctx)
	defer adapters.Close()

	serviceSimple := logicSimple.New(adapters.database, adapters.mqProducer, adapters.mqConsumer)
	defer func() {
		if err := serviceSimple.Close(); err != nil {
			log.Errorf("service Simple closing error: %s", err.Error())
		}
	}()

	// Инициализация трейсинга и метрик проходит не в горутине, т.к. они нужны, как минимум, в http
	if host := *jaegerHostParameter; host != "" {
		if err := observabilityTracing.InitTracerProvider(ctx, host, "service.gateway"); err != nil {
			log.Fatalf("tracer initializing error: %w", err)
		}
	}

	if *metricsEnabledParameter {
		if err := observabilityMetrics.Init("test", "gateway"); err != nil {
			log.Fatalf("metrics initialize failed due to %w", err)
		}

		apiGatewayHttp.RunMetricsService(
			ctx,
			validatePortValue(*metricsPortParameter, "metrics service port"),
			*metricsURLParameter,
			observabilityMetrics.HttpHandler(),
			errgrp,
		)
	}*/

	var (
		// TODO addrbook: проинициализировать
		addrbookHandler apiGatewayHttp.AddrbookHandler
		contactsHandler apiGatewayHttp.ContactsHandler
		eventsHandler   apiGatewayHttp.EventsHandler

		tlsCfg *tls.Config
	)
	// TODO addrbook: ? запускать дубликат без шифрования (нужен будет отдельный порт) ?
	apiGatewayHttp.RunService(ctx, cfg.Service.Port, addrbookHandler, apiGatewayHttp, eventsHandler, errgrp, tlsCfg)
	log.Info("gateway is running now")

	errgrp.Wait()
	log.Info("gateway is stopping now")
}

type (
	Config struct {
		Service *cmd.ServiceConfig `json:"service,omitempty",yaml:"service,omitempty"`
	}

	GatewayConfig struct {
		cmd.ServiceConfig

		Addrbook      *ClientConfig `json:"addrbook,omitempty",yaml:"addrbook,omitempty"`
		Authenticator *ClientConfig `json:"authenticator,omitempty",yaml:"authenticator,omitempty"`
		EventLog      *ClientConfig `json:"event_log,omitempty",yaml:"event_log,omitempty"`
	}
)

// TODO addrbook: убрать закомменченное
/*
var (
	servicePortParameter        = flag.Uint64("service_port", invalidPort, "service port (16-bit value)")
	serviceInitTimeoutParameter = flag.Duration("service_initialize_timeout", 0, "service initialize timeout")

	postgresHostParameter     = flag.String("postgres_host", "", "postgresql host")
	postgresPortParameter     = flag.Uint64("postgres_port", invalidPort, "postgresql port")
	postgresUsernameParameter = flag.String("postgres_username", "", "postgresql username")
	postgresPasswordParameter = flag.String("postgres_password", "", "postgresql password")
	postgresDatabaseName      = flag.String("postgres_dbname", "", "postgresql database name")

	kafkaHostParameter          = flag.String("kafka_host", "", "kafka host")
	kafkaConsumerGroupParameter = flag.String("kafka_consumer_group", "gateway_consumer_group", "kafka consumer group")

	jaegerHostParameter = flag.String("jaeger_host", "", "jaeger host")

	metricsEnabledParameter = flag.Bool("metrics_enabled", false, "enable metrics expose")
	metricsURLParameter     = flag.String("metrics_url", "/metrics", "URL to expose prometheus metrics")
	metricsPortParameter    = flag.Uint64("metrics_service_port", 8081, "local port to expose prometheus metrics")
)

func initializeAdapters(ctx context.Context) *adapters {
	if timeout := *serviceInitTimeoutParameter; timeout > 0 {
		c, cancel := context.WithTimeout(ctx, timeout)
		ctx = c
		defer cancel()
	}

	errgrp, ctx := errgroup.WithContext(ctx)

	var res adapters
	errgrp.Go(func() error { return connectDB(ctx, &res) })
	errgrp.Go(func() error { return connectMQ(ctx, &res) })

	if err := errgrp.Wait(); err != nil {
		res.Close()
		log.Fatalf("unable to initialize service due to %s", err.Error())
	}

	return &res
}

func connectDB(ctx context.Context, adp *adapters) error {
	dbOpts := make([]dbConnector.ConnectorOption, 0, 3)
	if username := *postgresUsernameParameter; username != "" {
		dbOpts = append(dbOpts, dbConnector.WithAuthentication(username, *postgresPasswordParameter))
	}
	if port, ok := checkPortValue(*postgresPortParameter, "postgresql port"); ok {
		dbOpts = append(dbOpts, dbConnector.WithPort(port))
	}
	if dbname := *postgresDatabaseName; dbname != "" {
		dbOpts = append(dbOpts, dbConnector.WithDatabase(dbname))
	}

	dbAdapter, err := dbConnector.NewConnector(*postgresHostParameter, dbOpts...)
	if err != nil {
		log.Errorf("database connector initialize failed due to %w", err)
		return errors.Wrap(err, "database connection")
	}

	handler := func(ctx context.Context) error {
		switch err := dbAdapter.Ping(ctx); err {
		case nil:
			log.Info("database connector was created")
			adp.database = dbAdapter
		default:
			return errors.Wrap(err, "database ping")
		}

		return nil
	}

	return cycle(ctx, connectionRetryTimeout, handler)
}

func connectMQ(ctx context.Context, adp *adapters) error {
	hosts, consumerGroup := []string{*kafkaHostParameter}, *kafkaConsumerGroupParameter

	handler := func(ctx context.Context) error {
		var err error

		if adp.mqProducer == nil {
			if adp.mqProducer, err = mqConnector.NewProducer(hosts); err != nil {
				return errors.Wrap(err, "message queue producer create")
			}
			log.Info("message queue producer was created")
		}

		if adp.mqConsumer == nil {
			if adp.mqConsumer, err = mqConnector.NewConsumer(hosts, consumerGroup); err != nil {
				return errors.Wrap(err, "message queue consumer create")
			}
			log.Info("message queue consumer was created")
		}

		return nil
	}

	return cycle(ctx, connectionRetryTimeout, handler)
}

func cycle(
	ctx context.Context,
	tickDuration time.Duration,
	handler func(context.Context) error,
) error {
	if err := handler(ctx); err == nil {
		return nil
	}

	ticker := time.NewTicker(tickDuration)
	defer ticker.Stop()

	var err error
	for {
		select {
		case <-ticker.C:
			if err = handler(ctx); err == nil {
				return nil
			}
		case <-ctx.Done():
			return err
		}
	}
}

func (a *adapters) Close() error {
	if a.database != nil {
		if err := a.database.Close(); err != nil {
			log.Errorf("database connector close error: %s", err.Error())
		}
	}

	if a.mqProducer != nil {
		if err := a.mqProducer.Close(); err != nil {
			log.Errorf("message queue producer close error: %s", err.Error())
		}
	}

	if a.mqConsumer != nil {
		if err := a.mqConsumer.Close(); err != nil {
			log.Errorf("message queue consumer close error: %s", err.Error())
		}
	}

	return nil
}

func checkPortValue(port uint64, name string) (uint16, bool) {
	const maxValidPortValue = 0xFFFF

	if port > maxValidPortValue {
		if port == invalidPort {
			return 0, false
		}

		log.Fatalf("incorrect %s (%d): must not be greater than %d", name, port, maxValidPortValue)
	}

	return uint16(port), true
}

func validatePortValue(port uint64, name string) uint16 {
	res, ok := checkPortValue(port, name)
	if !ok {
		log.Fatalf("%s must be set", name)
	}

	return res
}

type (
	adapters struct {
		database *dbConnector.Connector

		mqProducer *mqConnector.Producer
		mqConsumer *mqConnector.Consumer
	}
)

const (
	invalidPort = 0xFFFFFFFFFFFFFFFF

	connectionRetryTimeout = time.Second
)
*/
