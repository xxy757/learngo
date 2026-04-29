package main

import (
	"fmt"
)

func main() {
	// 创建一个无缓冲的 int 类型 channel
	ch := make(chan int)

	// 生产者 goroutine：生成 1 到 5 并发送到 channel
	go func() {
		for i := 1; i <= 5; i++ {
			fmt.Printf("生产者发送: %d\n", i)
			ch <- i // 发送数据，会阻塞直到消费者接收
		}
		close(ch) // 发送完毕，关闭 channel
	}()

	// 消费者（主 goroutine）：从 channel 接收数据并打印
	fmt.Println("消费者开始接收：")
	for value := range ch { // range 会持续接收直到 channel 关闭
		fmt.Printf("消费者收到: %d\n", value)
	}
	fmt.Println("所有数据接收完毕，程序结束")
}
