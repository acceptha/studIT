package main

import (
	"fmt"
	"sync"
)

var (
	counter1 int // 공유 자원1
	counter2 int // 공유 자원2
	counter3 int // 공유 자원3
)

func incrementUsingMutex(wg *sync.WaitGroup) {
	defer wg.Done()
	mu.Lock() // 공유 자원에 접근할 때 뮤텍스를 잠금
	counter1++
	mu.Unlock() // 공유 자원 접근이 끝나면 뮤텍스 잠금 해제
}
func incrementUsingSync(wg *sync.WaitGroup) {
	defer wg.Done()
	counter2++ // 동기화 없음
}
func increment() {
	counter3++
}

func runMutex() {
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go incrementUsingMutex(&wg)
	}
	wg.Wait()

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go incrementUsingSync(&wg) // goroutine 실행
	}

	for i := 0; i < 1000; i++ {
		increment() // goroutine 없이 실행
	}

	fmt.Printf("[SAFE]   counter1 (mutex)   = %d\n", counter1)
	fmt.Printf("[UNSAFE] counter2 (no sync) = %d\n", counter2)
	fmt.Printf("[SINGLE] counter3 (no goroutine) = %d\n", counter3)

	//[SAFE]   counter1 (mutex)   = 1000
	//[UNSAFE] counter2 (no sync) = 980
	//[SINGLE] counter3 (no goroutine) = 1000

}
