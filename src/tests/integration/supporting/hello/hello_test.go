//go:build integration

package hello_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hellov1 "go-connectrpc/gen/hello/v1"
	"go-connectrpc/gen/hello/v1/hellov1connect"
	"go-connectrpc/tests/integration/testutil"
)

func TestHelloService_SayHello(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := hellov1connect.NewHelloServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			res, err := client.SayHello(t.Context(), &hellov1.SayHelloRequest{})
			require.NoError(t, err)
			assert.Equal(t, "Hello World !!", res.GetMessage())
		})
	}
}

// ConnectプロトコルのHTTP GETで呼び出せることを確認する
func TestHelloService_SayHello_HTTPGet(t *testing.T) {
	t.Parallel()

	url := testutil.NewServer(t) + "/hello.v1.HelloService/SayHello?encoding=json&message=%7B%7D"

	status, body := testutil.DoRequest(t, http.MethodGet, url, "")
	require.Equal(t, http.StatusOK, status, "body = %s", body)
	assert.JSONEq(t, `{"message":"Hello World !!"}`, string(body))
}
