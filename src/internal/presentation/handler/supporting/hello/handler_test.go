//go:build unit

package hello_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"go-connectrpc/internal/di"
	handler "go-connectrpc/internal/presentation/handler/supporting/hello"
	"go-connectrpc/internal/presentation/router"
	mockhello "go-connectrpc/internal/supporting/hello/mock"
)

func TestHandler_SayHello(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		message    string
		err        error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "ユースケースの戻り値をレスポンスとして返す",
			message:    "mock message",
			wantStatus: http.StatusOK,
			wantBody:   `{"message":"mock message"}`,
		},
		{
			name:       "ユースケースがエラーの場合は500を返す",
			err:        errors.New("usecase error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// ユースケースのモック設定
			mockUsecase := mockhello.NewMockUsecase(gomock.NewController(t))
			mockUsecase.EXPECT().SayHello(gomock.Any()).Return(tt.message, tt.err).Times(1)

			// 本番と同じルーターに、テスト対象のハンドラーだけを設定
			r, err := router.NewRouter(&di.Container{
				HelloHandler: handler.NewHandler(mockUsecase),
			})
			require.NoError(t, err)

			// HTTPリクエストの実行
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/hello.v1.HelloService/SayHello?encoding=json&message=%7B%7D", nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code, "body = %s", rec.Body)
			if tt.err != nil {
				return
			}

			assert.JSONEq(t, tt.wantBody, rec.Body.String())
		})
	}
}
