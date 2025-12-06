package goroutine02

import (
	"fmt"
	"sync"
	"time"
)

/*
题目 ：设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间。
考察点 ：协程原理、并发任务调度。
*/

func TaskSchdul() {

	tasks := []struct {
		name string
		fn   func()
	}{
		{"初等任务", func() { time.Sleep(1 * time.Second) }},
		{"中等任务", func() { time.Sleep(2 * time.Second) }},
		{"高等任务", func() { time.Sleep(3 * time.Second) }},
	}

	var wg sync.WaitGroup
	fmt.Println("开始执行任务")
	start := time.Now()
	for _, task := range tasks {
		wg.Add(1)

		go func(name string, fn func()) {
			defer wg.Done()
			taskStart := time.Now()
			fmt.Printf("开始: %s\n", name)

			fn() // 执行任务
			duration := time.Since(taskStart)
			fmt.Printf("完成: %s, 耗时: %v\n", name, duration)
		}(task.name, task.fn)
	}

	wg.Wait()
	totalTime := time.Since(start)
	fmt.Printf("\n所有任务完成! 总耗时: %v\n", totalTime)
}
