package repository

import "sync"

type Catalog struct {
	mu          sync.RWMutex
	executions  map[string]map[string]string
	definitions map[string][]string
}

func NewCatalog() *Catalog {
	return &Catalog{executions: map[string]map[string]string{}, definitions: map[string][]string{}}
}

func (c *Catalog) PutExecution(id string, values map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.executions[id] = cloneStringMap(values)
}

func (c *Catalog) PutDefinition(id string, steps []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.definitions[id] = append([]string(nil), steps...)
}

func (c *Catalog) ExecutionSnapshot() map[string]map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]map[string]string, len(c.executions))
	for id, values := range c.executions {
		out[id] = cloneStringMap(values)
	}
	return out
}

func (c *Catalog) DefinitionSnapshot() map[string][]string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string][]string, len(c.definitions))
	for id, steps := range c.definitions {
		out[id] = append([]string(nil), steps...)
	}
	return out
}

func cloneStringMap(values map[string]string) map[string]string {
	out := make(map[string]string, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}
