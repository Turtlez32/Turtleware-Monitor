package main

import (
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"
)

func checkHost(host *Host) (HostStatus, float64, error) {
	destination := net.JoinHostPort(host.hostIP, strconv.Itoa(host.hostPort))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", destination, 2*time.Second)
	if err != nil {
		return Offline, 0, err
	}
	defer conn.Close()

	return Online, time.Since(start).Seconds() * 1000, nil
}

func monitorHost(host *Host, wg *sync.WaitGroup, results chan<- Host) {

	defer wg.Done() // Decrement the counter when the goroutine completes

	fmt.Printf("Monitoring Host: %s\n", host.hostname)
	if err := validateHost(host); err != nil {
		fmt.Printf("Error validating host %s: %v\n", host.hostname, err)

		host.status = Invalid
		host.latency = 0

		results <- *host // Send the updated host back to the main goroutine
		return
	}

	status, latency, err := checkHost(host)

	if err != nil {
		fmt.Printf("Host %s is unavailable: %v\n", host.hostname, err)
	}

	host.status = status
	host.latency = latency

	results <- *host // Send the updated host back to the main goroutine
	fmt.Printf("Completed Monitoring: %s\n", host.hostname)
}

func closeWhenDone(messages chan<- Host, wg *sync.WaitGroup) {
	wg.Wait()
	close(messages)
}
