package tls

import (
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io/ioutil"

	"tools/log"
)

func MakeServerTlsConfig(caCertPath, certPath, keyPath string, opts ...ServerOption) *tls.Config {
	var cfg serverConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	caCert := readRootCAsPool(caCertPath)

	serverCert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		log.Fatalf("load server key and certificate failed: %s", err.Error())
	}

	serverConf := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		MinVersion:   tls.VersionTLS12,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCert,
	}

	if cfg.noAskClientCert {
		serverConf.ClientAuth = tls.NoClientCert
	}

	if len(cfg.clientKeysWhiteList) > 0 {
		serverConf.VerifyPeerCertificate = clientKeyValidator(cfg.clientKeysWhiteList)
	}

	return serverConf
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

	return &tls.Config{
		Certificates:       []tls.Certificate{clientCert},
		RootCAs:            caCert,
		ServerName:         cfg.serverName,
		InsecureSkipVerify: cfg.insecure,
	}
}

func WithSkipClientCertificateCheck() ServerOption {
	return func(cfg *serverConfig) { cfg.noAskClientCert = true }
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

	return func(cfg *serverConfig) { cfg.clientKeysWhiteList = keys }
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

func readCertsFromFile(certPath string) []*x509.Certificate {
	pemCerts, err := ioutil.ReadFile(certPath)
	if err != nil {
		log.Fatalf("unable to read certificates from file %s due to %s", certPath, err.Error())
	}

	return parseCerts(pemCerts)
}

func clientKeyValidator(whiteList []publicKey) func([][]byte, [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
		clientKeys := make([]publicKey, 0, len(rawCerts))
		for _, rawCert := range rawCerts {
			switch cert, err := x509.ParseCertificate(rawCert); err {
			case nil:
				if pkey, ok := cert.PublicKey.(publicKey); ok {
					clientKeys = append(clientKeys, pkey)
				}
			default:
				log.Errorf("parse certificate: %s", err.Error())
			}
		}

		for _, clientKey := range clientKeys {
			for _, allowedKey := range whiteList {
				if clientKey.Equal(allowedKey) {
					return nil
				}
			}
		}

		// Ключа клиента нет в белом списке
		return errClientForbidden
	}
}

// TODO addrbook: ? заиспользовать чёрные/белые списки по IP и DNS ?
/*
	serverConf := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		GetConfigForClient: func(hi *tls.ClientHelloInfo) (*tls.Config, error) {
			serverConf := &tls.Config{
				Certificates: []tls.Certificate{serverCert},
				MinVersion:            tls.VersionTLS12,
				ClientAuth:            tls.RequireAndVerifyClientCert,
				ClientCAs:             rootCAs,
				VerifyPeerCertificate: getClientValidator(rootCAs, hi, clientCerts),
			}
			return serverConf, nil
		},
	}

	func getClientValidator(rootCAs *x509.CertPool, helloInfo *tls.ClientHelloInfo, whiteList []*x509.Certificate) func([][]byte, [][]*x509.Certificate) error {
	return func(rawCerts [][]byte, verifiedChains [][]*x509.Certificate) error {
		//copied from the default options in src/crypto/tls/handshake_server.go, 680 (go 1.11)
		//but added DNSName
		clientIpAddr := strings.Split(helloInfo.Conn.RemoteAddr().String())
		opts := x509.VerifyOptions{
			Roots:         rootCAs,
			CurrentTime:   time.Now(),
			Intermediates: x509.NewCertPool(),
			KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
			DNSName:       clientIpAddr,
		}
		_, err := verifiedChains[0][0].Verify(opts)

		switch hosts, err := net.DefaultResolver.LookupAddr(context.Background(), opts.DNSName); err {
		case nil:
			// Проверяем, что хотя бы один из hosts есть в белом списке, и ни одного хоста - в чёрном
			fmt.Printf("client validator: client DNS: %s\n", strings.Join(hosts, ";"))
		default:
			log.Errorf("client validator: resolver error: %w", err)
		}
		// return err

		// ...

		return nil
	}
}
*/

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
		noAskClientCert     bool
		clientKeysWhiteList []publicKey
	}

	publicKey interface {
		Equal(x crypto.PublicKey) bool
	}
)
