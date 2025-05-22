//go:build e2e
// +build e2e

package gateway

import (
	"context"
	"net/http"

	"api/generated/swagger/gateway"

	// "tools/errors"

	"testing"

	"github.com/stretchr/testify/require"
)

func ClientTest(t *testing.T) {
	if _, ok := os.LookupEnv(envNameIsEnabled); !ok {
		t.Skip("gateway e2e tes is disabled")
	}

	r := require.New(t)

	httpClient := http.Client{
		/*Transport: &http.Transport{
			TLSClientConfig: tlsConfig,
			MaxIdleConns:    10,
			IdleConnTimeout: 30 * time.Second,
		},*/
	}

	t.Fatal("TODO addrbook: проинициализировать TLS")

	client, err := gateway.NewClient(os.Getenv(envNameHost), grpc.WithClient(&httpClient))
	r.NoError(err)

	t.Fatal("TODO addrbook: запилить тесты")
}

const (
	envNameIsEnabled = "GATEWAY_IS_ENABLED"
	envNameHost = "GATEWAY_HOST"
)
