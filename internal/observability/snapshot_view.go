package observability

import "sync"

type ViewStore struct {
	mu       sync.RWMutex
	spans    map[string]map[string]string
	counters map[string][]int64
}

func NewViewStore() *ViewStore {
	return &ViewStore{spans: map[string]map[string]string{}, counters: map[string][]int64{}}
}

func (s *ViewStore) PutSpan(id string, attrs map[string]string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.spans[id] = copyAttrs(attrs)
}

func (s *ViewStore) PutCounter(name string, samples []int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counters[name] = append([]int64(nil), samples...)
}

func (s *ViewStore) SpanSnapshot() map[string]map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]map[string]string, len(s.spans))
	for id, attrs := range s.spans {
		out[id] = copyAttrs(attrs)
	}
	return out
}

func (s *ViewStore) CounterSnapshot() map[string][]int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string][]int64, len(s.counters))
	for name, samples := range s.counters {
		out[name] = append([]int64(nil), samples...)
	}
	return out
}

func copyAttrs(attrs map[string]string) map[string]string {
	out := make(map[string]string, len(attrs))
	for key, value := range attrs {
		out[key] = value
	}
	return out
}
