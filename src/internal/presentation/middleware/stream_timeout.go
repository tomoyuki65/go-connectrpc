package middleware

import (
	"context"
	"net/http"
	"time"
)

// 制限時間を過ぎた後に、エラーを返すための余裕
const streamTimeoutWriteGrace = 5 * time.Second

// 指定したストリーミングのみ、開始から終了までの制限時間を上書きする
// timeoutsのキーには、生成コードのプロシージャ名（例: StreamingServiceXxProcedure）を指定
func StreamTimeout(next http.Handler, timeouts map[string]time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		timeout, ok := timeouts[r.URL.Path]
		if !ok {
			next.ServeHTTP(w, r)
			return
		}

		// http.ServerのReadTimeoutとWriteTimeoutを上書き
		deadline := time.Now().Add(timeout)
		rc := http.NewResponseController(w)
		_ = rc.SetReadDeadline(deadline)
		_ = rc.SetWriteDeadline(deadline.Add(streamTimeoutWriteGrace))

		// ハンドラにも期限を伝える（WebSocketにはこちらだけが有効）
		ctx, cancel := context.WithDeadline(r.Context(), deadline)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
