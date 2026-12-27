package humanize

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLogNormal_sample(t *testing.T) {
	d := LogNormal{Mu: 0, Sigma: 0.5, Min: 100 * time.Millisecond, Max: 10 * time.Second}

	assert.Equal(t, time.Second, d.sample(0))

	assert.Less(t, d.sample(-1), d.sample(0))
	assert.Less(t, d.sample(0), d.sample(1))
}

func TestLogNormal_clamp(t *testing.T) {
	d := LogNormal{Mu: 0, Sigma: 1, Min: 500 * time.Millisecond, Max: 2 * time.Second}

	assert.Equal(t, d.Min, d.sample(-100))
	assert.Equal(t, d.Max, d.sample(100))
}

func TestLogNormal_noMax(t *testing.T) {
	d := LogNormal{Mu: 0, Sigma: 1, Min: 0, Max: 0}
	assert.Greater(t, d.sample(3), 15*time.Second)
}

func TestDefaultTiming(t *testing.T) {
	for _, action := range []Action{AfterClick, AfterNavigate, BetweenScroll, BeforeClick, Reading, ClickHold, PointerSettle} {
		dist, ok := defaultTiming[action]
		assert.True(t, ok, "缺少动作 %s 的时延分布", action)
		assert.Greater(t, dist.Max, dist.Min, "%s: Max 应大于 Min", action)

		mid := dist.sample(0)
		assert.GreaterOrEqual(t, mid, dist.Min, "%s: 中位样本不应小于 Min", action)
		assert.LessOrEqual(t, mid, dist.Max, "%s: 中位样本不应大于 Max", action)
	}
}

func TestDelay_RespectsContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	Delay(ctx, AfterNavigate)
	assert.Less(t, time.Since(start), 100*time.Millisecond, "已取消的 ctx 应让 Delay 立即返回")
}

func TestDelay_UnknownActionFallback(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.NotPanics(t, func() {
		Delay(ctx, Action("nonexistent"))
	})
}

func TestPointerSettle_HasSufficientFloor(t *testing.T) {
	dist := defaultTiming[PointerSettle]

	assert.GreaterOrEqual(t, dist.Min, 200*time.Millisecond,
		"PointerSettle 的下限不应低于 200ms")

	assert.GreaterOrEqual(t, dist.sample(-5), 200*time.Millisecond,
		"极端偏小的采样也应被 clamp 到 200ms 以上")
}
