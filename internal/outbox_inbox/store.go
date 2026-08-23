package outbox_inbox

import (
	"sync"
	"time"
)

type Message struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	AggregateID string         `json:"aggregate_id"`
	Payload     map[string]any `json:"payload"`
	CreatedAt   time.Time      `json:"created_at"`
	Delivered   bool           `json:"delivered"`
}
type Store struct {
	mu   sync.Mutex
	out  []Message
	seen map[string]time.Time
}

func New() *Store                  { return &Store{seen: map[string]time.Time{}} }
func (s *Store) Enqueue(m Message) { s.mu.Lock(); defer s.mu.Unlock(); s.out = append(s.out, m) }
func (s *Store) Pending() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Message{}
	for _, m := range s.out {
		if !m.Delivered {
			out = append(out, m)
		}
	}
	return out
}
func (s *Store) MarkDelivered(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.out {
		if s.out[i].ID == id {
			s.out[i].Delivered = true
		}
	}
}
func (s *Store) Seen(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.seen[id]
	if !ok {
		s.seen[id] = time.Now()
	}
	return ok
}
func (s *Store) Size() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.out) }
