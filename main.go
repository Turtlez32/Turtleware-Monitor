package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
	"sync"
	"time"
)

type Host struct {
	hostname string
	hostIP   string
	hostPort int
	status   HostStatus
	latency  float64
}

type HostStatus int

const (
	Unchecked HostStatus = iota
	Online
	Offline
	Invalid
)

func main() {
	wg := sync.WaitGroup{}

	hosts := []Host{
		{
			hostname: "TrueNAS",
			hostIP:   "10.3.40.174",
			hostPort: 443},
		{
			hostname: "UDM PRO",
			hostIP:   "10.0.40.1",
			hostPort: 443},
		{
			hostname: "AdGuard",
			hostIP:   "10.3.40.33",
			hostPort: 443},
		{
			hostname: "Pihole",
			hostIP:   "10.3.40.6",
			hostPort: 443},
		{
			hostname: "test",
			hostIP:   "0",
			hostPort: 0},
	}

	results := make(chan Host, 3)

	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"
	printHeader(appName, appVersion)
	fmt.Println("Monitoring Hosts: ", len(hosts))

	startTime := time.Now()

	for i := range hosts {
		host := &hosts[i] // Get a pointer to the current host in the slice
		wg.Add(1)
		go monitorHost(host, &wg, results)
	}

	go closeWhenDone(results, &wg)

	receiveResults(results)

	completionTime := time.Since(startTime)

	fmt.Printf("All hosts monitored in %v\n", completionTime)
	fmt.Println()
}

func printHeader(name, version string) {
	fmt.Printf("%s v%s \n", name, version)
}

func printHost(host *Host) {
	fmt.Println("  Host Name:", host.hostname)
	fmt.Println("  Host IP:", host.hostIP)
	fmt.Printf("  Host Port: %v\n", host.hostPort)
	fmt.Printf("  Host Status: %s\n", getHostStatus(host.status))

	if host.status == Online {
		fmt.Printf("  Latency: %.2f ms\n", host.latency)
	} else if host.status == Unchecked {
		fmt.Printf("  Latency: N/A\n")
	}

}

func getHostStatus(status HostStatus) string {

	switch status {
	case Online:
		return "Online"
	case Offline:
		return "Offline"
	case Invalid:
		return "Invalid"
	case Unchecked:
		return "Unchecked"
	default:
		return "Unknown"
	}
}

func validateHost(host *Host) error {
	if host.hostname == "" {
		host.status = Invalid
		return errors.New("hostname cannot be empty")
	}
	if host.hostIP == "" {
		host.status = Invalid
		return errors.New("host IP cannot be empty")
	}
	if host.hostPort <= 0 || host.hostPort > 65535 {
		host.status = Invalid
		return errors.New("host port must be between 1 and 65535")
	}

	return nil
}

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

func receiveResults(results <-chan Host) {
	for host := range results {
		printHost(&host)
		fmt.Println()
	}
}

func closeWhenDone(messages chan<- Host, wg *sync.WaitGroup) {
	wg.Wait()
	close(messages)
}
