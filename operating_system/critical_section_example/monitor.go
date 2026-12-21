package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	cond = sync.NewCond(&mu) // 뮤텍스를 이용하여 조건 변수 생성
	data = 0
)

func producer(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	data = 1
	fmt.Println("Produced data")
	cond.Signal() // 소비자에게 신호를 보냄
	mu.Unlock()
}

func consumer(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock()
	for data == 0 {
		cond.Wait() // 데이터가 생산될 때까지 대기, cond.Wait()하면 뮤텍스가 Unlock이 되고 siganl을 받으면 다시 lock가 된다.
	}
	fmt.Println("Consumed data")
	mu.Unlock()
}

func runMonitor() {
	var wg sync.WaitGroup
	wg.Add(2)

	go consumer(&wg)
	time.Sleep(1 * time.Second) // 소비자가 먼저 대기하도록 시간 지연
	go producer(&wg)

	wg.Wait()
	fmt.Println("All tasks completed")
}
