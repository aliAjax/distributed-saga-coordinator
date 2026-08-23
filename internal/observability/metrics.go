package observability

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	started    time.Time
	executions atomic.Int64
	successes  atomic.Int64
	failures   atomic.Int64
	retries    atomic.Int64
	callbacks  atomic.Int64
	mu         sync.Mutex
	latencies  []time.Duration
}

func New() *Metrics           { return &Metrics{started: time.Now()} }
func (m *Metrics) Execution() { m.executions.Add(1) }
func (m *Metrics) Success()   { m.successes.Add(1) }
func (m *Metrics) Failure()   { m.failures.Add(1) }
func (m *Metrics) Retry()     { m.retries.Add(1) }
func (m *Metrics) Callback()  { m.callbacks.Add(1) }
func (m *Metrics) Observe(d time.Duration) {
	m.mu.Lock()
	m.latencies = append(m.latencies, d)
	m.mu.Unlock()
}
func (m *Metrics) Snapshot() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	return map[string]any{"executions": m.executions.Load(), "successes": m.successes.Load(), "failures": m.failures.Load(), "retries": m.retries.Load(), "callbacks": m.callbacks.Load(), "latencies": len(m.latencies), "uptime": time.Since(m.started).String()}
}
func (m *Metrics) Prometheus() string {
	s := m.Snapshot()
	return fmt.Sprintf("saga_executions_total %d\nsaga_success_total %d\nsaga_failures_total %d\nsaga_retries_total %d\n", s["executions"], s["successes"], s["failures"], s["retries"])
}
