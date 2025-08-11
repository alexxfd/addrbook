package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"

	"tools/infrastructure/scylladb/migrate"
	"tools/initialize"
	"tools/log"
)

var (
	configFilePathParam = flag.String("config_file", "", "config file path")
	logLevelParam       = flag.String("log_level", "debug", "log level")

	migrationsDirPathParam = flag.String("migrations_dir_path", "", "migrations dir path")

	hostParam              = flag.String("host", "", "scylladb host")
	portParam              = flag.Int64("port", -1, "scylladb port")
	keyspaceParam          = flag.String("keyspace", "", "scylladb keyspace")
	consistencyLevelParam  = flag.String("consistency_level", "", "scylladb consistency level")
	connectionsNumberParam = flag.Int("connections_number", -1, "scylladb connections number")
	protocolVersionParam   = flag.Int("protocol_version", -1, "scylladb protocol version")

	userForceParam = flag.Bool("user_force", false, "use username+password from parameters, not from config")
	usernameParam  = flag.String("username", "", "scylladb username")
	passwordParam  = flag.String("password", "", "scylladb password")

	tlsEnabledParam            = flag.Bool("tls_enabled", false, "enable TLS")
	caCertPathParam            = flag.String("ca_cert_path", "", "CA cert path")
	certPathParam              = flag.String("cert_path", "", "cert path")
	keyPathParam               = flag.String("key_path", "", "TLS key path")
	scylladbDnsNameParam       = flag.String("dns_name", "", "scylladb DNS name")
	skipScylladbCertCheckParam = flag.Bool("skip_scylladb_cert_check", false, "skip scylladb TLS certificate")

	enableConcurrentParam = flag.Bool("enable_concurrent_mode", false, "if set, migrations can be executed concurrently")
	lockNameParam         = flag.String("lock_name", "", "migration lock name")
	lockTableNameParam    = flag.String("lock_table_name", "", "table to store lock flag")
	lockTTLParam          = flag.Uint64("lock_ttl_sec", 0, "lock TTL in seconds")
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
	if cfgFilePath := *configFilePathParam; cfgFilePath != "" {
		log.Info("config path parameter was set - all another connection parameters will be ignored")
		initialize.ReadConfig(cfgFilePath, &cfg)
	} else {
		log.Info("config path is absent - using arguments to configure")

		if host := *hostParam; host != "" {
			cfg.ScyllaCfg.Hosts = []string{host}
		} else {
			log.Fatal("scylladb host must be set")
		}

		switch port := *portParam; {
		case port == -1:
			// Не указано
		case port >= 0 && port <= 0xFFFF:
			// Указан корректный порт
			cfg.ScyllaCfg.Port = uint16(port)
		default:
			// Указан некорректный порт
			log.Fatalf("invalid scylladb port (%d) was set", port)
		}

		cfg.ScyllaCfg.Keyspace = *keyspaceParam
		cfg.ScyllaCfg.ConsistencyLevel = *consistencyLevelParam
		cfg.ScyllaCfg.ConnectionsNumber = *connectionsNumberParam
		cfg.ScyllaCfg.ProtocolVersion = *protocolVersionParam

		if username := *usernameParam; username != "" {
			cfg.ScyllaCfg.Auth = &initialize.Auth{
				Username: username,
				Password: *passwordParam,
			}
		}

		cfg.ScyllaCfg.Tls = &initialize.TlsClientConfig{
			Enabled:             *tlsEnabledParam,
			CaCertPath:          *caCertPathParam,
			CertPath:            *certPathParam,
			KeyPath:             *keyPathParam,
			AllowedDnsName:      *scylladbDnsNameParam,
			SkipServerCertCheck: *skipScylladbCertCheckParam,
		}
	}

	if cfg.MigrationsDirPath == "" {
		if path := *migrationsDirPathParam; path != "" {
			cfg.MigrationsDirPath = path
		} else {
			log.Fatal("migrations dir path must be set")
		}
	}

	if cfg.MigrationsCfg == nil && *enableConcurrentParam {
		cfg.MigrationsCfg = &migrate.MigrationLockConfig{
			LocksTableName: *lockTableNameParam,
			LockName:       *lockNameParam,
			LockTTLSeconds: *lockTTLParam,
		}
	}

	if *userForceParam {
		cfg.ScyllaCfg.Auth = &initialize.Auth{
			Username: *usernameParam,
			Password: *passwordParam,
		}
	}

	if session, err := cfg.ScyllaCfg.Init(); err == nil {
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()

		if err := migrate.MigrateBySession(ctx, session.Session, *migrationsDirPathParam, cfg.MigrationsCfg); err != nil {
			log.Fatalf("scylladb migrations failed: %s", err.Error())
		}
	} else {
		log.Fatalf("scylladb connection failed: %s", err.Error())
	}

	log.Info("done")
}

type (
	Config struct {
		ScyllaCfg         initialize.ScyllaConfig      `json:"scylla" yaml:"scylla"`
		MigrationsDirPath string                       `json:"migrations_dir_path" yaml:"migrations_dir_path"`
		MigrationsCfg     *migrate.MigrationLockConfig `json:"migrations_cfg,omitempty" yaml:"migrations_cfg,omitempty"`
	}
)
