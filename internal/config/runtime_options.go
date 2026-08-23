package config

type RuntimeOptions struct {
	Labels       map[string]string
	Participants map[string]bool
}

func (o *RuntimeOptions) SetLabel(key, value string) {
	o.Labels[key] = value
}

func (o *RuntimeOptions) AddParticipant(name string) {
	o.Participants[name] = true
}
