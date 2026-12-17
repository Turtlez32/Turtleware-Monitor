package display

import (
	"fmt"
	"turtleware-monitor/monitor"
)

func ReceiveResults(results <-chan monitor.Host) {
	for host := range results {
		printHost(&host)
		fmt.Println()
	}
}

func getHostStatus(status monitor.HostStatus) string {

	switch status {
	case monitor.Online:
		return "Online"
	case monitor.Offline:
		return "Offline"
	case monitor.Invalid:
		return "Invalid"
	case monitor.Unchecked:
		return "Unchecked"
	default:
		return "Unknown"
	}
}

func PrintHeader(name, version string) {
	fmt.Printf("%s v%s \n", name, version)
}

func printHost(host *monitor.Host) {
	fmt.Println("  Host Name:", host.Hostname)
	fmt.Println("  Host IP:", host.HostIP)
	fmt.Printf("  Host Port: %v\n", host.HostPort)
	fmt.Printf("  Host Status: %s\n", getHostStatus(host.Status))

	if host.Status == monitor.Online {
		fmt.Printf("  Latency: %.2f ms\n", host.Latency)
	} else {
		fmt.Printf("  Latency: N/A\n")
	}

}
