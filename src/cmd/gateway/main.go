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
	logicSimple "test_service/src/logic/simple"

	"test_service/src/log"

	"github.com/go-faster/errors"
	"golang.org/x/sync/errgroup"
)

var (
	servicePortParameter        = flag.Uint64("service_port", 0xFFFFFFFFFFFFFFFF, "service port (16-bit value)")
	serviceInitTimeoutParameter = flag.Duration("service_initialize_timeout", 0, "service initialize timeout")

	postgresHostParameter     = flag.String("postgres_host", "", "postgresql host")
	postgresPortParameter     = flag.Uint64("postgres_port", 0xFFFFFFFFFFFFFFFF, "postgresql port")
	postgresUsernameParameter = flag.String("postgres_username", "", "postgresql username")
	postgresPasswordParameter = flag.String("postgres_password", "", "postgresql password")
	postgresDatabaseName      = flag.String("postgres_dbname", "", "postgresql database name")

	kafkaHostParameter          = flag.String("kafka_host", "", "kafka host")
	kafkaConsumerGroupParameter = flag.String("kafka_consumer_group", "gateway_consumer_group", "kafka consumer group")
)

func main() {
	flag.Parse()

	var servicePort uint16
	if port := *servicePortParameter; port <= 0xFFFF {
		servicePort = uint16(port)
	} else {
		log.Fatalf("Incorrect port number (%d): must not be greater than %d", port, 0xFFFF)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errgrp, ctx := errgroup.WithContext(ctx)
	defer errgrp.Wait()

	adapters := initialize(ctx)
	defer adapters.Close()

	serviceSimple := logicSimple.New(adapters.database, adapters.mqProducer, adapters.mqConsumer)
	defer func() {
		if err := serviceSimple.Close(); err != nil {
			log.Errorf("service Simple closing error: %s", err.Error())
		}
	}()
	apiGatewayHttp.RunService(ctx, servicePort, serviceSimple, errgrp)

	log.Info("gateway is running now")

	errgrp.Wait()
	log.Info("gateway is stopping now")
}

func initialize(ctx context.Context) *adapters {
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
	if port := *postgresPortParameter; port <= 0xFFFF {
		dbOpts = append(dbOpts, dbConnector.WithPort(uint16(port)))
	}
	if dbname := *postgresDatabaseName; dbname != "" {
		dbOpts = append(dbOpts, dbConnector.WithDatabase(dbname))
	}

	dbAdapter, err := dbConnector.NewConnector(*postgresHostParameter, dbOpts...)
	if err != nil {
		log.Errorf("database connector initialize failed due to %v", err)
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

type (
	adapters struct {
		database *dbConnector.Connector

		mqProducer *mqConnector.Producer
		mqConsumer *mqConnector.Consumer
	}
)

const (
	connectionRetryTimeout = time.Second
)
