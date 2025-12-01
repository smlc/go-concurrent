package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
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
