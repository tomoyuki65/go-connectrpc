//go:build unit

package text_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"go-connectrpc/internal/di"
	handler "go-connectrpc/internal/presentation/handler/supporting/api/text"
	"go-connectrpc/internal/presentation/router"
	mocktext "go-connectrpc/internal/supporting/text/mock"
)

// postEchoText は、本番と同じルーターにテスト対象のハンドラーだけを設定し、HTTPリクエストを実行する
func postEchoText(t *testing.T, mockUsecase *mocktext.MockUsecase, body string) *httptest.ResponseRecorder {
	t.Helper()

	r, err := router.NewRouter(&di.Container{
		APITextHandler: handler.NewHandler(mockUsecase),
	})
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/text", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	return rec
}

func TestHandler_EchoText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		// ユースケースに渡される想定の値
		wantInput string
	}{
		{name: "1文字は許可する", body: `{"text":"a"}`, wantInput: "a"},
		{name: "上限の10文字は許可する", body: `{"text":"1234567890"}`, wantInput: "1234567890"},
		{name: "マルチバイト文字はバイト数ではなく文字数で数える", body: `{"text":"あいうえおかきくけこ"}`, wantInput: "あいうえおかきくけこ"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 入力値と区別できるように、モックは別の値を返す
			mockUsecase := mocktext.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().EchoText(gomock.Any(), tt.wantInput).Return("mock text", nil).Times(1)

			rec := postEchoText(t, mockUsecase, tt.body)

			require.Equal(t, http.StatusOK, rec.Code, "body = %s", rec.Body)
			assert.JSONEq(t, `{"text":"mock text"}`, rec.Body.String())
		})
	}
}

func TestHandler_EchoText_ValidationError(t *testing.T) {
	t.Parallel()

	const (
		requiredMessage = "validation error: text: value is required"
		maxLenMessage   = "validation error: text: must be at most 10 characters"
	)

	tests := []struct {
		name        string
		body        string
		wantMessage string
	}{
		{name: "textが未指定", body: `{}`, wantMessage: requiredMessage},
		{name: "textがnull", body: `{"text":null}`, wantMessage: requiredMessage},
		{name: "textが空文字", body: `{"text":""}`, wantMessage: requiredMessage},
		{name: "textが11文字", body: `{"text":"12345678901"}`, wantMessage: maxLenMessage},
		{name: "textがマルチバイト文字で11文字", body: `{"text":"あいうえおかきくけこさ"}`, wantMessage: maxLenMessage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// バリデーションエラーの場合、ユースケースは呼ばれない
			mockUsecase := mocktext.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().EchoText(gomock.Any(), gomock.Any()).Times(0)

			rec := postEchoText(t, mockUsecase, tt.body)

			require.Equal(t, http.StatusBadRequest, rec.Code, "body = %s", rec.Body)

			var got struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got), "body = %s", rec.Body)
			// RESTのエラーコードはgRPCの数値（3 = INVALID_ARGUMENT）
			assert.Equal(t, 3, got.Code)
			assert.Equal(t, tt.wantMessage, got.Message)
		})
	}
}

func TestHandler_EchoText_UsecaseError(t *testing.T) {
	t.Parallel()

	mockUsecase := mocktext.NewMockUsecase(gomock.NewController(t))
	mockUsecase.EXPECT().EchoText(gomock.Any(), "abc").Return("", errors.New("usecase error")).Times(1)

	rec := postEchoText(t, mockUsecase, `{"text":"abc"}`)

	assert.Equal(t, http.StatusInternalServerError, rec.Code, "body = %s", rec.Body)
}
