package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	clientAuthenticator "gateway/src/api/client/authenticator"
	apiGatewayHttp "gateway/src/api/server/http"
	logicAuthenticator "gateway/src/logic/authenticator"
	// mqConnector "test_service/src/infrastructure/kafka"
	// dbConnector "test_service/src/infrastructure/postgresql"

	"tools/initialize"
	"tools/log"
	"tools/utils"

	"golang.org/x/sync/errgroup"
)

const (
	jaegerServiceName = "service.gateway"
)

var (
	configFilePathParam = flag.String("config_file", "", "config file path")
	logLevelParam       = flag.String("log_level", "debug", "log level")
)

func main() {
	// TODO addrbook: проинициализировать сервис шлюза
	// 4) подключиться к сервисам аутентификатора, адресной книги и журнала событий (из него выцепляем события по grpc)
	// 5) не забыть про цикл пинга соединений (ожидание готовности БД и прочих при инициализации)
	flag.Parse()

	switch *logLevelParam {
	case "debug", "DEBUG":
		log.SetLevel(log.LevelDebug)
	case "info", "INFO":
		log.SetLevel(log.LevelInfo)
	case "warn", "WARN", "warning", "WARNING":
		log.SetLevel(log.LevelWarn)
	case "error", "ERROR":
		log.SetLevel(log.LevelError)
	case "fatal", "FATAL":
		log.SetLevel(log.LevelFatal)
	default:
		log.Warnf("unknown log level: %s", *logLevelParam)
	}

	var cfg Config
	initialize.ReadConfig(*configFilePathParam, &cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errgrp, ctx := errgroup.WithContext(ctx)
	defer errgrp.Wait()

	// Инициализация трейсинга и метрик (проходит не в горутине, т.к. они нужны, как минимум, при запуске сервиса)
	cfg.Service.Jaeger.Init(ctx, jaegerServiceName)
	cfg.Service.Metrics.Init(ctx, "", "", errgrp)

	// Инициализация внешних подключений
	clients := initClients(ctx, &cfg)
	// TODO addrbook: запилить походы по grpc в сервис аутентификации (инициализацию клиента с использованием цикла)
	/*
				adapters := initializeAdapters(ctx)
				defer adapters.Close()

				serviceSimple := logicSimple.New(adapters.database, adapters.mqProducer, adapters.mqConsumer)
				defer func() {
					if err := serviceSimple.Close(); err != nil {
						log.Errorf("service Simple closing error: %s", err.Error())
					}
				}()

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

	*/

	var (
		// TODO addrbook: проинициализировать
		addrbookHandler apiGatewayHttp.AddrbookHandler
		eventsHandler   apiGatewayHttp.EventsHandler
	)

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.TlsConfig()

	apiGatewayHttp.RunService(
		ctx,
		cfg.Service.Port,
		addrbookHandler,
		logicAuthenticator.New(clients.authenticator),
		eventsHandler,
		errgrp,
		tlsServerCfg,
	)
	log.Info("gateway is running now")

	errgrp.Wait()
	log.Info("gateway is stopping now")
}

func initClients(ctx context.Context, cfg *Config) (res clients) {
	if cfg.Service.InitTimeoutSec > 0 {
		c, cancel := context.WithTimeout(ctx, time.Duration(cfg.Service.InitTimeoutSec)*time.Second)
		defer cancel()
		ctx = c
	}

	errgrp, ctx := errgroup.WithContext(ctx)
	defer func() {
		if err := errgrp.Wait(); err != nil {
			res.Close()
			log.Fatal("clients initialize failed")
		}
	}()

	authTlsCfg := cfg.Authenticator.Tls.TlsConfig()
	handlerAuth := func(ctx context.Context) error {
		client, err := clientAuthenticator.New(cfg.Authenticator.Host, authTlsCfg)
		if err == nil {
			res.authenticator = client
		}
		return err
	}

	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerAuth) })

	return res
}

func (c clients) Close() {
	// TODO addrbook: добавить закрытие остальных клиентов
	if c.authenticator != nil {
		if err := c.authenticator.Close(); err != nil {
			log.Errorf("authenticator client close error: %s", err.Error())
		}
	}
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service",yaml:"service"`

		Addrbook      *initialize.ClientConfig `json:"addrbook,omitempty",yaml:"addrbook,omitempty"`
		Authenticator *initialize.ClientConfig `json:"authenticator,omitempty",yaml:"authenticator,omitempty"`
		EventLog      *initialize.ClientConfig `json:"event_log,omitempty",yaml:"event_log,omitempty"`
	}

	clients struct {
		authenticator *clientAuthenticator.Client
	}
)

const (
	defaultTickDuration = time.Second
)
