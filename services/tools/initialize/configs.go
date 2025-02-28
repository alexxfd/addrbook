package initialize

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"

	"tools/log"

	yaml "gopkg.in/yaml.v2"
)

// TODO addrbook: запилить инициализацию кафки, grpc и прочего, что повторяется в разных сервисах (? или вынести в tools ?)

func ReadConfig(cfgPath string, out interface{}) {
	if cfgPath == "" {
		log.Fatal("config file path must be set")
	}

	cfgFile, err := os.Open(cfgPath)
	if err != nil {
		log.Fatalf("config file (%s) open error: %s", cfgPath, err.Error())
	}
	defer func(c io.Closer) {
		if err := c.Close(); err != nil {
			log.Warnf("config file (%s) close error: %s", cfgPath, err.Error())
		}
	}(cfgFile)

	var dec decoder
	switch cfgExt := filepath.Ext(cfgPath); cfgExt {
	case ".json":
		log.Debug("config file is JSON")
		dec = json.NewDecoder(cfgFile)
	case ".yaml", ".yml":
		log.Debug("config file is YAML")
		dec = yaml.NewDecoder(cfgFile)
	default:
		log.Fatalf("unknown config file type: %s", cfgExt)
	}

	if err := dec.Decode(out); err != nil {
		log.Fatalf("config file (%s) parse error: %s", cfgFile, err.Error())
	}
}

type (
	ServiceConfig struct {
		Port uint16     `json:"port" yaml:"port"`
		Tls  *TlsConfig `json:"tls,omitempty" yaml:"tls,omitempty"`

		Jaeger  *JaegerConfig  `json:"jaeger,omitempty" yaml:"jaeger,omitempty"`
		Metrics *MetricsConfig `json:"metrics,omitempty" yaml:"metrics,omitempty"`

		InitTimeoutSec uint64 `json:"init_timeout_sec" yaml:"init_timeout_sec"`
	}

	ClientConfig struct {
		Host string     `json:"host" yaml:"host"`
		Tls  *TlsConfig `json:"tls,omitempty" yaml:"tls,omitempty"`
	}

	KafkaConfig struct {
		Hosts []string `json:"hosts" yaml:"hosts"`

		ConsumerGroup string `json:"consumer_group" yaml:"consumer_group"`
	}

	PostgresConfig struct {
		Host   string `json:"host" yaml:"host"`
		Port   uint16 `json:"port" yaml:"port"`
		DbName string `json:"dbname", yaml:"dbname"`

		Auth *PgAuth `json:"auth,omitempty" yaml:"auth,omitempty"`
	}

	PgAuth struct {
		Username string `json:"username" yaml:"username"`
		Password string `json:"password" yaml:"password"`
	}

	decoder interface {
		Decode(v interface{}) error
	}
)
