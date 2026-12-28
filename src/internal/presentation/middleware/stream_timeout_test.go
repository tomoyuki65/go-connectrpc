//go:build unit

package middleware_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	textv1 "go-connectrpc/gen/text/v1"
	"go-connectrpc/internal/presentation/middleware"
)

func TestStreamTimeout(t *testing.T) {
	t.Parallel()

	t.Run("指定したRPCは、サーバー全体の制限時間を過ぎても続けられる", func(t *testing.T) {
		t.Parallel()

		serverTimeout := 200 * time.Millisecond
		stream := startStream(t, serverTimeout, func(next http.Handler) http.Handler {
			return middleware.StreamTimeout(next, map[string]time.Duration{streamSpec.Procedure: time.Minute})
		})
		time.Sleep(2 * serverTimeout)

		require.NoError(t, stream.Send(&textv1.EchoTextRequest{}))
		require.NoError(t, stream.CloseSend())
		require.NoError(t, stream.Receive(&textv1.EchoTextResponse{}))
	})
}
