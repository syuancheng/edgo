package main

import (
	"fmt"
	"sync"
)

const N = 1000000

var mu sync.Mutex

var counter int

func worker(wg *sync.WaitGroup) {
	defer wg.Done()

	mu.Lock()
	defer mu.Unlock()
	for i := 0; i < N; i++ {
		counter++
	}
}

func main() {
	var wg sync.WaitGroup

	wg.Add(2)
	go worker(&wg)
	go worker(&wg)

	wg.Wait()
	fmt.Printf("expected %d, got %d\n", 2*N, counter)
}
