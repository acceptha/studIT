package main

import "sync"

var mu sync.Mutex

func main() {
	runMutex()
	runSemaphore()
	runMonitor()
	runSpinlock()
}
