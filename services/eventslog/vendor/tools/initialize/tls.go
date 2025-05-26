package initialize

import (
	nativeTLS "crypto/tls"

	"tools/tls"
)

func (cfg *TlsServerConfig) TlsConfig() *nativeTLS.Config {
	if cfg == nil || !cfg.Enabled {
		return nil
	}

	var opts []tls.ServerOption

	if len(cfg.AllowedCertsList) > 0 {
		opts = append(opts, tls.WithAllowedClientCerts(cfg.AllowedCertsList))
	}

	if cfg.SkipClientCertRequest {
		opts = append(opts, tls.WithSkipClientCertificateCheck())
	}

	return tls.MakeServerTlsConfig(cfg.CaCertPath, cfg.CertPath, cfg.KeyPath, opts...)
}

func (cfg *TlsClientConfig) TlsConfig() *nativeTLS.Config {
	if cfg == nil || !cfg.Enabled {
		return nil
	}

	var opts []tls.ClientOption
	if cfg.AllowedDnsName != "" {
		opts = append(opts, tls.WithDnsNameClient(cfg.AllowedDnsName))
	}

	if cfg.SkipServerCertCheck {
		opts = append(opts, tls.WithInsecureClient())
	}

	return tls.MakeClientTlsConfig(cfg.CaCertPath, cfg.CertPath, cfg.KeyPath, opts...)
}

type (
	TlsServerConfig struct {
		Enabled bool `json:"enabled" yaml:"enabled"`

		// Путь к корневому сертификату (нужен для проверки сертификата удалённой стороны)
		CaCertPath string `json:"ca_cert_path" yaml:"ca_cert_path"`

		// Путь к своему сертификату
		CertPath string `json:"cert_path" yaml:"cert_path"`

		// Путь к своему ключу
		KeyPath string `json:"key_path" yaml:"key_path"`

		// Список разрешённых сертификатов (путей к файлам) для валидации входящих запросов сервером
		AllowedCertsList []string `json:"allowed_certs_list" yaml:"allowed_certs_list"`

		// Не запрашивать клиентский сертификат
		SkipClientCertRequest bool `json:"no_client_cert_request" yaml:"no_client_cert_request"`
	}

	TlsClientConfig struct {
		Enabled bool `json:"enabled" yaml:"enabled"`

		// Путь к корневому сертификату (нужен для проверки сертификата удалённой стороны)
		CaCertPath string `json:"ca_cert_path" yaml:"ca_cert_path"`

		// Путь к своему сертификату
		CertPath string `json:"cert_path" yaml:"cert_path"`

		// Путь к своему ключу
		KeyPath string `json:"key_path" yaml:"key_path"`

		// Имя DNS для валидации клиентом
		AllowedDnsName string `json:"allowed_dns_name" yaml:"allowed_dns_name"`

		// Отключение проверки клиентом сертификата сервера
		SkipServerCertCheck bool `json:"skip_server_cert_check" yaml:"skip_server_cert_check"`
	}
)
