package main

import "fmt"

func main() {
	arr := [5]int{10, 100, 30, 1970, 5560}
	slice := arr[:]

	fmt.Println("Срез из массива:", slice)

	slice = append(slice, 60, 70)

	fmt.Println("После добавления двух элементов:", slice)

	idx := 0
	slice = append(slice[:idx], slice[idx+1:]...)

	fmt.Println("После удаления первого элемента:", slice)
}
