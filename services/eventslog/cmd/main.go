package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	apiEvLogGrpc "eventslog/src/api/server/grpc"
	// logicAuthenticator "gateway/src/logic/eventslog"
	// mqConnector "tools/infrastructure/kafka"
	// dbConnector "tools/infrastructure/postgresql"

	"tools/initialize"
	"tools/log"
	// "tools/utils"

	"golang.org/x/sync/errgroup"
)

const (
	jaegerServiceName = "service.eventslog"
)

var (
	configFilePathParam = flag.String("config_file", "", "config file path")
	logLevelParam       = flag.String("log_level", "debug", "log level")
)

func main() {
	// TODO addrbook: проинициализировать сервис шлюза
	// 1) подключиться к scyllaDB
	// 2) подключиться к кафке
	// 3) подключиться к jaeger
	// 4) включить ручку метрик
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
	// clients := initClients(ctx, &cfg)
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
	var eventsHandler apiEvLogGrpc.EventsHandler
	// log.Fatal("TODO addrbook: initialize authHandler")

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.TlsConfig()

	apiEvLogGrpc.RunService(
		ctx,
		cfg.Service.Port,
		eventsHandler,
		errgrp,
		tlsServerCfg,
	)
	log.Info("eventslog is running now")

	errgrp.Wait()
	log.Info("eventslog is stopping now")
}

/*func initClients(ctx context.Context, cfg *Config) (res clients) {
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

	authTlsCfg := cfg.Authenticator.Tls.MakeTlsConfigClient()
	handlerAuth := func(ctx context.Context) error {
		client, err := clientAuthenticator.New(cfg.Authenticator.Host, authTlsCfg)
		if err == nil {
			res.eventslog = client
		}
		return err
	}

	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerAuth) })

	return res
}*/

func (c clients) Close() {
	// TODO addrbook: добавить закрытие клиентов
	// if c.eventslog != nil {
	// 	if err := c.eventslog.Close(); err != nil {
	// 		log.Errorf("eventslog client close error: %s", err.Error())
	// 	}
	// }
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service" yaml:"service"`

		Pgsql initialize.PostgresConfig `json:"postgresql" yaml:"postgresql"`
		Kafka initialize.KafkaConfig    `json:"kafka" yaml:"kafka"`
	}

	clients struct {
		// TODO addrbook: добавить интерфейсы для писателя кафки и клиента постгреса
		// database  *clientAuthenticator.Client
		// msgequeue
	}
)

const (
	defaultTickDuration = time.Second
)

package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	dbConnector "authenticator/src/adapters/postgresql"
	apiAuthGrpc "authenticator/src/api/server/grpc"
	srvAuthenticator "authenticator/src/services/authenticator"
	mqConnector "tools/infrastructure/kafka"

	"tools/infrastructure/postgresql"
	"tools/initialize"
	"tools/log"
	"tools/utils"

	"golang.org/x/sync/errgroup"
)

const (
	jaegerServiceName = "service.authenticator"
)

var (
	configFilePathParam = flag.String("config_file", "", "config file path")
	logLevelParam       = flag.String("log_level", "debug", "log level")
)

func main() {
	// TODO addrbook: проинициализировать сервис шлюза
	// 1) подключиться к БД (postgresql)
	// 2) подключиться к кафке
	// 3) подключиться к jaeger
	// 4) включить ручку метрик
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
	// TODO addrbook: запилить подключение к кафке и postgresql
	clients := initClients(ctx, &cfg)
	defer clients.Close()

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.TlsConfig()

	apiAuthGrpc.RunService(
		ctx,
		cfg.Service.Port,
		srvAuthenticator.New(dbConnector.New(clients.database), cfg.AdminToken),
		errgrp,
		tlsServerCfg,
	)
	// TODO addrbook: запустить разгребатор-отправлятор событий
	log.Info("authenticator is running now")

	errgrp.Wait()
	log.Info("authenticator is stopping now")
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

	handlerDb := func(ctx context.Context) error {
		switch conn, err := cfg.Pgsql.Init(); err {
		case nil:
			if err := conn.PingContext(ctx); err != nil {
				return err
			}

			res.database = conn
		default:
			log.Errorf("Database connect error: %s", err.Error())
			return err
		}

		return nil
	}

	handlerMq := func(ctx context.Context) error {
		switch p, err := cfg.Kafka.InitProducer(); err {
		case nil:
			res.msgqueue = p
		default:
			log.Errorf("Messagequeue connect error: %s", err.Error())
			return err
		}

		return nil
	}

	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerDb) })
	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerMq) })

	return res
}

func (c clients) Close() {
	if c.database != nil {
		if err := c.database.Close(); err != nil {
			log.Errorf("database client closing error: %s", err.Error())
		}
	}

	if c.msgqueue != nil {
		if err := c.msgqueue.Close(); err != nil {
			log.Errorf("message queue client closing error: %s", err.Error())
		}
	}
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service" yaml:"service"`

		Scylla initialize.ScyllaConfig `json:"scylla" yaml:"scylla"`
		Kafka  initialize.KafkaConfig  `json:"kafka" yaml:"kafka"`

		AdminToken string `json:"admin_token" yaml:"admin_token"`
	}

	clients struct {
		database *scylladb.DB
		msgqueue *mqConnector.Consumer
	}
)

const (
	defaultTickDuration = time.Second
)

