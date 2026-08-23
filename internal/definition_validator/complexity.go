package definition_validator

import (
	"example.com/saga-coordinator/internal/domain"
	"fmt"
	"sort"
)

type Complexity struct {
	Steps          int `json:"steps"`
	Edges          int `json:"edges"`
	ParallelGroups int `json:"parallel_groups"`
	MaxDepth       int `json:"max_depth"`
	Score          int `json:"score"`
}

func Analyze(d domain.Definition) Complexity {
	c := Complexity{Steps: len(d.Steps)}
	groups := map[string]bool{}
	for _, s := range d.Steps {
		c.Edges += len(s.DependsOn)
		if s.ParallelGroup != "" {
			groups[s.ParallelGroup] = true
		}
	}
	c.ParallelGroups = len(groups)
	c.MaxDepth = depth(d)
	c.Score = c.Steps + c.Edges*2 + c.ParallelGroups*3 + c.MaxDepth*2
	return c
}
func depth(d domain.Definition) int {
	memo := map[string]int{}
	var f func(string) int
	f = func(id string) int {
		if v, ok := memo[id]; ok {
			return v
		}
		best := 0
		for _, s := range d.Steps {
			if s.ID == id {
				for _, p := range s.DependsOn {
					if x := f(p); x > best {
						best = x
					}
				}
			}
		}
		memo[id] = best + 1
		return best + 1
	}
	best := 0
	for _, s := range d.Steps {
		if x := f(s.ID); x > best {
			best = x
		}
	}
	return best
}
func Explain(r Result) string {
	if r.Valid {
		return "definition is valid"
	}
	ss := []string{}
	for _, i := range r.Issues {
		ss = append(ss, fmt.Sprintf("%s: %s", i.Path, i.Message))
	}
	sort.Strings(ss)
	out := "definition is invalid:"
	for _, v := range ss {
		out += " " + v + ";"
	}
	return out
}
