package initialize

import (
	"context"

	"tools/infrastructure/postgresql"
	"tools/log"
)

func (cfg *PostgresConfig) Init(ctx context.Context) *postgresql.DB {
	var opts []postgresql.ConnectorOption

	if cfg.Port > 0 {
		opts = append(opts, postgresql.WithPort(cfg.Port))
	}

	if cfg.DbName != "" {
		opts = append(opts, postgresql.WithDatabase(cfg.DbName))
	}

	if cfg.Auth != nil {
		opts = append(opts, postgresql.WithAuthentication(cfg.Auth.Username, cfg.Auth.Password))
	}

	if cfg.Ssl != nil {
		opts = append(opts, postgresql.WithSSL(cfg.Ssl.Mode, cfg.Ssl.CaCertPath, cfg.Ssl.CertPath, cfg.Ssl.KeyPath))
	}

	// TODO addrbook: ? добавить сюда цикл повтора ?
	conn, err := postgresql.ConnectToDB(cfg.Host, opts...)
	if err != nil {
		log.Fatalf("connection to postgresql failed due to %s", err.Error())
	}

	return conn
}

type (
	PostgresConfig struct {
		Host   string `json:"host" yaml:"host"`
		Port   uint16 `json:"port" yaml:"port"`
		DbName string `json:"dbname" yaml:"dbname"`

		Auth *PgAuth `json:"auth,omitempty" yaml:"auth,omitempty"`
		Ssl  *PgSSL  `json:"ssl,omitempty" yaml:"ssl,omitempty"`
	}

	PgAuth struct {
		Username string `json:"username" yaml:"username"`
		Password string `json:"password" yaml:"password"`
	}

	PgSSL struct {
		// Параметр sslmode=[require,verify-ca,verify-full] (по умолчанию require)
		Mode string `json:"mode" yaml:"mode"`

		// Путь к корневому сертификату (нужен для проверки сертификата удалённой стороны)
		CaCertPath string `json:"ca_cert_path" yaml:"ca_cert_path"`

		// Путь к своему сертификату
		CertPath string `json:"cert_path" yaml:"cert_path"`

		// Путь к своему ключу
		KeyPath string `json:"key_path" yaml:"key_path"`
	}
)
