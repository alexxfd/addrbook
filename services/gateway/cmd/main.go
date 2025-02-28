package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"

	apiGatewayHttp "gateway/src/api/server/http"
	// mqConnector "test_service/src/infrastructure/kafka"
	// dbConnector "test_service/src/infrastructure/postgresql"

	"tools/initialize"
	"tools/log"

	// "github.com/go-faster/errors"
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

	/*
		adapters := initializeAdapters(ctx)
		defer adapters.Close()

		serviceSimple := logicSimple.New(adapters.database, adapters.mqProducer, adapters.mqConsumer)
		defer func() {
			if err := serviceSimple.Close(); err != nil {
				log.Errorf("service Simple closing error: %s", err.Error())
			}
		}()

	*/

	var (
		// TODO addrbook: проинициализировать
		addrbookHandler apiGatewayHttp.AddrbookHandler
		authHandler     apiGatewayHttp.AuthHandler
		eventsHandler   apiGatewayHttp.EventsHandler
	)

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.MakeTlsConfigServer()

	apiGatewayHttp.RunService(ctx, cfg.Service.Port, addrbookHandler, authHandler, eventsHandler, errgrp, tlsServerCfg)
	log.Info("gateway is running now")

	errgrp.Wait()
	log.Info("gateway is stopping now")
}

type (
	Config struct {
		Service *initialize.ServiceConfig `json:"service,omitempty",yaml:"service,omitempty"`

		Addrbook      *initialize.ClientConfig `json:"addrbook,omitempty",yaml:"addrbook,omitempty"`
		Authenticator *initialize.ClientConfig `json:"authenticator,omitempty",yaml:"authenticator,omitempty"`
		EventLog      *initialize.ClientConfig `json:"event_log,omitempty",yaml:"event_log,omitempty"`
	}
)
