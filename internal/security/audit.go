package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"time"
)

type Record struct {
	ID       string    `json:"id"`
	Actor    string    `json:"actor"`
	Action   string    `json:"action"`
	Resource string    `json:"resource"`
	At       time.Time `json:"at"`
	Digest   string    `json:"digest"`
}
type Audit struct {
	mu      sync.Mutex
	key     []byte
	records []Record
}

func New(key string) *Audit { return &Audit{key: []byte(key)} }
func (a *Audit) Append(actor, action, res string) Record {
	a.mu.Lock()
	defer a.mu.Unlock()
	r := Record{ID: time.Now().UTC().Format("20060102150405.000000000"), Actor: actor, Action: action, Resource: res, At: time.Now().UTC()}
	b, _ := json.Marshal(r)
	h := hmac.New(sha256.New, a.key)
	h.Write(b)
	r.Digest = hex.EncodeToString(h.Sum(nil))
	a.records = append(a.records, r)
	return r
}
func (a *Audit) List() []Record {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]Record(nil), a.records...)
}
func Verify(records []Record, key string) bool {
	for _, r := range records {
		copyR := r
		copyR.Digest = ""
		b, _ := json.Marshal(copyR)
		h := hmac.New(sha256.New, []byte(key))
		h.Write(b)
		if hex.EncodeToString(h.Sum(nil)) != r.Digest {
			return false
		}
	}
	return true
}
