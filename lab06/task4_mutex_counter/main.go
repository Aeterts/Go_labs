package main

import (
	"fmt"
	"runtime"
	"sync"
)

const (
	goroutines     = 100
	incrementsEach = 1000
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment(useMutex bool) {

	if useMutex {
		c.mu.Lock()
		defer c.mu.Unlock()
	}

	current := c.value

	runtime.Gosched()

	c.value = current + 1
}

func run(useMutex bool) int {
	counter := Counter{}
	var wg sync.WaitGroup

	wg.Add(goroutines)

	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()

			for j := 0; j < incrementsEach; j++ {
				counter.Increment(useMutex)
			}
		}()
	}

	wg.Wait()

	return counter.value
}

func main() {
	fmt.Println("Ожидаемое значение:", goroutines*incrementsEach)
	fmt.Println("Без мьютекса:", run(false))
	fmt.Println("С мьютексом:", run(true))
}
