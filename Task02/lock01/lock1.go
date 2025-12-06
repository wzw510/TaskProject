package lock01

import (
	"fmt"
	"sync"
)

/*
题目 ：编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。
考察点 ： sync.Mutex 的使用、并发数据安全。
*/

func Count() {
	var mu sync.Mutex
	counter := 0
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				mu.Lock()
				counter++
				mu.Unlock()
			}
			fmt.Printf("协程 %d 完成工作\n", id)
		}(i)
	}
	wg.Wait()
	// 输出最终结果
	fmt.Printf("\n最终计数器值: %d\n", counter)
	fmt.Printf("期望值: 10 * 1000 = %d\n", 10*1000)
}
