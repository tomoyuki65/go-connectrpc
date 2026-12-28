package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"go-connectrpc/internal/di"
	"go-connectrpc/internal/presentation/middleware"
	"go-connectrpc/internal/presentation/router"
)

// 終了時に処理中のリクエストの完了を待つ最大時間
// .air.tomlのkill_delayとcompose.yamlのstop_grace_periodは、これより長くすること
const shutdownTimeout = 30 * time.Second

// shutdownTimeoutのうち、残っているリクエスト（主にストリーミングRPC）に終了を通知してから待つ時間
// shutdownTimeoutより短くすること
const drainTimeout = 10 * time.Second

func main() {
	// 許可するオリジン設定
	allowedOrigins := splitComma(os.Getenv("ALLOWED_ORIGINS"))

	// WebSocketの有効化設定
	var rpcOptions []connecthttp.Option
	webSocketEnabled := os.Getenv("WEBSOCKET_ENABLED") == "true"
	if webSocketEnabled {
		rpcOptions = append(rpcOptions,
			connecthttp.WithWebSocket(),
			connecthttp.WithWebSocketAllowedOrigins(allowedOrigins...),
		)
	}

	// ルーティング設定
	handler, err := router.NewRouter(di.NewContainer(), rpcOptions...)
	if err != nil {
		slog.Error("failed to build router", "error", err)
		os.Exit(1)
	}

	// ポート番号取得
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// 処理中のリクエストの管理
	drainer := middleware.NewDrainer()

	// HTTPサーバー設定
	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%s", port),
		Handler:           drainer.Wrap(handler),
		ReadHeaderTimeout: envDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:       envDuration("HTTP_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:      envDuration("HTTP_WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:       envDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
	}

	// TLS・h2cの有効化設定（両方オンの場合はTLSを優先）
	tlsEnabled := os.Getenv("TLS_ENABLED") == "true"
	h2cEnabled := os.Getenv("H2C_ENABLED") == "true"
	listen := httpServer.ListenAndServe
	switch {
	case tlsEnabled:
		// HTTP/1.1 + HTTP/2
		listen = func() error {
			return httpServer.ListenAndServeTLS(
				os.Getenv("TLS_CERT_FILE"),
				os.Getenv("TLS_KEY_FILE"),
			)
		}
	case h2cEnabled:
		// HTTP/1.1 + h2c（TLSなしでgRPCを使う場合）
		protocols := new(http.Protocols)
		protocols.SetHTTP1(true)
		protocols.SetUnencryptedHTTP2(true)
		httpServer.Protocols = protocols
	}

	// graceful shutdown用のコンテキスト作成
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// サーバー起動
	slog.Info("start server go-connectrpc")
	if err := serve(ctx, httpServer, drainer, listen, shutdownTimeout, drainTimeout); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped gracefully")
}

// カンマ区切りの文字列を分割し、前後の空白と空の要素を除いて返す
func splitComma(s string) []string {
	var values []string
	for v := range strings.SplitSeq(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}
	return values
}

// 環境変数の値を時間に変換して返す（未設定の場合はデフォルト値を返す）
func envDuration(key string, defaultValue time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultValue
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		slog.Warn("invalid duration, using default", "key", key, "value", v, "default", defaultValue)
		return defaultValue
	}
	return d
}

// サーバー起動処理
func serve(
	ctx context.Context,
	server *http.Server,
	drainer *middleware.Drainer,
	listen func() error,
	timeout, drainTimeout time.Duration,
) error {
	// サーバー起動
	listenErr := make(chan error, 1)
	go func() { listenErr <- listen() }()

	// サーバー起動中にコンテキストが終了した場合、graceful shutdownを実行する
	select {
	case err := <-listenErr:
		// ポートの競合や証明書の誤りなどで、起動に失敗した場合
		return err
	case <-ctx.Done():
	}

	// シャットダウン用コンテキストの作成
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// 期限が近づいても残っているリクエストに、終了を通知する
	timer := time.AfterFunc(timeout-drainTimeout, func() {
		drainer.Notify(connect.NewError(connect.CodeUnavailable, "server is shutting down"))
	})
	defer timer.Stop()

	// graceful shutdownを実行（WebSocketの終了は待たない）
	if err := server.Shutdown(shutdownCtx); err != nil {
		return errors.Join(fmt.Errorf("shutdown: %w", err), server.Close())
	}

	// WebSocketの終了を待つ（WebSocketが無効の場合は、待つ対象がないためすぐに返る）
	if err := drainer.Wait(shutdownCtx); err != nil {
		return fmt.Errorf("drain: %w", err)
	}

	return nil
}
