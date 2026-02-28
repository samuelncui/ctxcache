package ctxcache

import (
	"context"
	"sync"
)

type cacheKeyType struct{}

var cacheKey cacheKeyType

type cache struct {
	m sync.Map
}

// WithCache attaches a cache to the context.
// If the context already has a cache, it returns the context as is.
func WithCache(ctx context.Context) context.Context {
	v := ctx.Value(cacheKey)
	if vv, ok := v.(*cache); ok && vv != nil {
		return ctx
	}

	return context.WithValue(ctx, cacheKey, &cache{})
}

func getCache(ctx context.Context) (*cache, bool) {
	c, ok := ctx.Value(cacheKey).(*cache)
	return c, ok
}

type cachedKey[P comparable, R any] struct {
	f *func(context.Context, P) R
	p P
}

type cachedValue[R any] struct {
	r R
	o sync.Once
}

// Cached caches the result of `f(ctx, p)`.
// Under the same context, if the same p is passed, the cached result is returned.
// You must ensure the context is attached with cache by `WithCache`.
func Cached[P comparable, R any](f func(context.Context, P) R) func(context.Context, P) R {
	return func(ctx context.Context, p P) R {
		c, ok := getCache(ctx)
		if !ok {
			return f(ctx, p)
		}

		key := cachedKey[P, R]{f: &f, p: p}
		v, ok := c.m.Load(key)
		if !ok {
			v, _ = c.m.LoadOrStore(key, &cachedValue[R]{})
		}

		cv, ok := v.(*cachedValue[R])
		if !ok {
			return f(ctx, p)
		}

		cv.o.Do(func() {
			cv.r = f(ctx, p)
		})

		return cv.r
	}
}

type valueWithError[R any] struct {
	r R
	e error
}

// CachedWithError caches the result of `f(ctx, p)`.
// Under the same context, if the same p is passed, the cached result is returned.
// You must ensure the context is attached with cache by `WithCache`.
func CachedWithError[P comparable, R any](f func(context.Context, P) (R, error)) func(context.Context, P) (R, error) {
	cached := Cached(func(ctx context.Context, p P) valueWithError[R] {
		r, e := f(ctx, p)
		return valueWithError[R]{r: r, e: e}
	})

	return func(ctx context.Context, p P) (R, error) {
		cv := cached(ctx, p)
		return cv.r, cv.e
	}
}
