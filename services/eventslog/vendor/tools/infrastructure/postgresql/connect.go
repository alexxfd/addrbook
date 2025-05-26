package postgresql

import (
	"database/sql"
	"fmt"
	"strings"

	"tools/errors"
	"tools/log"

	_ "github.com/lib/pq"
)

func ConvertPgError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return errors.ErrNotFound
	}

	if sqlState, ok := err.(interface{ SQLState() string }); ok {
		log.Debugf("sql error (%w) state: %s", err, sqlState.SQLState())
		var errBase error
		switch state := strings.ToUpper(sqlState.SQLState()); state {
		case "22P02", //invalid_text_representation
			"22P03": // invalid_binary_representation
			errBase = errors.ErrInvalidArgument
		case "23505": // unique_violation
			errBase = errors.ErrAlreadyExists
		case "3D000": // invalid_catalog_name
			errBase = errors.ErrInternalError
		case "42701", // duplicate_column
			"42P03", // duplicate_cursor
			"42P04", // duplicate_database
			"42723", // duplicate_function
			"42P05", // duplicate_prepared_statement
			"42P06", // duplicate_schema
			"42P07", // duplicate_table
			"42712", // duplicate_alias
			"42710": // duplicate_object
			errBase = errors.ErrAlreadyExists
		default:
			errBase = errors.ErrInternalError
			// TODO: запилить преобразование ошибки
			// https://www.postgresql.org/docs/current/errcodes-appendix.html
		}

		if errBase != nil {
			err = errors.Wrap(errBase, err.Error())
		}
	}

	return err
}

func HandleExecResult(res sql.Result, errSrc error) (wasAffected bool, err error) {
	if err = ConvertPgError(errSrc); err != nil {
		return
	}

	affected, err := res.RowsAffected()
	wasAffected = affected > 0
	if err != nil {
		err = errors.Wrapf(errors.ErrInternalError, "get rows affected: %s", err.Error())
	}

	return
}

func ConnectToDB(host string, opts ...ConnectorOption) (*DB, error) {
	cfg := &config{
		host: host,
		port: defaultPort,

		username: defaultUser,
		password: defaultPass,
	}

	for _, opt := range opts {
		opt(cfg)
	}

	return sql.Open(driverName, cfg.makeConnString())
}

func WithAuthentication(username, password string) ConnectorOption {
	return ConnectorOption(func(cfg *config) { cfg.username, cfg.password = username, password })
}

func WithPort(port uint16) ConnectorOption {
	return ConnectorOption(func(cfg *config) { cfg.port = port })
}

func WithSSL(sslmode, certPath, keyPath, caPath string) ConnectorOption {
	if sslmode == "" {
		sslmode = "require"
	}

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

type (
	DB = sql.DB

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
