package pokecache

type Cache struct {
	entries map[string][]byte
}

func NewCache() Cache {
	return Cache{
		entries: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.entries[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	entry, ok := c.entries[key]

	return entry, ok
}
