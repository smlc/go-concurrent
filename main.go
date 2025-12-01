package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func withCounter() {

	var ops atomic.Uint64
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		//enable the flag
		fmt.Println("[G1] Starting my work and enabling the flag")
		ops.Add(1)
		if ops.Load() > 0 {
			fmt.Println("[G1] Flag is enabled")
		} else {
			fmt.Println("[G1] Oh no, flag is disabled")
		}

		//simulate some work with sleep
		time.Sleep(1 * time.Second)

		fmt.Println("[G1] I'm done let's disable the flag")
		ops.Add(^uint64(0))
	}()

	go func() {
		defer wg.Done()
		//enable the flag
		fmt.Println("[G2] Starting my work and enabling the flag")
		ops.Add(1)

		time.Sleep(3 * time.Second)
		if ops.Load() > 0 {
			fmt.Println("[G2] Flag is true")
		} else {
			fmt.Println("[G2] Oh no, flag is disabled")
		}

		time.Sleep(3 * time.Second)
		fmt.Println("[G2] I'm done let's disable the flag")
		ops.Add(^uint64(0))
	}()

	// wait for goroutines to finish, with waitgroup
	wg.Wait()

	fmt.Println("[GM] Final flag value:", ops.Load())
}

func withFlag() {
	flag := false
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		//enable the flag
		fmt.Println("[G1] Starting my work and enabling the flag")
		flag = true
		if flag {
			fmt.Println("[G1] Flag is enabled")
		} else {
			fmt.Println("[G1] Oh no, flag is disabled")
		}

		//simulate some work with sleep
		time.Sleep(1 * time.Second)

		fmt.Println("[G1] I'm done let's disable the flag")
		flag = false
	}()

	go func() {
		defer wg.Done()
		//enable the flag
		fmt.Println("[G2] Starting my work and enabling the flag")
		flag = true

		time.Sleep(3 * time.Second)
		if flag {
			fmt.Println("[G2] Flag is true")
		} else {
			fmt.Println("[G2] Oh no, flag is disabled")
		}

		time.Sleep(3 * time.Second)
		fmt.Println("[G2] I'm done let's disable the flag")
		flag = false
	}()

	// wait for goroutines to finish, with waitgroup
	wg.Wait()

	fmt.Println("[GM] Final flag value:", flag)
}
func main() {
	
	withFlag()
	fmt.Println("-----")
	withCounter()	
	

}
