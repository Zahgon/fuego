package cache

import (
	"net/http"
)

type Storage interface {
	Get(key string) (string, bool)
	Set(key, value string)
}

type Config struct {
	Storage Storage
	Key     func(r *http.Request) string // Key returns the cache key for the request
}

// Cache the response of GET requests for a given duration.
// By default, it will use an in-memory cache with a duration of 3 seconds, with a maximum of 1000 entries.
// You can provide your own storage implementation by passing a Config struct to the middleware.
// You can also provide your own key function to generate the cache key for a given request.
// Headers can be used to invalidate the cache:
//   - Cache-Control: no-cache will bypass the cache
//   - Cache-Control: no-store might use the cache but will not store the response in the cache
func New(config ...Config) func(http.Handler) http.Handler { _ = "STUB: not implemented"; return nil }
