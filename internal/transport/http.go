package transport

import (
	"context"
	"encoding/json"
	"example.com/saga-coordinator/internal/definition_validator"
	"example.com/saga-coordinator/internal/domain"
	"example.com/saga-coordinator/internal/orchestrator"
	"example.com/saga-coordinator/internal/repository"
	"net/http"
	"strings"
	"time"
)

type Server struct {
	Service *orchestrator.Service
	Store   *repository.Store
	Started time.Time
}

func New(s *orchestrator.Service, st *repository.Store) *Server {
	return &Server{Service: s, Store: st, Started: time.Now()}
}
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.health)
	mux.HandleFunc("/readyz", s.health)
	mux.HandleFunc("/api/v1/definitions", s.definitions)
	mux.HandleFunc("/api/v1/definitions/", s.definition)
	mux.HandleFunc("/api/v1/executions", s.executions)
	mux.HandleFunc("/api/v1/executions/", s.execution)
	mux.HandleFunc("/metrics", s.metrics)
	return logging(mux)
}
func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string]any{"status": "ok", "uptime": time.Since(s.Started).String()})
}
func (s *Server) definitions(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		write(w, 200, s.Store.ListDefinitions())
		return
	}
	if r.Method != "POST" {
		writeErr(w, 405, "method_not_allowed")
		return
	}
	var d domain.Definition
	if json.NewDecoder(r.Body).Decode(&d) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	if d.ID == "" {
		d.ID = "def-" + time.Now().Format("20060102150405.000000000")
	}
	d.CreatedAt = time.Now()
	d.UpdatedAt = d.CreatedAt
	definition_validator.Normalize(&d)
	s.Store.PutDefinition(d)
	write(w, 201, d)
}
func (s *Server) definition(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 5 {
		writeErr(w, 404, "not_found")
		return
	}
	id := parts[3]
	action := parts[4]
	switch action {
	case "validate":
		res, e := s.Service.Validate(id)
		if e != nil {
			writeErr(w, 404, e.Error())
			return
		}
		write(w, 200, res)
	case "publish":
		if e := s.Service.Publish(id); e != nil {
			writeErr(w, 409, e.Error())
			return
		}
		write(w, 200, map[string]string{"status": "published"})
	default:
		writeErr(w, 404, "not_found")
	}
}
func (s *Server) executions(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		write(w, 200, s.Store.ListExecutions())
		return
	}
	if r.Method != "POST" {
		writeErr(w, 405, "method_not_allowed")
		return
	}
	var req struct {
		DefinitionID   string `json:"definition_id"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		writeErr(w, 400, "invalid_json")
		return
	}
	e, err := s.Service.Start(context.Background(), req.DefinitionID, req.IdempotencyKey)
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	write(w, 201, e)
}
func (s *Server) execution(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 4 {
		writeErr(w, 404, "not_found")
		return
	}
	id := parts[3]
	if len(parts) == 4 && r.Method == "GET" {
		e, ok := s.Store.GetExecution(id)
		if !ok {
			writeErr(w, 404, "not_found")
			return
		}
		write(w, 200, e)
		return
	}
	if len(parts) < 5 {
		writeErr(w, 404, "not_found")
		return
	}
	var err error
	switch parts[4] {
	case "pause":
		err = s.Service.Pause(id)
	case "resume":
		err = s.Service.Resume(context.Background(), id)
	case "compensate":
		err = s.Service.Compensate(context.Background(), id)
	case "timeline":
		e, ok := s.Store.GetExecution(id)
		if !ok {
			writeErr(w, 404, "not_found")
			return
		}
		write(w, 200, e.Timeline)
		return
	default:
		writeErr(w, 404, "not_found")
		return
	}
	if err != nil {
		writeErr(w, 409, err.Error())
		return
	}
	write(w, 200, map[string]string{"status": "ok"})
}
func (s *Server) metrics(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(200)
	w.Write([]byte("saga_definitions " + itoa(len(s.Store.ListDefinitions())) + "\nsaga_executions " + itoa(len(s.Store.ListExecutions())) + "\n"))
}
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	b := []byte{}
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", time.Now().Format("20060102150405.000000"))
		next.ServeHTTP(w, r)
	})
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]any{"error": map[string]string{"code": "saga_error", "message": msg}})
}
