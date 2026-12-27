package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)


func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 300 * time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			fmt.Println(index)
		}(i)
	}
	
	wg.Wait()
}
