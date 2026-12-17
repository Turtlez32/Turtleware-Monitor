package main

import (
	"fmt"
	"sync"
	"time"
	"turtleware-monitor/display"
	"turtleware-monitor/monitor"
)

func main() {
	wg := sync.WaitGroup{}

	hosts := []monitor.Host{
		{
			Hostname: "TrueNAS",
			HostIP:   "10.3.40.174",
			HostPort: 443},
		{
			Hostname: "UDM PRO",
			HostIP:   "10.0.40.1",
			HostPort: 443},
		{
			Hostname: "AdGuard",
			HostIP:   "10.3.40.33",
			HostPort: 443},
		{
			Hostname: "Pihole",
			HostIP:   "10.3.40.6",
			HostPort: 443},
		{
			Hostname: "test",
			HostIP:   "0",
			HostPort: 0},
	}

	results := make(chan monitor.Host, 3)

	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"
	display.PrintHeader(appName, appVersion)
	fmt.Println("Monitoring Hosts: ", len(hosts))

	startTime := time.Now()

	for i := range hosts {
		host := &hosts[i] // Get a pointer to the current host in the slice
		wg.Add(1)
		go monitor.MonitorHost(host, &wg, results)
	}

	go monitor.CloseWhenDone(results, &wg)

	display.ReceiveResults(results)

	completionTime := time.Since(startTime)

	fmt.Printf("All hosts monitored in %v\n", completionTime)
	fmt.Println()
}
