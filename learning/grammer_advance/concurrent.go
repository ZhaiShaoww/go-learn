package grammer_advance

import (
	"fmt"
)

func demo1() {
	ch := make(chan int, 2)
	for i := 0; i < 2; i++ {
		ch <- i
	}
	defer close(ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

// 无缓冲通道
func demo2() {
	ch := make(chan int)
	go func ()  {
		ch <- 100
	}()
	fmt.Println(<-ch)
}

// 互斥锁
var lock = make(chan struct{}, 1)
func demo3(count int) {
	lock <- struct{}{}
	count++
	<- lock
}

func ConcurrentDemo() {
	demo2()
}