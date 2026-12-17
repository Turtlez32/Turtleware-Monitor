package monitor

import (
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"
)

func checkHost(host *Host) (HostStatus, float64, error) {
	destination := net.JoinHostPort(host.HostIP, strconv.Itoa(host.HostPort))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", destination, 2*time.Second)
	if err != nil {
		return Offline, 0, err
	}
	defer conn.Close()

	return Online, time.Since(start).Seconds() * 1000, nil
}

func MonitorHost(host *Host, wg *sync.WaitGroup, results chan<- Host) {

	defer wg.Done() // Decrement the counter when the goroutine completes

	fmt.Printf("Monitoring Host: %s\n", host.Hostname)
	if err := validateHost(host); err != nil {
		fmt.Printf("Error validating host %s: %v\n", host.Hostname, err)

		host.Status = Invalid
		host.Latency = 0

		results <- *host // Send the updated host back to the main goroutine
		return
	}

	status, latency, err := checkHost(host)

	if err != nil {
		fmt.Printf("Host %s is unavailable: %v\n", host.Hostname, err)
	}

	host.Status = status
	host.Latency = latency

	results <- *host // Send the updated host back to the main goroutine
	fmt.Printf("Completed Monitoring: %s\n", host.Hostname)
}

func CloseWhenDone(messages chan<- Host, wg *sync.WaitGroup) {
	wg.Wait()
	close(messages)
}
