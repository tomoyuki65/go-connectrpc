package streaming

import (
	"context"
	"iter"
	"time"
)

// countDownInterval は、カウントダウンで次の数値を渡すまでの間隔
const countDownInterval = time.Second

// Summary は、数値の集計結果
type Summary struct {
	Count   int64
	Sum     int64
	Average float64
}

type Usecase interface {
	// CountDown は、startから0まで、1秒ごとに1ずつ減らした数値を渡すイテレーターを返す
	// 途中でctxがキャンセルされた場合は、そのエラーを渡して終了する
	CountDown(ctx context.Context, start int32) iter.Seq2[int32, error]

	// SummarizeNumbers は、numbersを1件ずつ取り出して集計する
	// 取り出し中にエラーが発生した場合は、集計を中断してそのエラーを返す
	SummarizeNumbers(ctx context.Context, numbers iter.Seq2[int32, error]) (Summary, error)

	// AccumulateNumbers は、numbersを1件取り出すごとに、その時点の集計結果を返すイテレーターを返す
	// 取り出し中にエラーが発生した場合は、そのエラーを渡して終了する
	AccumulateNumbers(ctx context.Context, numbers iter.Seq2[int32, error]) iter.Seq2[Summary, error]
}

type usecase struct{}

func NewUsecase() Usecase {
	return &usecase{}
}

func (u *usecase) CountDown(ctx context.Context, start int32) iter.Seq2[int32, error] {
	return func(yield func(int32, error) bool) {
		ticker := time.NewTicker(countDownInterval)
		defer ticker.Stop()

		// 最初の数値は待たずに渡す
		for value := start; value >= 0; value-- {
			if !yield(value, nil) {
				return
			}
			// 0を渡したら、次を待たずに終了する
			if value == 0 {
				return
			}

			// クライアントの切断やサーバーの終了の場合は、残りを待たずに終了する
			select {
			case <-ctx.Done():
				yield(0, context.Cause(ctx))
				return
			case <-ticker.C:
			}
		}
	}
}

func (u *usecase) SummarizeNumbers(ctx context.Context, numbers iter.Seq2[int32, error]) (Summary, error) {
	var summary Summary

	// 全件をメモリに溜めず、件数と合計だけを更新する
	for number, err := range numbers {
		if err != nil {
			return Summary{}, err
		}
		summary.Count++
		summary.Sum += int64(number)
	}

	// 0件の場合は0除算になるため、平均は0のままにする
	if summary.Count > 0 {
		summary.Average = float64(summary.Sum) / float64(summary.Count)
	}

	return summary, nil
}

func (u *usecase) AccumulateNumbers(ctx context.Context, numbers iter.Seq2[int32, error]) iter.Seq2[Summary, error] {
	return func(yield func(Summary, error) bool) {
		// 呼び出しごとに保持するため、他のストリームの集計とは混ざらない
		var summary Summary

		for number, err := range numbers {
			if err != nil {
				yield(Summary{}, err)
				return
			}
			summary.Count++
			summary.Sum += int64(number)
			summary.Average = float64(summary.Sum) / float64(summary.Count)

			// 次の数値を取り出す前に、その時点の集計結果を渡す
			if !yield(summary, nil) {
				return
			}
		}
	}
}
