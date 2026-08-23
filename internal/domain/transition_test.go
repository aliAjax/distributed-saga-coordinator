package domain

import "testing"

func TestTransitions(t *testing.T) {
	if !CanTransition(Running, Paused) {
		t.Fatal("pause should be allowed")
	}
	if CanTransition(Completed, Running) {
		t.Fatal("terminal execution resumed")
	}
}
func TestTimelineHashChain(t *testing.T) {
	e := Execution{ID: "e"}
	e.AppendEvent("started", "", nil, e.CreatedAt)
	e.AppendEvent("done", "", nil, e.CreatedAt)
	if e.Timeline[0].Hash == e.Timeline[1].Hash {
		t.Fatal("hashes not chained")
	}
}
