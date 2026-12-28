//go:build unit

package middleware_test

import (
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	textv1 "go-connectrpc/gen/text/v1"
	"go-connectrpc/internal/presentation/middleware"
)

func TestDrainer(t *testing.T) {
	t.Parallel()

	t.Run("受信待ちのストリームに終了を通知し、終わるまで待つ", func(t *testing.T) {
		t.Parallel()

		drainer := middleware.NewDrainer()
		stream := startStream(t, 0, drainer.Wrap)

		drainer.Notify(connect.NewError(connect.CodeUnavailable, "shutting down"))

		err := stream.Receive(&textv1.EchoTextResponse{})
		assert.Equal(t, connect.CodeUnavailable, connect.CodeOf(err), "error: %v", err)
		require.NoError(t, drainer.Wait(t.Context()))
	})
}
