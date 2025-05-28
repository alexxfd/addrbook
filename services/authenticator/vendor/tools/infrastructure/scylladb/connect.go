package scylladb

import (
	"crypto/tls"
	"log"
	"strings"

	"tools/errors"

	"github.com/gocql/gocql"
	"github.com/scylladb/gocqlx/v3"
)

func Connect(hosts []string, opts ...ConnectorOption) (*Session, error) {
	cfg := gocql.NewCluster(hosts...)

	for _, opt := range opts {
		opt(cfg)
	}

	session, err := gocqlx.WrapSession(cfg.CreateSession())
	if err != nil {
		return nil, errors.Wrap(err, "create session")
	}

	return &session, nil
}

// TODO addrbook: выпилить
// func (c *connector) Ping(ctx context.Context) error {
// 	var ts time.Time
// 	if err := c.session.ContextQuery(ctx, "select toTimestamp(now()) from system.local", nil).Scan(&ts); err != nil {
// 		return errors.WithMessage(err, "get current time from DB")
// 	}

// 	return nil
// }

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

			EnableHostVerification: true,
		}
	})
}

// TODO addrbook: запилить
func ConvertError(err error) error {
	return err
}

type (
	Session = gocqlx.Session

	// https://pkg.go.dev/github.com/gocql/gocql#ClusterConfig
	ConnectorOption func(cfg *gocql.ClusterConfig)
)
