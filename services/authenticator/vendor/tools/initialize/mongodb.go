package initialize

import (
	"tools/infrastructure/mongodb"
)

func (cfg MongoConfig) Init() (*mongodb.DB, error) {
	var opts []mongodb.ConnectorOption

	if cfg.Auth != nil {
		switch mechanism, err := mongodb.ParseAuthMechanismStr(cfg.Auth.Mechanism); err {
		case nil:
			opts = append(opts, mongodb.WithAuthenticationExt(cfg.Auth.Username, cfg.Auth.Password, cfg.DbName, mechanism))
		default:
			return nil, err
		}
	}

	return mongodb.Connect(cfg.Hosts, cfg.DbName, opts...)
}

type (
	MongoConfig struct {
		Hosts  []string `json:"hosts" yaml:"hosts"`
		DbName string   `json:"database_name" yaml:"database_name"`

		Auth *AuthMongo       `json:"auth,omitempty" yaml:"auth,omitempty"`
		Tls  *TlsClientConfig `json:"tls,omitempty" yaml:"tls,omitempty"`
	}

	AuthMongo struct {
		Username  string `json:"username" yaml:"username"`
		Password  string `json:"password" yaml:"password"`
		Mechanism string `json:"mechanism" yaml:"mechanism"`
	}
)
