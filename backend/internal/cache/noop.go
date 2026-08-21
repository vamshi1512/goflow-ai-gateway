package cache

// NewNoOpCache creates a Cache that does nothing.
// Used when Redis is unavailable for graceful degradation.
func NewNoOpCache() *Cache {
	return &Cache{client: nil}
}

// isAvailable checks if the cache has a valid Redis client.
func (c *Cache) isAvailable() bool {
	return c != nil && c.client != nil
}
