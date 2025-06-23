package scylladb

import (
	"context"
	"crypto/tls"
	"log"
	"strings"
	"time"

	// "tools/errors"

	"github.com/gocql/gocql"
)

func Connect(hosts []string, opts ...ConnectorOption) (*Session, error) {
	cfg := gocql.NewCluster(hosts...)

	for _, opt := range opts {
		opt(cfg)
	}

	sess, err := cfg.CreateSession()
	if err != nil {
		return nil, err
	}

	return &Session{sess}, nil
}

func (s Session) Ping(ctx context.Context) error {
	const query = "select toTimestamp(now()) from system.local"
	var ts time.Time
	return ConvertError(s.Query(query).WithContext(ctx).Scan(&ts))
}

func WithPort(port uint16) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) { cfg.Port = int(port) })
}

func WithConectionsNumber(numConns int) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) { cfg.NumConns = numConns })
}

func WithConsistencyLevel(clStr string) ConnectorOption {
	cl, err := gocql.ParseConsistencyWrapper(strings.ToUpper(clStr))
	if err != nil {
		log.Fatalf("invalid consistency level: %s", clStr)
	}
	return ConnectorOption(func(cfg *gocql.ClusterConfig) { cfg.Consistency = cl })
}

func WithKeyspace(keyspace string) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) { cfg.Keyspace = keyspace })
}

func WithProtocolVersion(version int) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) { cfg.ProtoVersion = version })
}

func WithAuthentication(username, password string) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) {
		cfg.Authenticator = gocql.PasswordAuthenticator{
			Username: username,
			Password: password,
		}
	})
}

func WithTLS(tlsCfg *tls.Config) ConnectorOption {
	return ConnectorOption(func(cfg *gocql.ClusterConfig) {
		cfg.SslOpts = &gocql.SslOptions{
			Config: tlsCfg,

			EnableHostVerification: false,
		}
	})
}

func ConvertError(err error) error {
	if err == nil {
		return nil
	}

	var errBase error
	switch errors.Cause(err) {
	/*
	TODO addrbook: ? запилить остальные ?
	ErrNotFound             = errors.New("not found")
	ErrUnavailable          = errors.New("unavailable")
	ErrUnsupported          = errors.New("feature not supported")
	ErrTooManyStmts         = errors.New("too many statements")
	ErrUseStmt              = errors.New("use statements aren't supported. Please see https://github.com/apache/cassandra-gocql-driver for explanation.")
	ErrSessionClosed        = errors.New("session has been closed")
	ErrNoConnections        = errors.New("gocql: no hosts available in the pool")
	ErrNoKeyspace           = errors.New("no keyspace provided")
	ErrKeyspaceDoesNotExist = errors.New("keyspace does not exist")
	ErrNoMetadata           = errors.New("no metadata available")

	ErrQueryArgLength    = errors.New("gocql: query argument length mismatch")
	ErrTimeoutNoResponse = errors.New("gocql: no response received from cassandra within timeout period")
	ErrTooManyTimeouts   = errors.New("gocql: too many query timeouts on the connection")
	ErrConnectionClosed  = errors.New("gocql: connection closed waiting for response")
	ErrNoStreams         = errors.New("gocql: no streams available on connection")
	*/
	case gocql.ErrNotFound:
		errBase = errors.ErrNotFound
	default:
		errBase = errors.ErrInternalError
	}

	return errors.Wrap(errBase, err.Error())
}

type (
	Session struct {
		*gocql.Session
	}

	// https://pkg.go.dev/github.com/gocql/gocql#ClusterConfig
	ConnectorOption func(cfg *gocql.ClusterConfig)
)
