package main

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

type SpinLock struct {
	flag int32
}

func (sl *SpinLock) Lock() {
	for !atomic.CompareAndSwapInt32(&sl.flag, 0, 1) { // atomic.CompareAndSwapInt32(&sl.flag, 0, 1)는 sl.flag가 0이면 1로 설정하고 true를 반환합니다. sl.flag가 0이 아니면 false를 반환합니다.
		runtime.Gosched() // 다른 고루틴에게 CPU를 양보
	}
}

func (sl *SpinLock) Unlock() {
	atomic.StoreInt32(&sl.flag, 0)
}

var (
	counter int
	sl      SpinLock
)

func incrementSpinlock(wg *sync.WaitGroup) {
	defer wg.Done()
	sl.Lock()
	counter++
	sl.Unlock()
}

func runSpinlock() {
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go incrementSpinlock(&wg)
	}

	wg.Wait()
	fmt.Println("결과:", counter)
}
