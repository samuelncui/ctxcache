package ctxcache

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
)

var (
	_ = testComparable[cachedKey[int, map[int]int]]()
)

func testComparable[T comparable]() T { return *new(T) }

func TestCached(t *testing.T) {
	var counter int64
	f := func(ctx context.Context, p int64) int64 {
		c := atomic.AddInt64(&counter, 1)
		return p + c
	}

	cached1 := Cached(f)
	cached2 := Cached(f)
	t.Logf("cache1= %x, cache2= %x", &cached1, &cached2)

	ctx1 := WithCache(context.Background())
	c1r1 := cached1(ctx1, 1)
	c1r2 := cached1(ctx1, 1)
	assert.Equal(t, c1r1, c1r2)
	c1r1f2 := cached2(ctx1, 1)
	c1r2f2 := cached2(ctx1, 1)
	assert.Equal(t, c1r1f2, c1r2f2)
	assert.NotEqual(t, c1r1, c1r1f2)

	ctx2 := WithCache(context.Background())
	c2r1 := cached1(ctx2, 1)
	c2r2 := cached1(ctx2, 1)
	assert.Equal(t, c2r1, c2r2)
	assert.NotEqual(t, c1r1, c2r1)
}
