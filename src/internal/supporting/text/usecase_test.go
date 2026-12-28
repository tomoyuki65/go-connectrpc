//go:build unit

package text_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-connectrpc/internal/supporting/text"
)

func TestUsecase_EchoText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
	}{
		{name: "英数字の文字列をそのまま返す", text: "Hello 123"},
		{name: "マルチバイト文字をそのまま返す", text: "こんにちは🍣"},
		{name: "前後の空白や改行を加工せずに返す", text: "  line1\nline2\t "},
		{name: "空文字をそのまま返す", text: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			u := text.NewUsecase()

			got, err := u.EchoText(t.Context(), tt.text)
			require.NoError(t, err)
			assert.Equal(t, tt.text, got)
		})
	}
}
