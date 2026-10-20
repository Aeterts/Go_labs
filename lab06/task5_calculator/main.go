package main

import (
	"errors"
	"fmt"
	"sync"
)

type Request struct {
	A, B float64
	Op   byte
	Resp chan Response
}

type Response struct {
	Value    float64
	Err      error
	ServerID int
}

func calculate(a, b float64, op byte) (float64, error) {
	switch op {
	case '+':
		return a + b, nil
	case '-':
		return a - b, nil
	case '*':
		return a * b, nil
	case '/':
		if b == 0 {
			return 0, errors.New("деление на ноль")
		}

		return a / b, nil
	}

	return 0, fmt.Errorf("неизвестная операция %q", op)
}

func server(id int, requests <-chan Request, wg *sync.WaitGroup) {
	defer wg.Done()

	for req := range requests {
		value, err := calculate(req.A, req.B, req.Op)
		req.Resp <- Response{Value: value, Err: err, ServerID: id}
	}
}

func client(id int, req Request, requests chan<- Request, wg *sync.WaitGroup) {
	defer wg.Done()

	req.Resp = make(chan Response)
	requests <- req
	resp := <-req.Resp

	if resp.Err != nil {
		fmt.Printf("[клиент %d] %.1f %c %.1f -> ошибка: %v (сервер %d)\n", id, req.A, req.Op, req.B, resp.Err, resp.ServerID)

		return
	}

	fmt.Printf("[клиент %d] %.1f %c %.1f = %.1f (сервер %d)\n", id, req.A, req.Op, req.B, resp.Value, resp.ServerID)
}

func main() {
	requests := make(chan Request)
	const servers = 3
	var serversWG sync.WaitGroup

	serversWG.Add(servers)

	for i := 1; i <= servers; i++ {
		go server(i, requests, &serversWG)
	}

	jobs := []Request{
		{A: 10, B: 4, Op: '+'},
		{A: 10, B: 4, Op: '-'},
		{A: 10, B: 4, Op: '*'},
		{A: 10, B: 4, Op: '/'},
		{A: 10, B: 0, Op: '/'},
		{A: 10, B: 4, Op: '%'},
	}

	var clientsWG sync.WaitGroup

	clientsWG.Add(len(jobs))

	for i, job := range jobs {
		go client(i+1, job, requests, &clientsWG)
	}

	clientsWG.Wait()
	close(requests)
	serversWG.Wait()
}
