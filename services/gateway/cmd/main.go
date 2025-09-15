package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	clientAddrbook "gateway/src/api/client/addrbook"
	clientAuthenticator "gateway/src/api/client/authenticator"
	clientEventslog "gateway/src/api/client/eventslog"
	apiGatewayHttp "gateway/src/api/server/http"
	logicAddrbook "gateway/src/logic/addrbook"
	logicAuthenticator "gateway/src/logic/authenticator"
	logicEventslog "gateway/src/logic/eventslog"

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
	// 4) подключиться к сервисам адресной книги и журнала событий (из него выцепляем события по grpc)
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
	defer clients.Close()

	// TLS для сервера
	tlsServerCfg := cfg.Service.Tls.TlsConfig()

	apiGatewayHttp.RunService(
		ctx,
		cfg.Service.Port,
		logicAddrbook.New(clients.addrbook, clients.authenticator),
		logicAuthenticator.New(clients.authenticator),
		logicEventslog.New(clients.authenticator, clients.eventslog),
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

	abTlsCfg := cfg.Addrbook.Tls.TlsConfig()
	handlerAb := func(ctx context.Context) error {
		switch client, err := clientAddrbook.New(ctx, cfg.Addrbook.Host, abTlsCfg); err {
		case nil:
			res.addrbook = client
		default:
			log.Errorf("addrbook connection failed: %s", err.Error())
			return err
		}

		return nil
	}

	authTlsCfg := cfg.Authenticator.Tls.TlsConfig()
	handlerAuth := func(ctx context.Context) error {
		switch client, err := clientAuthenticator.New(ctx, cfg.Authenticator.Host, authTlsCfg); err {
		case nil:
			res.authenticator = client
		default:
			log.Errorf("authenticator connection failed: %s", err.Error())
			return err
		}

		return nil
	}

	evLogTlsCfg := cfg.EventLog.Tls.TlsConfig()
	handlerEvLog := func(ctx context.Context) error {
		switch client, err := clientEventslog.New(ctx, cfg.EventLog.Host, evLogTlsCfg); err {
		case nil:
			res.eventslog = client
		default:
			log.Errorf("eventslog connection failed: %s", err.Error())
			return err
		}

		return nil
	}

	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerAb) })
	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerAuth) })
	errgrp.Go(func() error { return utils.Repeat(ctx, defaultTickDuration, handlerEvLog) })

	return res
}

func (c clients) Close() {
	if c.addrbook != nil {
		if err := c.addrbook.Close(); err != nil {
			log.Errorf("addrbook client close error: %s", err.Error())
		}
	}

	if c.authenticator != nil {
		if err := c.authenticator.Close(); err != nil {
			log.Errorf("authenticator client close error: %s", err.Error())
		}
	}

	if c.eventslog != nil {
		if err := c.eventslog.Close(); err != nil {
			log.Errorf("eventslog client close error: %s", err.Error())
		}
	}
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service" yaml:"service"`

		Addrbook      *initialize.ClientConfig `json:"addressbook,omitempty" yaml:"addressbook,omitempty"`
		Authenticator *initialize.ClientConfig `json:"authenticator,omitempty" yaml:"authenticator,omitempty"`
		EventLog      *initialize.ClientConfig `json:"event_log,omitempty" yaml:"event_log,omitempty"`
	}

	clients struct {
		addrbook      *clientAddrbook.Client
		authenticator *clientAuthenticator.Client
		eventslog     *clientEventslog.Client
	}
)

const (
	defaultTickDuration = time.Second
)
