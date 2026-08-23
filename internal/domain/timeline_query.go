package domain

import "sort"

type TimelineFilter struct {
	Status StepStatus
	StepID string
	Limit  int
}

func FilterTimeline(items []TimelineEvent, filter TimelineFilter) []TimelineEvent {
	out := make([]TimelineEvent, 0, len(items))
	for _, item := range items {
		if filter.StepID != "" && item.StepID != filter.StepID {
			continue
		}
		if filter.Status != "" && item.Type != string(filter.Status) {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out
}
func TimelineDuration(items []TimelineEvent) int64 {
	if len(items) < 2 {
		return 0
	}
	sort.Slice(items, func(i, j int) bool { return items[i].At.Before(items[j].At) })
	return items[len(items)-1].At.UnixNano() - items[0].At.UnixNano()
}
