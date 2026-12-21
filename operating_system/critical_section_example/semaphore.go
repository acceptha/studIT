package main

import (
	"fmt"
	"sync"
	"time"
)

// 세마포어로 사용할 채널 생성
// 동시 접근 가능한 고루틴은 최대 3개
var semaphore = make(chan struct{}, 3)

func task(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	semaphore <- struct{}{} // 세마포어 획득
	fmt.Printf("Task %d is running\n", id)
	time.Sleep(1 * time.Second) // 작업 시뮬레이션

	// 세마포어 반환
	// 세마포어가 반환될 때까지 기다림
	// 즉, id 하나를 받고 출력할 때까지 다른 고루틴은 task 함수를 사용할 수 없음
	<-semaphore
	// 세마포어 반환부분을 지우면 데드락 발생
	// fatal error: all goroutines are asleep - deadlock!
}

func runSemaphore() {
	var wg sync.WaitGroup

	// 10개의 고루틴 생성
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go task(i, &wg)
	}

	// 모든 고루틴이 완료될 때까지 대기
	wg.Wait()
	fmt.Println("All tasks completed")
}
