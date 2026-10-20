package main

import (
	"fmt"
	"math/rand"
	"time"
)

func elapsed(start time.Time) string {
	return time.Since(start).Round(time.Millisecond).String()
}

func factorial(n int, start time.Time, done chan<- time.Duration) {
	begin := time.Now()
	result := 1

	for i := 2; i <= n; i++ {
		result *= i

		fmt.Printf("[%s] факториал: %d! = %d\n", elapsed(start), i, result)
		time.Sleep(100 * time.Millisecond)
	}

	done <- time.Since(begin)
}

func randomNumbers(count int, start time.Time, done chan<- time.Duration) {
	begin := time.Now()

	for i := 0; i < count; i++ {
		fmt.Printf("[%s] случайное число: %d\n", elapsed(start), rand.Intn(100))
		time.Sleep(150 * time.Millisecond)
	}

	done <- time.Since(begin)
}

func sumSeries(n int, start time.Time, done chan<- time.Duration) {
	begin := time.Now()
	sum := 0

	for i := 1; i <= n; i++ {
		sum += i

		fmt.Printf("[%s] сумма ряда 1..%d = %d\n", elapsed(start), i, sum)
		time.Sleep(70 * time.Millisecond)
	}

	done <- time.Since(begin)
}

func main() {
	start := time.Now()
	done := make(chan time.Duration)

	go factorial(6, start, done)
	go randomNumbers(5, start, done)
	go sumSeries(8, start, done)

	var total time.Duration
	for i := 0; i < 3; i++ {
		total += <-done
	}

	fmt.Println("Готов, шеф!")
	fmt.Println("Суммарное время работы функций:", total.Round(time.Millisecond))
	fmt.Println("Фактическое время программы:", time.Since(start).Round(time.Millisecond))
}
