package main

import "fmt"

func fibonacci(n int, ch chan<- int) {
	x, y := 0, 1

	for i := 0; i < n; i++ {
		ch <- x
		x, y = y, x+y
	}

	close(ch)
}

func printer(ch <-chan int, done chan<- struct{}) {
	for {
		v, ok := <-ch

		if !ok {
			fmt.Println("Канал закрыт, данных больше не будет")

			break
		}

		fmt.Println("Получено:", v)
	}

	close(done)
}

func main() {
	ch := make(chan int)
	done := make(chan struct{})

	go fibonacci(10, ch)
	go printer(ch, done)

	<-done
}
