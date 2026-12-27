package main

import (
	"context"
	"sync"
)

type Job struct {
	name     string
	content  string
	priority int
}

type Result struct {
	state int
	info  string
}

func process(job Job) Result {

}

func Run(ctx context.Context, jobs []Job, workers int) []Result {
	jobCh := make(chan int) //index of jobs
	results := make([]Result, len(jobs))

	var wg sync.WaitGroup //消费
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				results[j] = process(jobs[j])
			}
		}()
	}

	for i := range jobs { //生产
		select {
		case jobCh <- i:
		case <-ctx.Done():
			break
		}
	}

	close(jobCh)
	wg.Wait()

	return results
}
