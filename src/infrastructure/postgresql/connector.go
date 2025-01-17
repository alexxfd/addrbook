package postgresql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"test_service/src/log"
	"test_service/src/types"

	"github.com/go-faster/errors"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func NewConnector(host string, opts ...ConnectorOption) (*Connector, error) {
	cfg := &config{
		host: host,
		port: defaultPort,

		username: defaultUser,
		password: defaultPass,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	db, err := sqlx.Open(driverName, cfg.makeConnString())
	if err != nil {
		return nil, errors.Wrap(err, "connection to DB")
	}

	return &Connector{db: db}, nil
}

func (c *Connector) Close() error {
	return convertPgError(c.db.Close())
}

// Проверка соединения с БД
func (c *Connector) Ping(ctx context.Context) error {
	return convertPgError(c.db.PingContext(ctx))
}

func (cfg *config) makeConnString() string {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s",
		cfg.host, cfg.port, cfg.username, cfg.password,
	)

	var sslParams []string

	if cfg.sslConfig != nil {
		sslParams = append(sslParams, fmt.Sprintf(" sslmode=%s", cfg.sslConfig.mode))

		if cfg.sslConfig.caPath != "" {
			sslParams = append(sslParams, fmt.Sprintf(" sslrootcert=%s", cfg.sslConfig.caPath))
		}

		if cfg.sslConfig.keyPath != "" {
			sslParams = append(sslParams, fmt.Sprintf(" sslkey=%s", cfg.sslConfig.keyPath))
		}

		if cfg.sslConfig.keyPath != "" {
			sslParams = append(sslParams, fmt.Sprintf(" sslcert=%s", cfg.sslConfig.certPath))
		}
	} else {
		sslParams = []string{fmt.Sprintf(" sslmode=%s", defaultSSL)}
	}

	connStr += strings.Join(sslParams, " ")

	if cfg.dbname != "" {
		connStr += fmt.Sprintf(" database=%s", cfg.dbname)
	}

	return connStr
}

func WithAuthentication(username, password string) ConnectorOption {
	return ConnectorOption(func(cfg *config) { cfg.username, cfg.password = username, password })
}

func WithPort(port uint16) ConnectorOption {
	return ConnectorOption(func(cfg *config) { cfg.port = port })
}

func WithSSL(sslmode, certPath, keyPath, caPath string) ConnectorOption {
	// Возможные варианты sslmode:
	// "require" (default), "verify-full", "verify-ca", and "disable"
	sslConfig := &sslConfig{
		mode:     sslmode,
		caPath:   caPath,
		certPath: certPath,
		keyPath:  keyPath,
	}
	return ConnectorOption(func(cfg *config) { cfg.sslConfig = sslConfig })
}

func WithDatabase(dbname string) ConnectorOption {
	return ConnectorOption(func(cfg *config) { cfg.dbname = dbname })
}

func handleResult(res sql.Result, errSrc error) (wasAffected bool, err error) {
	if err = convertPgError(errSrc); err == nil {
		affected, err := res.RowsAffected()
		wasAffected = affected > 0
		if err != nil {
			err = errors.Wrapf(types.ErrInternalError, "get rows affected: %s", err.Error())
		}
	}

	return
}

func convertPgError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return types.ErrNotFound
	}

	if sqlState, ok := err.(interface{ SQLState() string }); ok {
		log.Debugf("sql error (%w) state: %s", err, sqlState.SQLState())
		var errBase error
		switch state := strings.ToUpper(sqlState.SQLState()); state {
		// case "22P02": //invalid_text_representation
		// 	errBase = types.ErrInvalidArgument
		case "23505": // unique_violation
			errBase = types.ErrAlreadyExists
		case "3D000": // invalid_catalog_name
			errBase = types.ErrInternalError
		default:
			errBase = types.ErrInternalError
			// TODO: запилить преобразование ошибки
			// https://www.postgresql.org/docs/current/errcodes-appendix.html
		}

		if errBase != nil {
			err = errors.Wrap(errBase, err.Error())
		}
	}

	return err
}

type (
	Connector struct {
		db *sqlx.DB
	}

	ConnectorOption func(cfg *config)

	config struct {
		username string
		password string
		host     string
		port     uint16
		dbname   string

		sslConfig *sslConfig
	}

	sslConfig struct {
		mode     string
		caPath   string
		certPath string
		keyPath  string
	}
)

const (
	driverName = "postgres"

	defaultPort = uint16(5432)
	defaultUser = "postgres"
	defaultPass = "postgres"
	defaultSSL  = "disable"
)
