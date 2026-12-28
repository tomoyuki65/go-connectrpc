//go:build unit

package hello_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-connectrpc/internal/supporting/hello"
)

func TestUsecase_SayHello(t *testing.T) {
	t.Parallel()

	u := hello.NewUsecase()

	got, err := u.SayHello(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "Hello World !!", got)
}
