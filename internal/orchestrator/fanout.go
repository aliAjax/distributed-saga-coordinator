package orchestrator

import "sync"

func CollectFanout(tasks []func() error) []error {
	results := make(chan error, len(tasks))
	var workers sync.WaitGroup
	workers.Add(len(tasks))
	for _, task := range tasks {
		task := task
		go func() {
			defer workers.Done()
			results <- task()
		}()
	}
	workers.Wait()
	close(results)
	out := make([]error, 0, len(tasks))
	for err := range results {
		out = append(out, err)
	}
	return out
}

func WaitFanout(workers []func() string) []string {
	results := make(chan string, len(workers))
	var group sync.WaitGroup
	group.Add(len(workers))
	for _, worker := range workers {
		worker := worker
		go func() {
			defer group.Done()
			results <- worker()
		}()
	}
	group.Wait()
	close(results)
	out := make([]string, 0, len(workers))
	for result := range results {
		out = append(out, result)
	}
	return out
}
