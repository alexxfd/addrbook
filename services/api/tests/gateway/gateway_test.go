//go:build e2e
// +build e2e

package gateway

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io/ioutil"
	"net/http"
	"os"
	"time"

	"api/generated/swagger/gateway"

	"github.com/google/uuid"

	"tools/errors"

	"testing"

	"github.com/stretchr/testify/require"
)

func TestClient(t *testing.T) {
	if _, ok := os.LookupEnv(envNameIsEnabled); !ok {
		t.Skip("gateway e2e tes is disabled")
	}

	r := require.New(t)

	adminToken, ok := os.LookupEnv(envNameAdminToken)
	r.True(ok, "admin token must be set in env variable "+envNameAdminToken)

	var (
		tlsConfig  *tls.Config
		hostPrefix = "http://"
	)

	if _, ok := os.LookupEnv(envNameUseTLS); ok {
		caCertPath, ok := os.LookupEnv(envNameCaCertPath)
		r.True(ok, "CA cert path must be set")

		caCert := readRootCAsPool(t, caCertPath)

		tlsConfig = &tls.Config{
			RootCAs:    caCert,
			ServerName: "gateway",
		}

		hostPrefix = "https://"
	}

	httpClient := http.Client{
		Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
			MaxIdleConns:    10,
			IdleConnTimeout: 30 * time.Second,
		},
	}

	client, err := gateway.NewClient(hostPrefix+os.Getenv(envNameHost), gateway.WithClient(&httpClient))
	r.NoError(err)

	var usersTested bool
	t.Run("Users", func(t *testing.T) {
		usersTesting(t, client, adminToken)
		usersTested = true
	})
	r.True(usersTested, "users test failed")

	var loginTested bool
	t.Run("Login", func(t *testing.T) {
		loginTesting(t, client, adminToken)
		loginTested = true
	})
	r.True(loginTested, "logins test failed")

	var eventslogTested bool
	t.Run("Eventslog", func(t *testing.T) {
		eventslogTesting(t, client, adminToken)
		eventslogTested = true
	})
	r.True(eventslogTested, "eventslog test failed")

	// TODO addrbook: запилить остальные тесты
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
}

func usersTesting(t *testing.T, client gateway.Invoker, adminToken string) {
	r := require.New(t)
	expectedLoginsList := []string{"password1", "password12", "password123"}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dummyUsersClean(ctx, t, client, adminToken)

	// Запрашиваем список логинов с кривым админ.токеном
	operationID := uuid.New()
	loginsList, err := client.UsersLoginList(
		ctx,
		gateway.UsersLoginListParams{
			XOperationID: gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.Error(err, operationID.String())
	code, _ := parseError(err)
	r.Equal(http.StatusUnauthorized, code, err.Error()+": "+operationID.String())
	r.Empty(loginsList, operationID.String())

	operationID = uuid.New()
	loginsList, err = client.UsersLoginList(
		ctx,
		gateway.UsersLoginListParams{
			XAuthorizationToken: gateway.OptString{Value: "faketoken", Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.Error(err, operationID.String())
	code, _ = parseError(err)
	r.Equal(http.StatusForbidden, code, err.Error()+": "+operationID.String())
	r.Empty(loginsList, operationID.String())

	// Попытка создать пользака с заведомо кривым токеном
	operationID = uuid.New()
	err = client.UserCreate(
		ctx,
		&gateway.UserCreateReq{
			Login:    "password",
			Password: "login",
		},
		gateway.UserCreateParams{
			XAuthorizationToken: gateway.OptString{Value: "faketoken", Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.Error(err, operationID.String())
	code, _ = parseError(err)
	r.Equal(http.StatusForbidden, code, err.Error()+": "+operationID.String())

	operationID = uuid.New()
	loginsList, err = client.UsersLoginList(
		ctx,
		gateway.UsersLoginListParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())
	r.Empty(loginsList, operationID.String())

	// Попытка создать пользака с норм админ. токеном
	for _, login := range expectedLoginsList {
		operationID := uuid.New()
		req := &gateway.UserCreateReq{
			Login:    login,
			Password: "login",
		}
		params := gateway.UserCreateParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		}
		err := client.UserCreate(ctx, req, params)
		r.NoError(err, operationID.String())

		err = client.UserCreate(ctx, req, params)
		r.Error(err, operationID.String())
		code, _ = parseError(err)
		r.Equal(http.StatusConflict, code)
	}

	operationID = uuid.New()
	loginsList, err = client.UsersLoginList(
		ctx,
		gateway.UsersLoginListParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())
	r.Equal(expectedLoginsList, loginsList, operationID.String())

	// Удаление пользака
	operationID = uuid.New()
	err = client.AccessUsersLoginDelete(
		ctx,
		gateway.AccessUsersLoginDeleteParams{
			XAuthorizationToken: gateway.OptString{Value: "faketoken", Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
			Login:               "unexistedlogin",
		},
	)
	r.Error(err, operationID.String())
	code, _ = parseError(err)
	r.Equal(http.StatusForbidden, code, err.Error()+": "+operationID.String())

	operationID = uuid.New()
	err = client.AccessUsersLoginDelete(
		ctx,
		gateway.AccessUsersLoginDeleteParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
			Login:               "unexistedlogin",
		},
	)
	r.NoError(err, operationID.String()) // Так и надо, но должна быть ошибка в спане

	for _, login := range expectedLoginsList {
		operationID = uuid.New()
		err = client.AccessUsersLoginDelete(
			ctx,
			gateway.AccessUsersLoginDeleteParams{
				XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
				XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
				Login:               login,
			},
		)
		r.NoError(err, login+": "+operationID.String())
	}

	operationID = uuid.New()
	loginsList, err = client.UsersLoginList(
		ctx,
		gateway.UsersLoginListParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())
	r.Empty(loginsList)
}

func loginTesting(t *testing.T, client gateway.Invoker, adminToken string) {
	const (
		login    = "password"
		password = "login"
	)

	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	operationID := uuid.New()
	err := client.UserCreate(
		ctx,
		&gateway.UserCreateReq{
			Login:    login,
			Password: password,
		},
		gateway.UserCreateParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())

	operationID = uuid.New()
	resp, err := client.Login(
		ctx,
		&gateway.LoginReq{Username: "fakelogin", Password: password},
		gateway.LoginParams{XOperationID: gateway.OptUUID{Value: operationID, Set: true}},
	)
	r.Nil(resp, operationID.String())
	r.Error(err, operationID.String())
	code, _ := parseError(err)
	r.Equal(http.StatusForbidden, code, err.Error()+": "+operationID.String())

	operationID = uuid.New()
	resp, err = client.Login(
		ctx,
		&gateway.LoginReq{Username: login, Password: "fakepassword"},
		gateway.LoginParams{XOperationID: gateway.OptUUID{Value: operationID, Set: true}},
	)
	r.Nil(resp, operationID.String())
	r.Error(err, operationID.String())
	code, _ = parseError(err)
	r.Equal(http.StatusForbidden, code, err.Error()+": "+operationID.String())

	operationID = uuid.New()
	resp, err = client.Login(
		ctx,
		&gateway.LoginReq{Username: login, Password: password},
		gateway.LoginParams{XOperationID: gateway.OptUUID{Value: operationID, Set: true}},
	)

	r.NotNil(resp, operationID.String())
	r.NoError(err, operationID.String())

	token := resp.XAuthorizationToken
	operationID = uuid.New()
	err = client.Logout(
		ctx,
		gateway.LogoutParams{
			XAuthorizationToken: gateway.OptString{Value: token, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())

	operationID = uuid.New()
	err = client.Logout(
		ctx,
		gateway.LogoutParams{
			XAuthorizationToken: gateway.OptString{Value: token, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())

	operationID = uuid.New()
	err = client.AccessUsersLoginDelete(
		ctx,
		gateway.AccessUsersLoginDeleteParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
			Login:               login,
		},
	)
	r.NoError(err, login+": "+operationID.String())
}

func eventslogTesting(t *testing.T, client gateway.Invoker, adminToken string) {
	const (
		login    = "eventslog_tester"
		password = "login_password_qwerty"
	)

	r := require.New(t)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	operationID := uuid.New()
	err := client.UserCreate(
		ctx,
		&gateway.UserCreateReq{
			Login:    login,
			Password: password,
		},
		gateway.UserCreateParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())

	operationID = uuid.New()
	resp, err := client.Login(
		ctx,
		&gateway.LoginReq{Username: login, Password: password},
		gateway.LoginParams{XOperationID: gateway.OptUUID{Value: operationID, Set: true}},
	)

	r.NotNil(resp, operationID.String())
	r.NoError(err, operationID.String())

	token := resp.XAuthorizationToken
	params := gateway.EventsListParams{
		XAuthorizationToken: gateway.OptString{Value: token, Set: true},
		XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		// FirstTimestamp OptDateTime
		// Count OptUint64
	}

	time.Sleep(3 * time.Second)
	eventsList, err := client.EventsList(ctx, params)
	r.NoError(err, operationID.String())
	r.NotEmpty(eventsList, operationID.String())

	actions := make(map[gateway.EventAction]struct{})
	for _, event := range eventsList {
		r.Equal(event.UserLogin, login)
		actions[event.Action] = struct{}{}
	}

	expectActions := map[gateway.EventAction]struct{}{
		gateway.EventActionUserCreated:  {},
		gateway.EventActionUserLoggedIn: {},
	}

	r.Equal(expectActions, actions)

	operationID = uuid.New()
	err = client.Logout(
		ctx,
		gateway.LogoutParams{
			XAuthorizationToken: gateway.OptString{Value: token, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
		},
	)
	r.NoError(err, operationID.String())

	operationID = uuid.New()
	err = client.AccessUsersLoginDelete(
		ctx,
		gateway.AccessUsersLoginDeleteParams{
			XAuthorizationToken: gateway.OptString{Value: adminToken, Set: true},
			XOperationID:        gateway.OptUUID{Value: operationID, Set: true},
			Login:               login,
		},
	)
	r.NoError(err, login+": "+operationID.String())
}

func dummyUsersClean(ctx context.Context, t *testing.T, client gateway.Invoker, adminToken string) {
	r := require.New(t)
	token := gateway.OptString{Value: adminToken, Set: true}
	loginsList, err := client.UsersLoginList(ctx, gateway.UsersLoginListParams{XAuthorizationToken: token})
	r.NoError(err)

	if len(loginsList) == 0 {
		return
	}

	for _, login := range loginsList {
		err = client.AccessUsersLoginDelete(
			ctx,
			gateway.AccessUsersLoginDeleteParams{
				XAuthorizationToken: token,
				Login:               login,
			},
		)
		r.NoError(err, login)
	}

	loginsList, err = client.UsersLoginList(ctx, gateway.UsersLoginListParams{XAuthorizationToken: token})
	r.NoError(err)
	r.Empty(loginsList)
}

func readRootCAsPool(t *testing.T, caCertPath string) *x509.CertPool {
	// Считываем сертификаты из файла
	x509certs := readCertsFromFile(t, caCertPath)

	// Пытаемся подтянуть системные сертификаты, если не получится - продолжаем с пустым пулом
	rootCAs, err := x509.SystemCertPool()
	require.NoError(t, err)

	// Добавляем считанные сертификаты в пул
	for _, cert := range x509certs {
		rootCAs.AddCert(cert)
	}

	return rootCAs
}

func readCertsFromFile(t *testing.T, certPath string) []*x509.Certificate {
	r := require.New(t)
	pemCerts, err := ioutil.ReadFile(certPath)
	r.NoError(err, certPath)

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
		r.NoError(err)
		x509certs = append(x509certs, cert)
	}
	return x509certs
}

func parseError(err error) (code int, what string) {
	if err == nil {
		return http.StatusOK, ""
	} else if errResp, ok := errors.Cause(err).(errResponse); ok {
		return errResp.GetStatusCode(), errResp.GetResponse().What
	}

	return -1, err.Error()
}

type (
	errResponse interface {
		GetStatusCode() int
		GetResponse() gateway.ErrorResponse
	}
)

const (
	envNameIsEnabled  = "GATEWAY_IS_ENABLED"
	envNameHost       = "GATEWAY_HOST"
	envNameUseTLS     = "GATEWAY_TLS"
	envNameCaCertPath = "GATEWAY_CA_PATH"
	envNameAdminToken = "GATEWAY_ADMIN_TOKEN"
)
