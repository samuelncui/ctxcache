# ctxcache

A tiny, type-safe, per-context memoization helper for Go. Attach a cache to a context and transparently cache results of functions shaped like `func(context.Context, P) R` (or `func(context.Context, P) (R, error)`). Each context gets its own cache; results are computed once per key and reused on subsequent calls.

- Context-scoped lifecycle: caches live only as long as the context is reachable
- Concurrency-safe: uses `sync.Map` and `sync.Once` to ensure single computation per key
- Zero config: no TTLs, no background goroutines
- Typed keys: cache keys are the pair (wrapper identity, parameter)

## Install

```bash
go get github.com/samuelncui/ctxcache
```

Module: `github.com/samuelncui/ctxcache` ([go.mod](go.mod)).

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/samuelncui/ctxcache"
)

func main() {
    // An expensive function of the form func(context.Context, P) R
    expensive := func(ctx context.Context, id int64) string {
        fmt.Println("computing...") // will print only once per (wrapper,id) in the same context
        time.Sleep(100 * time.Millisecond)
        return fmt.Sprintf("user-%d", id)
    }

    cached := ctxcache.Cached(expensive)

    // Attach a cache to the context
    ctx := ctxcache.WithCache(context.Background())

    fmt.Println(cached(ctx, 42)) // computing... -> user-42
    fmt.Println(cached(ctx, 42)) // (cached)     -> user-42

    // A different context has its own cache
    ctx2 := ctxcache.WithCache(context.Background())
    fmt.Println(cached(ctx2, 42)) // computing... -> user-42
}
```

### With errors

```go
fetch := func(ctx context.Context, id int) (string, error) {
    // ... fetch something, may fail
    return "ok", nil
}

cachedFetch := ctxcache.CachedWithError(fetch)
ctx := ctxcache.WithCache(context.Background())
val, err := cachedFetch(ctx, 7) // subsequent calls with id=7 reuse (val, err)
```

## API

See implementation in [cache.go](cache.go).

- WithCache(ctx context.Context) context.Context
  - Attaches a cache to `ctx`. If one already exists, returns `ctx` unchanged.
- Cached[P comparable, R any](f func(context.Context, P) R) func(context.Context, P) R
  - Wraps `f` with per-context caching.
- CachedWithError[P comparable, R any](f func(context.Context, P) (R, error)) func(context.Context, P) (R, error)
  - Like `Cached`, but preserves `(R, error)` results.

## Keying & Behavior

- Keys are `(wrapper identity, parameter)`:
  - Creating two wrappers with `Cached(f)` yields distinct caches; they do not share entries even if `f` is the same function variable. This mirrors the project tests in [cache_test.go](cache_test.go).
- Parameters must be `comparable`:
  - Use primitives, structs of comparable fields, etc. For non-comparable inputs (slices, maps), derive a comparable key (e.g., hash or string form).
- If the context has no cache attached, the wrapper simply calls `f` and does not cache.
- Concurrency:
  - First caller computes; concurrent callers awaiting the same key observe a single computation via `sync.Once`.
- No eviction/TTL:
  - Entries live with the context; when the context is garbage-collected, the cache is collected too.

## Testing

This repo uses the standard Go test tool with [testify](https://github.com/stretchr/testify). Run:

```bash
go test ./...
```

## License

BSD 2-Clause — see [LICENSE](LICENSE).
