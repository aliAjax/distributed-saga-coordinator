package config

type RuntimeOptions struct {
	Labels       map[string]string
	Participants map[string]bool
}

func (o *RuntimeOptions) SetLabel(key, value string) {
	if o.Labels == nil {
		o.Labels = make(map[string]string)
	}
	o.Labels[key] = value
}

func (o *RuntimeOptions) AddParticipant(name string) {
	if o.Participants == nil {
		o.Participants = make(map[string]bool)
	}
	o.Participants[name] = true
}
