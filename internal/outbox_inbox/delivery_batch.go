package outbox_inbox

import "sync"

func DeliverBatch(messages []Message, deliver func(Message) error) []error {
	errorsCh := make(chan error, len(messages))
	var workers sync.WaitGroup
	workers.Add(len(messages))
	for _, message := range messages {
		message := message
		go func() {
			defer workers.Done()
			if err := deliver(message); err != nil {
				errorsCh <- err
			}
		}()
	}
	workers.Wait()
	close(errorsCh)
	out := make([]error, 0)
	for err := range errorsCh {
		out = append(out, err)
	}
	return out
}

func CollectDeliveryErrors(jobs []func() error) []error {
	errorsCh := make(chan error, len(jobs))
	var workers sync.WaitGroup
	workers.Add(len(jobs))
	for _, job := range jobs {
		job := job
		go func() {
			defer workers.Done()
			errorsCh <- job()
		}()
	}
	workers.Wait()
	close(errorsCh)
	out := make([]error, 0, len(jobs))
	for err := range errorsCh {
		if err != nil {
			out = append(out, err)
		}
	}
	return out
}
