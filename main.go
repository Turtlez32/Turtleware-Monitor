package main

import (
	"fmt"
	"sync"
	"time"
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
