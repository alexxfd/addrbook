package main

import (
	"context"
	"flag"
	"io"
	"os/signal"
	"syscall"
	"time"

	mqConnector "addrbook/src/adapters/kafka"
	dbConnector "addrbook/src/adapters/mongodb"
	apiAddrbookGrpc "addrbook/src/api/server/grpc"
	srvNotifier "addrbook/src/services/notifier"
	srvStorage "addrbook/src/services/storage"

	"tools/initialize"
	"tools/log"
	"tools/utils"

	"golang.org/x/sync/errgroup"
)

const (
	jaegerServiceName = "service.addressbook"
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

	apiAddrbookGrpc.RunService(
		ctx,
		cfg.Service.Port,
		srvStorage.New(clients.database, clients.msgqueue),
		errgrp,
		cfg.Service.Tls.TlsConfig(),
	)

	// Запуск "разгребатора" очереди сообщений на отправку
	notifySender := srvNotifier.New(clients.database, clients.msgqueue, 0, 0, 1024)
	errgrp.Go(func() error {
		log.Debug("notify sender cycle starting...")
		notifySender.RunNotificationsHandlerCycle(ctx)
		return nil
	})

	log.Info("addressbook is running now")

	errgrp.Wait()
	log.Info("addressbook is stopping now")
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
		// TODO addrbook: включить подключение к redis-у
		return nil
		switch conn, err := cfg.Mongo.Init(); err {
		case nil:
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
			log.Errorf("Message queue connect error: %s", err.Error())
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

		Mongo initialize.MongoConfig `json:"mongo" yaml:"mongo"`
		Kafka initialize.KafkaConfig `json:"kafka" yaml:"kafka"`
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
