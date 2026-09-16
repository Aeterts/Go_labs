package main

import (
	"fmt"
	"time"
)

func main() {
	var Now time.Time = time.Now()
	var Date string = Now.Format("2006-01-02")
	var Clock string = Now.Format("15:04:05")

	fmt.Printf("Дата: %s\nВремя: %s\n", Date, Clock)
}
