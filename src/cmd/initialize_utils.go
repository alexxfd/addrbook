package cmd

import (
	"test_service/src/log"
)

// TODO addrbook: запилить инициализацию кафки, grpc и прочего, что повторяется в разных сервисах (? или вынести в infrastructure ?)

func ReadConfig(cfgPath string, out interface{}) {
	if cfgPath == "" {
		log.Fatal("config file path must be set")
	}

	// TODO addrbook: запилить чтение конфига из yaml или json (в зависимости от расширения файла)
	log.Fatal("TODO addrbook: implement")
}

type (
	ServiceConfig struct {
		Port uint16     `json:"port",yaml:"port"`
		Tls  *TlsConfig `json:"tls,omitempty",yaml:"tls,omitempty"`

		InitTimeoutSec uint64 `json:"init_timeout_sec",yaml:"init_timeout_sec"`
	}

	JaegerConfig struct {
		Enabled bool   `json:"enabled",yaml:"enabled"`
		Host    string `json:"host",yaml:"host"`
	}

	MetricsConfig struct {
		Enabled bool   `json:"enabled",yaml:"enabled"`
		URL     string `json:"url",yaml:"url"`
		Port    uint16 `json:"port",yaml:"port"`
	}

	ClientConfig struct {
		Host string     `json:"host",yaml:"host"`
		Tls  *TlsConfig `json:"tls,omitempty",yaml:"tls,omitempty"`
	}

	TlsConfig struct {
		// Путь к корневому сертификату (нужен для проверки сертификата удалённой стороны)
		CaCertPath string `json:"ca_cert_path",yaml:"ca_cert_path"`

		// Путь к своему сертификату
		CertPath string `json:"cert_path",yaml:"cert_path"`

		// Путь к своему ключу
		KeyPath string `json:"key_path",yaml:"key_path"`

		// Список разрешённых сертификатов (путей к файлам) для валидации входящих запросов сервером
		AllowedCertsList []string `json:"allowed_certs_list",yaml:"allowed_certs_list"`

		// Имя DNS для валидации клиентом
		AllowedDnsName string `json:"allowed_dns_name",yaml:"allowed_dns_name"`

		// Отключение проверки клиентом сертификата сервера
		InsecureClient bool `json:"insecure_client",yaml:"insecure_client"`
	}

	KafkaConfig struct {
		Hosts []string `json:"hosts",yaml:"hosts"`

		ConsumerGroup string `json:"consumer_group",yaml:"consumer_group"`
	}

	PostgresConfig struct {
		Host   string `json:"host",yaml:"host"`
		Port   uint16 `json:"port",yaml:"port"`
		DbName string `json:"dbname", yaml:"dbname"`

		Auth *PgAuth `json:"auth,omitempty",yaml:"auth,omitempty"`
	}

	PgAuth struct {
		Username string `json:"username",yaml:"username"`
		Password string `json:"password",yaml:"password"`
	}
)
