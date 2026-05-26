package cache

import (
	"time"

	"github.com/hashicorp/golang-lru/v2/expirable"
)

type TTLCache struct {
	cache *expirable.LRU[string, string]
}

var _ Storage = (*TTLCache)(nil)

func NewInMemoryCache(duration time.Duration, maxObjects int) *TTLCache {
	_ = "STUB: not implemented"
	return nil
}

func (t *TTLCache) Get(key string) (string, bool) { _ = "STUB: not implemented"; return "", false }

func (t *TTLCache) Set(key, value string) { _ = "STUB: not implemented"; return }
