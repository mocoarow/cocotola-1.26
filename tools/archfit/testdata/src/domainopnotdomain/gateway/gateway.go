package gateway

type cache struct{ n int }

func (c *cache) Put(n int) { c.n = n }

func useCache(c *cache) {
	c.Put(1)
}
