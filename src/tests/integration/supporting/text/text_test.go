//go:build integration

package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	textv1 "go-connectrpc/gen/text/v1"
	"go-connectrpc/gen/text/v1/textv1connect"
	"go-connectrpc/tests/integration/testutil"
)

func TestTextService_EchoText(t *testing.T) {
	t.Parallel()

	serverURL := testutil.NewServer(t)

	for _, p := range testutil.RPCProtocols {
		t.Run(p.Name, func(t *testing.T) {
			t.Parallel()

			client := textv1connect.NewTextServiceClient(testutil.NewRPCClient(t, serverURL, p.Options...))

			res, err := client.EchoText(t.Context(), &textv1.EchoTextRequest{Text: "Hello"})
			require.NoError(t, err)
			assert.Equal(t, "Hello", res.GetText())
		})
	}
}
