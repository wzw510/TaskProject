package channel02

import (
	"fmt"
	"sync"
	"time"
)

/*
题目 ：实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，消费者协程从通道中接收这些整数并打印。
考察点 ：通道的缓冲机制。
*/
func BufferedChannelExample() {
	ch := make(chan int, 10)
	var wg sync.WaitGroup

	wg.Add(1)
	go func(ch chan<- int, wg *sync.WaitGroup) {
		defer wg.Done()
		defer close(ch)

		for i := 1; i <= 100; i++ {
			time.Sleep(time.Millisecond * 10)

			ch <- i
			// 显示当前通道状态
			fmt.Printf("生产者: 发送 %d, 通道长度: %d/%d\n",
				i, len(ch), cap(ch))

			// 当通道接近满时给出提示
			if len(ch) >= cap(ch)-2 {
				fmt.Println("生产者: 警告! 通道即将填满")
			}
		}
		fmt.Println("生产者: 所有数据发送完成")

	}(ch, &wg)
	wg.Add(1)
	go func(ch <-chan int, wg *sync.WaitGroup) {
		defer wg.Done()

		fmt.Println("消费者开始工作...")

		count := 0
		// 使用range遍历通道，直到通道关闭
		for num := range ch {
			// 模拟消费需要更多时间
			time.Sleep(time.Millisecond * 20)

			// 打印接收到的数据
			fmt.Printf("消费者: 接收 %d, 通道长度: %d/%d\n",
				num, len(ch), cap(ch))

			count++

			// 每处理10个数据报告一次进度
			if count%10 == 0 {
				fmt.Printf("消费者: 已处理 %d 个数据\n", count)
			}

			// 当通道接近空时给出提示
			if len(ch) <= 2 {
				fmt.Println("消费者: 通道即将为空")
			}
		}

		fmt.Printf("消费者: 共处理 %d 个数据\n", count)
	}(ch, &wg)
	// 等待所有协程完成
	wg.Wait()
	fmt.Println("所有任务完成!")
}
