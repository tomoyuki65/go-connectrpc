//go:build integration

// Package testutil は、インテグレーションテストの共通処理を提供する
package testutil

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/stretchr/testify/require"

	"go-connectrpc/internal/di"
	"go-connectrpc/internal/presentation/router"
)

// RPCProtocols は、RPC用エンドポイントで確認する通信プロトコルの一覧
var RPCProtocols = []struct {
	Name    string
	Options []connecthttp.Option
}{
	{Name: "Connect"},
	{Name: "gRPC", Options: []connecthttp.Option{connecthttp.WithGRPC()}},
	{Name: "gRPC-Web", Options: []connecthttp.Option{connecthttp.WithGRPCWeb()}},
}

// NewServer は、モックを使わず本番と同じDIコンテナとルーターでサーバーを起動し、URLを返す
func NewServer(t *testing.T) string {
	t.Helper()

	handler, err := router.NewRouter(di.NewContainer())
	require.NoError(t, err)

	server := httptest.NewUnstartedServer(handler)

	// main.goのTLSなしの場合と同じく、HTTP/1.1 + h2cを有効化（gRPCはHTTP/2が必須）
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)
	server.Config.Protocols = protocols

	server.Start()
	t.Cleanup(server.Close)

	return server.URL
}

// NewRPCClient は、生成されたRPCクライアントに渡す、h2cで通信するクライアントを返す
func NewRPCClient(t *testing.T, serverURL string, options ...connecthttp.Option) *connect.Client {
	t.Helper()

	protocols := new(http.Protocols)
	protocols.SetUnencryptedHTTP2(true)
	transport := &http.Transport{Protocols: protocols}
	t.Cleanup(transport.CloseIdleConnections)

	return connect.NewClient(
		connecthttp.NewTransport(&http.Client{Transport: transport}, serverURL, options...),
	)
}

// DoRequest は、HTTPリクエストを実行し、ステータスコードとレスポンスボディを返す
func DoRequest(t *testing.T, method, url, body string) (int, []byte) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), method, url, strings.NewReader(body))
	require.NoError(t, err)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()

	resBody, err := io.ReadAll(res.Body)
	require.NoError(t, err)

	return res.StatusCode, resBody
}
