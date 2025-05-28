package initialize

import (
	"tools/infrastructure/scylladb"
)

func (cfg ScyllaConfig) Init() (*scylladb.Session, error) {
	var opts []scylladb.ConnectorOption

	if cfg.Port > 0 {
		opts = append(opts, scylladb.WithPort(cfg.Port))
	}

	if cfg.Keyspace != "" {
		opts = append(opts, scylladb.WithKeyspace(cfg.Keyspace))
	}

	if cfg.ConnectionsNumber > 0 {
		opts = append(opts, scylladb.WithConectionsNumber(cfg.ConnectionsNumber))
	}

	if cfg.ConsistencyLevel != "" {
		opts = append(opts, scylladb.WithConsistencyLevel(cfg.ConsistencyLevel))
	}

	if cfg.ProtocolVersion > 0 {
		opts = append(opts, scylladb.WithProtocolVersion(cfg.ProtocolVersion))
	}

	if cfg.Auth != nil {
		opts = append(opts, scylladb.WithAuthentication(cfg.Auth.Username, cfg.Auth.Password))
	}

	if tlsCfg := cfg.Tls.TlsConfig(); tlsCfg != nil {
		opts = append(opts, scylladb.WithTLS(tlsCfg))
	}

	return scylladb.Connect(cfg.Hosts, opts...)
}

type (
	ScyllaConfig struct {
		Hosts    []string `json:"hosts" yaml:"hosts"`
		Port     uint16   `json:"port" yaml:"port"`
		Keyspace string   `json:"keyspace" yaml:"keyspace"`

		ConsistencyLevel  string `json:"consistency_level" yaml:"consistency_level"`
		ConnectionsNumber int    `json:"connections_number" yaml:"connections_number"`
		ProtocolVersion   int    `json:"protocol_version" yaml:"protocol_version"`

		Auth *Auth `json:"auth,omitempty" yaml:"auth,omitempty"`

		Tls *TlsClientConfig `json:"tls,omitempty" yaml:"tls,omitempty"`
	}
)
