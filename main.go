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
	isOnline bool
	latency  float64
}

func main() {

	// 1. Create the WaitGroup.
	wg := sync.WaitGroup{}
    
	// 2. Define your hosts.
	hosts := []Host{
		{
			hostname: "TrueNAS",
			hostIP:   "10.3.40.174",
			hostPort: 443,
			isOnline: false,
			latency:  0.08},
		{
			hostname: "UDM PRO",
			hostIP:   "10.0.40.1",
			hostPort: 443,
			isOnline: true,
			latency:  0.05},
		{
			hostname: "AdGuard",
			hostIP:   "10.3.40.33",
			hostPort: 443,
			isOnline: true,
			latency:  0.07},
		{
			hostname: "Pihole",
			hostIP:   "10.3.40.6",
			hostPort: 443,
			isOnline: true,
			latency:  0.06},
	}

    // 3. Create the buffered Host results channel.
	results := make(chan Host, 3)

    // 4. Print the application header.
	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"
	printHeader(appName, appVersion)
	fmt.Println("Monitoring Hosts: ", len(hosts))

    // 5. Record the monitoring start time.
	startTime := time.Now()

    // 6. Loop through the hosts.
    for i := range hosts {
		host := &hosts[i] // Get a pointer to the current host in the slice
		wg.Add(1)
		go monitorHosts(host, &wg, results)
	}

    // 7. Launch closeWhenDone as a goroutine.
	go closeWhenDone(results, &wg)

    // 8. Call receiveResults normally.
    receiveResults(results)

    // 9. Calculate the total execution time.
	completionTime := time.Since(startTime)

    // 10. Print the monitoring completion message.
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
	fmt.Printf("  Host Status: %s\n", getHostStatus(host.isOnline))
	fmt.Printf("  Latency: %.2f ms\n", host.latency)
}

func getHostStatus(isOnline bool) string {
	if isOnline {
		return "Online"
	}

	return "Offline"
}

func validateHost(host *Host) error {
	if host.hostname == "" {
		return errors.New("hostname cannot be empty")
	}
	if host.hostIP == "" {
		return errors.New("host IP cannot be empty")
	}
	if host.hostPort <= 0 || host.hostPort > 65535 {
		return errors.New("host port must be between 1 and 65535")
	}

	return nil
}

func checkHost(host *Host) (bool, float64, error) {
	destintion := net.JoinHostPort(host.hostIP, strconv.Itoa(host.hostPort))
	start := time.Now()
	conn, err := net.DialTimeout("tcp", destintion, 2*time.Second)
	if err != nil {
		return false, 0, err
	}
	defer conn.Close()

	return true, time.Since(start).Seconds() * 1000, nil
}

func monitorHosts(host *Host, wg *sync.WaitGroup, results chan<- Host) {

	defer wg.Done() // Decrement the counter when the goroutine completes

	fmt.Printf("Monitoring Host: %s\n", host.hostname)
	if err := validateHost(host); err != nil {
		fmt.Printf("Error validating host %s: %v\n", host.hostname, err)
		return
	}

	online, latency, err := checkHost(host)

	if err != nil || !online {
		fmt.Printf("Host %s is unavailable: %v\n", host.hostname, err)
	}

	host.isOnline = online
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

    // 1. Wait for all producers to finish.
    wg.Wait()

    // 2. Close the channel.
    close(messages)
}