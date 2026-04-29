package main

import "fmt"

/*
*
生产者消费者
*/
func main() {
	ch := make(chan int, 3)
	go pro(ch)
	comsumer(ch)
}

func pro(channel chan<- int) {
	for i := 0; i < 99; i++ {
		channel <- i
		fmt.Printf("生产者，加入数字：%v\n", i)
	}

	close(channel)
}

func comsumer(channel <-chan int) {
	for v := range channel {
		fmt.Println("comsumer:", v)
	}
}
