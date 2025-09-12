package cache

import "errors"

var (
	ErrRedisNotInitialized = errors.New("Redis client not initialized")
)
