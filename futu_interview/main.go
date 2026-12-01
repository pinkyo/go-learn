package main

func main() {
}

type DataNode struct {
	Key   string
	Value interface{}
	Pre   *DataNode
	Next  *DataNode
}

type LruCache struct {
	Data     map[string]*DataNode
	MaxCount int
	Head     *DataNode
	Tail     *DataNode
}

func NewLruCache(maxCount int) *LruCache {
	if maxCount < 0 {
		maxCount = 0
	}
	return &LruCache{
		Data:     make(map[string]*DataNode),
		MaxCount: maxCount,
	}
}

func (c *LruCache) Put(key string, value interface{}) {
	if c.Data == nil {
		c.Data = make(map[string]*DataNode)
	}

	node, ok := c.Data[key]
	if ok {
		node.Value = value
		c.detach(node)
	} else {
		node = &DataNode{Key: key, Value: value}
		c.Data[key] = node
	}
	c.attachToHead(node)

	for c.Tail != nil && len(c.Data) > c.MaxCount {
		c.evictOldest()
	}
}

func (c *LruCache) Get(key string) (interface{}, bool) {
	node, ok := c.Data[key]
	if !ok {
		return nil, false
	}
	c.detach(node)
	c.attachToHead(node)
	return node.Value, true
}

func (c *LruCache) Delete(key string) bool {
	node, ok := c.Data[key]
	if !ok {
		return false
	}
	c.detach(node)
	delete(c.Data, key)
	return true
}

func (c *LruCache) Len() int {
	return len(c.Data)
}

func (c *LruCache) Clear() {
	c.Data = make(map[string]*DataNode)
	c.Head = nil
	c.Tail = nil
}

func (c *LruCache) detach(node *DataNode) {
	if node.Pre != nil {
		node.Pre.Next = node.Next
	} else {
		c.Head = node.Next
	}
	if node.Next != nil {
		node.Next.Pre = node.Pre
	} else {
		c.Tail = node.Pre
	}
	node.Pre, node.Next = nil, nil
}

func (c *LruCache) attachToHead(node *DataNode) {
	node.Pre = nil
	node.Next = c.Head
	if c.Head != nil {
		c.Head.Pre = node
	} else {
		c.Tail = node
	}
	c.Head = node
}

func (c *LruCache) evictOldest() {
	node := c.Tail
	if node == nil {
		return
	}
	c.detach(node)
	delete(c.Data, node.Key)
}
