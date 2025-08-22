package minitask

import (
	"sync"
)

func UsingMicrowave(wg *sync.WaitGroup, channel chan string, mutex *sync.Mutex, name string) {
	defer wg.Done()

	mutex.Lock()
	defer mutex.Unlock()

	channel <- name + " sedang pakai microwave"
}
