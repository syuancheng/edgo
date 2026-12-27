// 2.9 goroutine 泄漏实验
// 用法：go run main.go leak | buffered | ctx
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
	"time"
)

// 模拟调用下游：50ms 才返回
func callDownstream(id int) int {
	time.Sleep(50 * time.Millisecond)
	return id * 2
}

// 有泄漏的版本：等 10ms 就超时返回，后台 goroutine 却还要往 ch 里发
func handleLeak(id int) (int, error) {
	ch := make(chan int) // 无缓冲：发送方要等到有人接收才能继续
	go func() {
		ch <- callDownstream(id) // 调用方已经超时走了，没人接收，永远卡在这里
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(10 * time.Millisecond):
		return 0, errors.New("timeout")
	}
}

// 修复 1：缓冲为 1，发送时不需要接收方在场，发完 goroutine 就退出
func handleBuffered(id int) (int, error) {
	ch := make(chan int, 1)
	go func() {
		ch <- callDownstream(id)
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-time.After(10 * time.Millisecond):
		return 0, errors.New("timeout")
	}
}

// 修复 2：用 context 通知取消，发送时同时看 ctx.Done()
func handleCtx(id int) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	ch := make(chan int)
	go func() {
		v := callDownstream(id)
		select {
		case ch <- v:
		case <-ctx.Done(): // 调用方已经放弃，直接退出
		}
	}()
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法：go run main.go leak | buffered | ctx")
		os.Exit(1)
	}
	handlers := map[string]func(int) (int, error){
		"leak": handleLeak, "buffered": handleBuffered, "ctx": handleCtx,
	}
	handle, ok := handlers[os.Args[1]]
	if !ok {
		fmt.Println("模式只能是 leak、buffered、ctx")
		os.Exit(1)
	}

	const rounds, perRound = 5, 200
	fmt.Printf("开始：goroutine 数 = %d\n", runtime.NumGoroutine())
	for r := 1; r <= rounds; r++ {
		var wg sync.WaitGroup
		for i := 0; i < perRound; i++ { // 每轮同时来 200 个请求
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				handle(id)
			}(r*perRound + i)
		}
		wg.Wait() // 等这一轮的请求都返回（都会超时）
		// time.Sleep(100 * time.Millisecond) // 给后台 goroutine 足够时间结束
		fmt.Printf("第 %d 轮后：goroutine 数 = %d\n", r, runtime.NumGoroutine())
	}

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("再等 100ms 后：goroutine 数 = %d\n", runtime.NumGoroutine())

	fmt.Println("\n===== goroutine 栈（debug=1，相同的栈合并计数）=====")
	pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
}
