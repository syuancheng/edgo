package main

import "sync"

func main() {
	ch := make(chan struct{}, 50)
	jobs := make([]Job, 200)
	var wg sync.WaitGroup

	for _, job := range jobs {
		ch <- struct{}{}
		wg.Add(1)
		go func(job Job) {
			defer wg.Done()
			defer func() {
				<-ch
			}()
			process(job)
		}(job)
	}
}
