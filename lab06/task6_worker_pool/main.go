package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Result struct {
	WorkerID int
	Line     string
	Reversed string
}

func reverse(s string) string {
	r := []rune(s)
	result := make([]rune, len(r))

	for i, ch := range r {
		result[len(r)-1-i] = ch
	}

	return string(result)
}

func worker(id int, lines <-chan string, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for line := range lines {
		results <- Result{WorkerID: id, Line: line, Reversed: reverse(line)}
	}
}

func loadLines(path string) []string {
	file, err := os.Open(path)

	if err != nil {
		fmt.Println("Не удалось открыть файл:", err)
		os.Exit(1)
	}

	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())

		if text != "" {
			lines = append(lines, text)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		os.Exit(1)
	}

	if len(lines) == 0 {
		fmt.Println("Файл пуст:", path)
		os.Exit(1)
	}

	return lines
}

func readWorkerCount() int {
	fmt.Print("Сколько воркеров стартуем: ")

	input, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	count, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil || count < 1 {
		fmt.Println("Количество воркеров должно быть целым числом больше 0")
		os.Exit(1)
	}

	return count
}

func main() {
	lines := loadLines("wordSS.txt")
	workerCount := readWorkerCount()
	jobs := make(chan string)
	results := make(chan Result)
	var wg sync.WaitGroup

	wg.Add(workerCount)

	for i := 1; i <= workerCount; i++ {
		go worker(i, jobs, results, &wg)
	}

	go func() {
		for _, line := range lines {
			jobs <- line
		}

		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		fmt.Printf("[БезЗарплатник %d] %s -> %s\n", r.WorkerID, r.Line, r.Reversed)
	}
}
