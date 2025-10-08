package main

import (
	"context"
	"flag"
	"io"
	"os/signal"
	"syscall"
	"time"

	mqConnector "authenticator/src/adapters/kafka"
	dbConnector "authenticator/src/adapters/postgresql"
	apiAuthGrpc "authenticator/src/api/server/grpc"
	srvAuthenticator "authenticator/src/services/authenticator"
	srvNotifier "authenticator/src/services/notifier"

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
	defer clients.Close()

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.TlsConfig()

	apiAuthGrpc.RunService(
		ctx,
		cfg.Service.Port,
		srvAuthenticator.New(clients.database, cfg.AdminToken),
		errgrp,
		tlsServerCfg,
	)

	// Запуск "разгребатора" очереди сообщений на отправку
	notifySender := srvNotifier.New(clients.database, clients.msgqueue, 0, 0, 1024)
	errgrp.Go(func() error {
		log.Debug("notify sender cycle starting...")
		notifySender.RunNotificationsHandlerCycle(ctx)
		return nil
	})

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
				if err := conn.Close(); err != nil {
					log.Errorf("Database connection close failed due to %s", err.Error())
				}

				return err
			}

			res.database, res.dbCloser = dbConnector.New(conn), conn
		default:
			log.Errorf("Database connect error: %s", err.Error())
			return err
		}

		return nil
	}

	handlerMq := func(ctx context.Context) error {
		switch p, err := cfg.Kafka.InitProducer(); err {
		case nil:
			res.msgqueue, res.mqCloser = mqConnector.New(p), p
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
	if c.dbCloser != nil {
		if err := c.dbCloser.Close(); err != nil {
			log.Errorf("database client closing error: %s", err.Error())
		}
	}

	if c.mqCloser != nil {
		if err := c.mqCloser.Close(); err != nil {
			log.Errorf("message queue client closing error: %s", err.Error())
		}
	}
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service" yaml:"service"`

		Pgsql initialize.PostgresConfig `json:"postgresql" yaml:"postgresql"`
		Kafka initialize.KafkaConfig    `json:"kafka" yaml:"kafka"`

		AdminToken string `json:"admin_token" yaml:"admin_token"`
	}

	clients struct {
		database *dbConnector.Adapter
		msgqueue *mqConnector.Producer

		dbCloser io.Closer
		mqCloser io.Closer
	}
)

const (
	defaultTickDuration = time.Second
)
