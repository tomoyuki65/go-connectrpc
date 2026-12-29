//go:build integration

package text_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-connectrpc/tests/integration/testutil"
)

func TestAPITextService_EchoText(t *testing.T) {
	t.Parallel()

	url := testutil.NewServer(t) + "/api/v1/text"

	status, body := testutil.DoRequest(t, http.MethodPost, url, `{"text":"Hello"}`)
	require.Equal(t, http.StatusOK, status, "body = %s", body)
	assert.JSONEq(t, `{"text":"Hello"}`, string(body))
}
