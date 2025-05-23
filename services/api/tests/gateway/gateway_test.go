//go:build e2e
// +build e2e

package gateway

import (
	"context"
	"crypto"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"io/ioutil"
	"net/http"

	"api/generated/swagger/gateway"

	"github.com/google/uuid"

	// "tools/errors"

	"testing"

	"github.com/stretchr/testify/require"
)

func ClientTest(t *testing.T) {
	if _, ok := os.LookupEnv(envNameIsEnabled); !ok {
		t.Skip("gateway e2e tes is disabled")
	}

	r := require.New(t)

	adminToken, ok := os.LookupEnv(envNameAdminToken)
	r.True(ok, "admin token must be set in env variable "+envNameAdminToken)

	var tlsConfig *tls.Config
	if _, ok := os.LookupEnv(envNameUseTLS); ok {
		caCertPath, ok := os.LookupEnv(envNameCaCertPath)
		r.True(ok, "CA cert path must be set")

		caCert := readRootCAsPool(t, caCertPath)

		tlsConfig = &tls.Config{
			RootCAs:    caCert,
			ServerName: "gateway",
		}
	}

	httpClient := http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
			MaxIdleConns:    10,
			IdleConnTimeout: 30 * time.Second,
		},
	}

	client, err := gateway.NewClient(os.Getenv(envNameHost), grpc.WithClient(&httpClient))
	r.NoError(err)

	var usersTested bool
	t.Run("Users", func(t *testing.T) {
		r := require.New(t)
		t.Fatal("TODO addrbook: implement")
		// Что проверить:
		// 1) создание пользака (с кривым админ-токеном, с норм админ-токеном, с повторным логином)
		// 2) получить список логинов
		// 3) удалить пользака, проверить изменение списка логинов

		usersTested = true
	})
	r.True(usersTested)

	var loginTested bool
	t.Run("Login", func(t *testing.T) {
		r := require.New(t)
		t.Fatal("TODO addrbook: implement")
		// Что проверить:
		// 1) залогиниться под норм пользаком (предварительно создать)
		// 2) попытаться залогиниться под кривым пользаком
		// 3) разлогиниться с норм токеном
		// 4) разлогиниться с кривым токеном

		/*var token string
		{
			operationID := uuid.New()
			resp, err := client.Login(
				ctx,
				&gateway.LoginReq{Username: "", Password: ""},
				gateway.LoginParams{XOperationID: gateway.OptUUID{Value: operationID, Set: true}},
			)
			r.NoError(err)

			token = resp.XAuthorizationToken
			t.Logf("Login: operationID=%s, token=%s", operationID.String(), token)
		}
		r.NotEmpty(token)*/

		loginTested = true
	})
	r.True(loginTested)

	/*
			type Invoker interface {
			// AccessUsersLoginDelete invokes DELETE /access/users/{login} operation.
			//
			// Delete user by login.
			//
			// DELETE /access/users/{login}
			AccessUsersLoginDelete(ctx context.Context, params AccessUsersLoginDeleteParams) error
			// AddrbookContactCreate invokes addrbookContactCreate operation.
			//
			// Create contact.
			//
			// POST /addrbook
			AddrbookContactCreate(ctx context.Context, request *Contact, params AddrbookContactCreateParams) (*AddrbookContactCreateCreated, error)
			// AddrbookContactDelete invokes addrbookContactDelete operation.
			//
			// Delete contact for current user.
			//
			// DELETE /addrbook/{contact_id}
			AddrbookContactDelete(ctx context.Context, params AddrbookContactDeleteParams) error
			// AddrbookContactGet invokes addrbookContactGet operation.
			//
			// Get contacts list for current user.
			//
			// GET /addrbook
			AddrbookContactGet(ctx context.Context, params AddrbookContactGetParams) (ContactList, error)
			// AddrbookContactUpdate invokes addrbookContactUpdate operation.
			//
			// Update contact for current user.
			//
			// PATCH /addrbook/{contact_id}
			AddrbookContactUpdate(ctx context.Context, request *Contact, params AddrbookContactUpdateParams) error
			// EventsList invokes eventsList operation.
			//
			// Get events list.
			//
			// GET /events
			EventsList(ctx context.Context, params EventsListParams) ([]Event, error)
			// Login invokes login operation.
			//
			// Get authorization token.
			//
			// POST /access/login
			Login(ctx context.Context, request *LoginReq, params LoginParams) (*LoginOK, error)
			// Logout invokes logout operation.
			//
			// Revoke token.
			//
			// POST /access/logout
			Logout(ctx context.Context, params LogoutParams) error
			// UserCreate invokes userCreate operation.
			//
			// Create new user.
			//
			// POST /access/users
			UserCreate(ctx context.Context, request *UserCreateReq, params UserCreateParams) error
			// UsersLoginList invokes usersLoginList operation.
			//
			// Get users list.
			//
			// GET /access/users
			UsersLoginList(ctx context.Context, params UsersLoginListParams) ([]string, error)
		}
	*/

	t.Fatal("TODO addrbook: запилить тесты")
}

func readRootCAsPool(t *testing.T, caCertPath string) *x509.CertPool {
	// Считываем сертификаты из файла
	x509certs := readCertsFromFile(t, caCertPath)

	// Пытаемся подтянуть системные сертификаты, если не получится - продолжаем с пустым пулом
	rootCAs := x509.NewCertPool()
	switch pool, err := x509.SystemCertPool(); err {
	case nil:
		rootCAs = pool
	default:
		t.Logf("get system cert pool failed: %s", err.Error())
	}

	// Добавляем считанные сертификаты в пул
	for _, cert := range x509certs {
		rootCAs.AddCert(cert)
	}

	return rootCAs
}

func readCertsFromFile(t *testing.T, certPath string) []*x509.Certificate {
	pemCerts, err := ioutil.ReadFile(certPath)
	if err != nil {
		t.Fatalf("unable to read certificates from file %s due to %s", certPath, err.Error())
	}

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
			t.Fatalf("unable to parse certificate due to %s", err.Error())
		}
		x509certs = append(x509certs, cert)
	}
	return x509certs
}

const (
	envNameIsEnabled  = "GATEWAY_IS_ENABLED"
	envNameHost       = "GATEWAY_HOST"
	envNameUseTLS     = "GATEWAY_TLS"
	envNameCaCertPath = "GATEWAY_CA_PATH"
	envNameAdminToken = "GATEWAY_ADMIN_TOKEN"
)
