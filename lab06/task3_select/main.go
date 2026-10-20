package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func generateNumbers(numbers chan<- int, forParity chan<- int, quit <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		n := rand.Intn(50)

		select {
		case forParity <- n:
		case <-quit:
			return
		}

		select {
		case numbers <- n:
		case <-quit:
			return
		}

		select {
		case <-time.After(300 * time.Millisecond):
		case <-quit:
			return
		}
	}
}

func reportParity(forParity <-chan int, messages chan<- string, quit <-chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case n := <-forParity:
			kind := "нечётное"
			if n%2 == 0 {
				kind = "чётное"
			}

			select {
			case messages <- fmt.Sprintf("число %d %s", n, kind):
			case <-quit:
				return
			}
		case <-quit:
			return
		}
	}
}

func main() {
	numbers := make(chan int)
	forParity := make(chan int)
	messages := make(chan string)
	quit := make(chan struct{})

	var wg sync.WaitGroup

	wg.Add(2)
	go generateNumbers(numbers, forParity, quit, &wg)
	go reportParity(forParity, messages, quit, &wg)

	for i := 0; i < 10; i++ {
		select {
		case n := <-numbers:
			fmt.Println("Получено число:", n)
		case msg := <-messages:
			fmt.Println("Сообщение:", msg)
		}
	}

	close(quit)
	wg.Wait()
	fmt.Println("Горутины остановлены")
}
