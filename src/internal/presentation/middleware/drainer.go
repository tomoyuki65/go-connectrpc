package middleware

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// サーバー停止時に、処理中のリクエストへ終了を通知し、全て終わるまで待つための構造体
// （http.Server.Shutdownでは、WebSocketの終了待ちと、ストリームへの終了の通知ができないため）
type Drainer struct {
	wg     sync.WaitGroup
	ctx    context.Context
	cancel context.CancelCauseFunc
}

func NewDrainer() *Drainer {
	ctx, cancel := context.WithCancelCause(context.Background())
	return &Drainer{ctx: ctx, cancel: cancel}
}

// リクエストを終了待ちの対象に加え、終了の通知を受け取れるようにするミドルウェア
func (d *Drainer) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d.wg.Add(1)
		defer d.wg.Done()

		ctx, cancel := context.WithCancelCause(r.Context())
		defer cancel(nil)

		// 終了の通知を、リクエストに伝える
		webSocket := isWebSocket(r)
		notified := make(chan struct{})
		stop := context.AfterFunc(d.ctx, func() {
			defer close(notified)
			cancel(context.Cause(d.ctx))
			if !webSocket {
				// ボディの読み込み待ちは、コンテキストの終了では解除されないため、期限切れにする
				_ = http.NewResponseController(w).SetReadDeadline(time.Unix(1, 0))
			}
		})
		defer func() {
			// ハンドラの終了後にwを操作しないよう、通知の完了を待つ
			if !stop() {
				<-notified
			}
		}()

		r = r.WithContext(ctx)
		if !webSocket {
			r.Body = &drainBody{ReadCloser: r.Body, ctx: d.ctx}
		}
		next.ServeHTTP(w, r)
	})
}

// 処理中の全てのリクエストに、終了とその理由（cause）を通知する
func (d *Drainer) Notify(cause error) {
	d.cancel(cause)
}

// 処理中のリクエストが全て終わるか、ctxの期限が切れるまで待つ（http.Server.Shutdownの後に呼ぶこと）
func (d *Drainer) Wait(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		d.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// 終了の通知を、読み込みエラーとしてハンドラに伝えるためのリクエストボディ
type drainBody struct {
	io.ReadCloser
	ctx context.Context
}

// 終了の通知後に読み込みが失敗した場合は、通知された理由をエラーとして返す
func (b *drainBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if err != nil && !errors.Is(err, io.EOF) && b.ctx.Err() != nil {
		return n, context.Cause(b.ctx)
	}
	return n, err
}

// WebSocketへの切り替えを要求するリクエストかどうかを判定する
func isWebSocket(r *http.Request) bool {
	upgrade := strings.ToLower(strings.Join(r.Header.Values("Upgrade"), ","))
	return strings.Contains(upgrade, "websocket")
}
