//go:build integration

package hello_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-connectrpc/tests/integration/testutil"
)

func TestAPIHelloService_SayHello(t *testing.T) {
	t.Parallel()

	url := testutil.NewServer(t) + "/api/v1/hello"

	status, body := testutil.DoRequest(t, http.MethodGet, url, "")
	require.Equal(t, http.StatusOK, status, "body = %s", body)
	assert.JSONEq(t, `{"message":"Hello World !!"}`, string(body))
}
