package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"sync"
)

func main() {
	runtime.SetMutexProfileFraction(1)

	defer func() {
		f, err := os.Create("mutex.prof")
		if err != nil {
			panic(err)
		}
		defer f.Close()

		if err := pprof.Lookup("mutex").WriteTo(f, 0); err != nil {
			panic(err)
		}
	}()

	var l sync.RWMutex
	var wg sync.WaitGroup
	sum := 0
	for range 16 {
		wg.Go(func() {
			recurse(&l, &sum, 100000)
		})
	}
	wg.Wait()
	fmt.Println(sum)
}

func recurse(l *sync.RWMutex, sum *int, left int) {
	if left == 0 {
		return
	}
	a := Bump()
	l.Lock()
	*sum += a
	l.Unlock()
	recurse(l, sum, left-1)
}
