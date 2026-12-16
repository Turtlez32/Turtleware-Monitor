package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup

	executionTime := time.Now()
	wg.Add(1)// Increment the WaitGroup counter for the first task
	go runTask("Truenas Check", &wg)	
	wg.Add(1)
	go runTask("Proxmox Check", &wg)	
	wg.Add(1)
	go runTask("AdGuard Check", &wg)	

	wg.Wait() // Wait for all goroutines to complete

	elapesed := time.Since(executionTime)
	fmt.Printf("All tasks completed in %v\n", elapesed)

}

func runTask(name string, wg *sync.WaitGroup) {
	defer wg.Done() // Decrement the counter when the goroutine completes

	fmt.Printf("Task %s started\n", name)
	time.Sleep(2 * time.Second) // Simulate a task taking some time
	fmt.Printf("Task %s completed\n", name)
}