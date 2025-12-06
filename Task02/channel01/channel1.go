package channel01

import (
	"fmt"
	"sync"
)

/*
题目 ：编写一个程序，使用通道实现两个协程之间的通信。一个协程生成从1到10的整数，并将这些整数发送到通道中，另一个协程从通道中接收这些整数并打印出来。
考察点 ：通道的基本使用、协程间通信。
*/

func Chal1() {
	ch1 := make(chan int)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(ch1)
		for i := 0; i < 10; i++ {
			ch1 <- i
		}
		fmt.Println("生产者完成")
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for num := range ch1 {
			fmt.Printf("接收到: %d\n", num)
		}
		fmt.Println("消费者完成")
	}()
	wg.Wait()
	fmt.Println("程序结束")
}
