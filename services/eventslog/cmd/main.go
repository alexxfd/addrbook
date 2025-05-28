package main

import (
	"context"
	"flag"
	"io"
	"os/signal"
	"syscall"
	"time"

	mqConnector "eventslog/src/adapters/kafka"
	dbConnector "eventslog/src/adapters/scylladb"
	apiEvLogGrpc "eventslog/src/api/server/grpc"
	srvStorage "eventslog/src/services/storage"

	"tools/errors"
	"tools/initialize"
	"tools/log"
	"tools/utils"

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

	eventsStorage := srvStorage.New(clients.database)
	apiEvLogGrpc.RunService(
		ctx,
		cfg.Service.Port,
		eventsStorage,
		errgrp,
		cfg.Service.Tls.TlsConfig(),
	)

	errgrp.Go(func() error {
		err := clients.msgqueue.ConsumeEvent(ctx, eventsStorage)
		return errors.Wrap(err, "authenticator notifications consume")
	})

	log.Info("eventslog is running now")

	errgrp.Wait()
	log.Info("eventslog is stopping now")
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
		switch conn, err := cfg.Scylla.Init(); err {
		case nil:
			res.database, res.dbCloser = dbConnector.New(conn), &dummyCloser{conn}
		default:
			log.Errorf("Database connect error: %s", err.Error())
			return err
		}

		return nil
	}

	handlerMq := func(ctx context.Context) error {
		switch c, err := cfg.Kafka.InitConsumerGroup(); err {
		case nil:
			res.msgqueue, res.mqCloser = mqConnector.New(c), c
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

func (dc dummyCloser) Close() error {
	dc.c.Close()
	return nil
}

type (
	Config struct {
		Service initialize.ServiceConfig `json:"service" yaml:"service"`

		Scylla initialize.ScyllaConfig `json:"scylla" yaml:"scylla"`
		Kafka  initialize.KafkaConfig  `json:"kafka" yaml:"kafka"`

		AdminToken string `json:"admin_token" yaml:"admin_token"`
	}

	clients struct {
		database *dbConnector.Adapter
		msgqueue *mqConnector.Consumer

		dbCloser io.Closer
		mqCloser io.Closer
	}

	dummyCloser struct {
		c interface{ Close() }
	}
)

const (
	defaultTickDuration = time.Second
)
