// 观察 Go 的两种阻塞对 OS 线程数的影响。
// 用法: ./blocks <sleep|read> <goroutine数> [保持秒数，默认 10]
//
//	sleep: 每个 goroutine 调用 time.Sleep
//	read : 每个 goroutine 对一个"阻塞模式的管道读端"调用 syscall.Read，写端保持打开
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// 从 /proc/self/status 读取当前 OS 线程数
func threads() string {
	f, err := os.Open("/proc/self/status")
	if err != nil {
		return "?(没有 /proc，请在 Linux 里运行)"
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "Threads:") {
			return strings.TrimSpace(strings.TrimPrefix(sc.Text(), "Threads:"))
		}
	}
	return "?"
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("用法: ./blocks <sleep|read> <goroutine数> [保持秒数]")
		os.Exit(1)
	}
	mode := os.Args[1]
	n, _ := strconv.Atoi(os.Args[2])
	hold := 10
	if len(os.Args) > 3 {
		hold, _ = strconv.Atoi(os.Args[3])
	}

	fmt.Printf("pid=%d mode=%s goroutines=%d 启动前线程数=%s\n", os.Getpid(), mode, n, threads())

	var wg sync.WaitGroup
	var returned int64 // 已经从阻塞中返回的 goroutine 数
	var p [2]int

	switch mode {
	case "sleep":
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				time.Sleep(time.Duration(hold) * time.Second)
				atomic.AddInt64(&returned, 1)
			}()
		}
	case "read":
		// syscall.Pipe 创建的 fd 默认是阻塞模式；保留写端 p[1] 不关闭，read 就会一直等
		if err := syscall.Pipe(p[:]); err != nil {
			fmt.Println("pipe 失败:", err)
			os.Exit(1)
		}
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				buf := make([]byte, 1) // 非空缓冲区
				syscall.Read(p[0], buf)
				atomic.AddInt64(&returned, 1)
			}()
		}
	default:
		fmt.Println("mode 只能是 sleep 或 read")
		os.Exit(1)
	}

	time.Sleep(1 * time.Second)
	fmt.Printf("1 秒后: 线程数=%s，已从阻塞返回的 goroutine=%d（0 表示都还在等）\n", threads(), atomic.LoadInt64(&returned))
	fmt.Printf("现在可以去另一个终端观察: grep Threads /proc/%d/status ; ps -L -p %d | wc -l\n", os.Getpid(), os.Getpid())

	if mode == "read" {
		time.Sleep(time.Duration(hold) * time.Second)
		fmt.Printf("%d 秒后、关闭写端前: 线程数=%s，已返回=%d\n", hold, threads(), atomic.LoadInt64(&returned))
		syscall.Close(p[1]) // 关闭写端，所有 read 立刻读到 EOF（返回 0）
	}
	wg.Wait()
	fmt.Printf("全部结束: 线程数=%s，已返回=%d\n", threads(), atomic.LoadInt64(&returned))
}
