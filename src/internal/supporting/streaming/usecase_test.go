//go:build unit

package streaming_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go-connectrpc/internal/supporting/streaming"
)

func TestUsecase_CountDown(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		start int32
		want  []int32
	}{
		{name: "開始値から0まで順番に返す", start: 3, want: []int32{3, 2, 1, 0}},
		{name: "開始値が0の場合は0だけを返す", start: 0, want: []int32{0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// synctestの中では仮想の時計が使われるため、実際には待たずに間隔を確認できる
			synctest.Test(t, func(t *testing.T) {
				begin := time.Now()

				var got []int32
				for value, err := range streaming.NewUsecase().CountDown(t.Context(), tt.start) {
					require.NoError(t, err)
					// 最初は待たずに、以降は1秒ごとに返る
					assert.Equal(t, time.Duration(len(got))*time.Second, time.Since(begin))
					got = append(got, value)
				}
				assert.Equal(t, tt.want, got)
				// 0を返した後は、待たずに終了する
				assert.Equal(t, time.Duration(tt.start)*time.Second, time.Since(begin))
			})
		})
	}
}

// 待機中にキャンセルされた場合に、残りを待たずに終了することを確認する
func TestUsecase_CountDown_Cancel(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		begin := time.Now()
		// 2件目を返した後、3件目を待っている間にキャンセルする
		time.AfterFunc(1500*time.Millisecond, cancel)

		var got []int32
		var gotErr error
		for value, err := range streaming.NewUsecase().CountDown(ctx, 10) {
			if err != nil {
				gotErr = err
				continue
			}
			got = append(got, value)
		}
		require.ErrorIs(t, gotErr, context.Canceled)
		assert.Equal(t, []int32{10, 9}, got)
		assert.Equal(t, 1500*time.Millisecond, time.Since(begin))
	})
}

// 呼び出し側が途中でやめた場合に、次の数値を待たずに終了することを確認する
func TestUsecase_CountDown_Break(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		begin := time.Now()
		for range streaming.NewUsecase().CountDown(t.Context(), 10) {
			break
		}
		assert.Zero(t, time.Since(begin))
	})
}

func TestUsecase_SummarizeNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		numbers []int32
		want    streaming.Summary
	}{
		{name: "複数件を集計する", numbers: []int32{10, 20, 30}, want: streaming.Summary{Count: 3, Sum: 60, Average: 20}},
		{name: "平均が小数になる", numbers: []int32{1, 2}, want: streaming.Summary{Count: 2, Sum: 3, Average: 1.5}},
		{name: "0も件数に含める", numbers: []int32{0, 10}, want: streaming.Summary{Count: 2, Sum: 10, Average: 5}},
		{name: "0件の場合は全て0を返す", numbers: nil, want: streaming.Summary{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			numbers := func(yield func(int32, error) bool) {
				for _, n := range tt.numbers {
					if !yield(n, nil) {
						return
					}
				}
			}

			got, err := streaming.NewUsecase().SummarizeNumbers(t.Context(), numbers)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUsecase_SummarizeNumbers_Error(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("receive error")
	numbers := func(yield func(int32, error) bool) {
		if !yield(10, nil) {
			return
		}
		if !yield(0, wantErr) {
			return
		}
		t.Error("エラー後も取り出しが続いている")
	}

	got, err := streaming.NewUsecase().SummarizeNumbers(t.Context(), numbers)
	require.ErrorIs(t, err, wantErr)
	assert.Equal(t, streaming.Summary{}, got)
}

func TestUsecase_AccumulateNumbers(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		numbers []int32
		want    []streaming.Summary
	}{
		{
			name:    "1件ごとにその時点の集計結果を返す",
			numbers: []int32{10, 20, 60},
			want: []streaming.Summary{
				{Count: 1, Sum: 10, Average: 10},
				{Count: 2, Sum: 30, Average: 15},
				{Count: 3, Sum: 90, Average: 30},
			},
		},
		{
			name:    "0も件数に含める",
			numbers: []int32{0, 1},
			want: []streaming.Summary{
				{Count: 1, Sum: 0, Average: 0},
				{Count: 2, Sum: 1, Average: 0.5},
			},
		},
		{name: "0件の場合は何も返さない", numbers: nil, want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// 取り出した件数を数え、まとめて読み込まずに1件ずつ処理していることを確認する
			taken := 0
			numbers := func(yield func(int32, error) bool) {
				for _, n := range tt.numbers {
					taken++
					if !yield(n, nil) {
						return
					}
				}
			}

			var got []streaming.Summary
			for summary, err := range streaming.NewUsecase().AccumulateNumbers(t.Context(), numbers) {
				require.NoError(t, err)
				got = append(got, summary)
				assert.Equal(t, len(got), taken)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUsecase_AccumulateNumbers_Error(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("receive error")
	numbers := func(yield func(int32, error) bool) {
		if !yield(10, nil) {
			return
		}
		if !yield(0, wantErr) {
			return
		}
		t.Error("エラー後も取り出しが続いている")
	}

	var got []streaming.Summary
	var gotErr error
	for summary, err := range streaming.NewUsecase().AccumulateNumbers(t.Context(), numbers) {
		if err != nil {
			gotErr = err
			continue
		}
		got = append(got, summary)
	}
	require.ErrorIs(t, gotErr, wantErr)
	assert.Equal(t, []streaming.Summary{{Count: 1, Sum: 10, Average: 10}}, got)
}

// 呼び出し側が途中でやめた場合に、残りの数値を取り出さないことを確認する
func TestUsecase_AccumulateNumbers_Break(t *testing.T) {
	t.Parallel()

	numbers := func(yield func(int32, error) bool) {
		if yield(10, nil) {
			t.Error("中断後も取り出しが続いている")
		}
	}

	for range streaming.NewUsecase().AccumulateNumbers(t.Context(), numbers) {
		break
	}
}
