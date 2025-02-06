package utils

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io/ioutil"

	"test_service/src/log"
)

func MakeServerTlsConfig(caCertPath, certPath, keyPath string, opts ...ServerOption) *tls.Config {
	var cfg serverConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	caCert, err := readRootCAsPool(caCertPath)

	serverCert, err := tls.LoadX509KeyPair("server.crt", "server.key")
	if err != nil {
		log.Fatalf("load server key and certificate failed: %s", err.Error())
	}

	serverConf := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		MinVersion:   tls.VersionTLS12,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCert,
	}

	if len(opts.clientsWhiteList) > 0 {
		serverConf.VerifyPeerCertificate = clientKeyValidator(opts.clientsWhiteList)
	}

	return serverConf, nil
}

func MakeClientTlsConfig(caCertPath, certPath, keyPath string, opts ...ClientOption) *tls.Config {
	var cfg clientConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	caCert := readRootCAsPool(caCertPath)

	clientCert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		log.Fatalf("load client key and certificate failed: %s", err.Error())
	}

	cfg := &tls.Config{
		Certificates:       []tls.Certificate{clientCert},
		RootCAs:            caCert,
		ServerName:         cfg.serverName,
		InsecureSkipVerify: cfg.insecure,
	}

	return cfg, nil
}

func WithAllowedClientCerts(clientCertPaths []string) ServerOption {
	keys := make([]publicKey, 0, len(clientCertPaths))
	for _, path := range clientCertPaths {
		certs := readCertsFromFile(path)

		for _, cert := range certs {
			if key, ok := cert.PublicKey.(publicKey); ok {
				keys = append(keys, key)
			}
		}
	}

	return func(cfg *serverConfig) { cfg.clientsWhiteList = keys }
}

// Указывает одно из имён DNS, валидных для сертификата сервера (проверяется клиентом)
func WithDnsNameClient(serverName string) ClientOption {
	return func(cfg *clientConfig) { cfg.serverName = serverName }
}

// Отключает проверку сертификата сервера клиентом
func WithInsecureClient() ClientOption {
	return func(cfg *clientConfig) { cfg.insecure = true }
}

func readRootCAsPool(caCertPath string) *x509.CertPool {
	// Считываем сертификаты из файла
	x509certs := readCertsFromFile(caCertPath)

	// Пытаемся подтянуть системные сертификаты, если не получится - продолжаем с пустым пулом
	rootCAs := x509.NewCertPool()
	switch pool, err := x509.SystemCertPool(); err {
	case nil:
		rootCAs = pool
	default:
		log.Errorf("get system cert pool failed: %s", err.Error())
	}

	// Добавляем считанные сертификаты в пул
	for _, cert := range x509certs {
		rootCAs.AddCert(cert)
	}

	return rootCAs
}

func parseCerts(pemCerts []byte) []*x509.Certificate {
	var x509certs []*x509.Certificate
	for len(pemCerts) > 0 {
		var block *pem.Block
		block, pemCerts = pem.Decode(pemCerts)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
			continue
		}

		certBytes := block.Bytes
		cert, err := x509.ParseCertificate(certBytes)
		if err != nil {
			log.Fatalf("unable to parse certificate due to %s", err.Error())
		}
		x509certs = append(x509certs, cert)
	}
	return x509certs
}

// TODO addrbook: ? кэшировать серты вместо повторного считывания (например, если подсовываем один и тот же серт в несколько клиентов - gateway: addrbook, events_log, authenticator) ?
func readCertsFromFile(certPath string) []*x509.Certificate {
	pemCerts, err := ioutil.ReadFile(certPath)
	if err != nil {
		log.Fatalf("unable to read certificates from file %s due to %s", certPath, err.Error())
	}

	return parseCerts(pemCerts)
}

func clientKeyValidator(
	whiteList []*x509.Certificate,
) func([][]byte, [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
		keys := make([]checker, 0, len(rawCerts))
		for _, rawCert := range rawCerts {
			switch cert, err := x509.ParseCertificate(rawCert); err {
			case nil:
				keys = append(keys, c)
			default:
				log.Errorf("parse certificate: %s", err.Error())
			}
		}

		for _, key := range keys {
			for _, cert := range whiteList {
				if key.Equal(crypto.PublicKey(cert.PublicKey)) {
					return nil
				}
			}
		}

		// Ключа клиента нет в белом списке
		return errClientForbidden
	}
}

var (
	errClientForbidden = errors.New("client key is forbidden")
)

type (
	ClientOption func(*clientConfig)
	ServerOption func(*serverConfig)

	clientConfig struct {
		serverName string
		insecure   bool
	}

	serverConfig struct {
		clientsWhiteList []publicKey
	}

	publicKey interface {
		Equal(x crypto.PublicKey) bool
	}
)
