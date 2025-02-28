package initialize

import (
	nativeTLS "crypto/tls"

	"tools/tls"
)

// TODO addrbook: запилить инициализацию кафки, grpc и прочего, что повторяется в разных сервисах (? или вынести в tools ?)

func (cfg *TlsConfig) MakeTlsConfigServer() *nativeTLS.Config {
	if cfg == nil {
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

func (cfg *TlsConfig) MakeTlsConfigClient() *nativeTLS.Config {
	if cfg == nil {
		return nil
	}

	var opts []tls.ClientOption
	if cfg.AllowedDnsName != "" {
		opts = append(opts, tls.WithDnsNameClient(cfg.AllowedDnsName))
	}

	if cfg.InsecureClient {
		opts = append(opts, tls.WithInsecureClient())
	}

	return tls.MakeClientTlsConfig(cfg.CaCertPath, cfg.CertPath, cfg.KeyPath, opts...)
}

type (
	TlsConfig struct {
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

		// Имя DNS для валидации клиентом
		AllowedDnsName string `json:"allowed_dns_name" yaml:"allowed_dns_name"`

		// Отключение проверки клиентом сертификата сервера
		InsecureClient bool `json:"insecure_client" yaml:"insecure_client"`
	}
)
