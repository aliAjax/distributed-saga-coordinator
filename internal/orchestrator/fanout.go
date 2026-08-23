package orchestrator

import "sync"

func CollectFanout(tasks []func() error) []error {
	results := make(chan error)
	var workers sync.WaitGroup
	for _, task := range tasks {
		task := task
		go func() {
			workers.Add(1)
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
	results := make(chan string)
	var group sync.WaitGroup
	for _, worker := range workers {
		worker := worker
		go func() {
			group.Add(1)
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
