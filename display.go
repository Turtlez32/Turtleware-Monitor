package main

import "fmt"

func receiveResults(results <-chan Host) {
	for host := range results {
		printHost(&host)
		fmt.Println()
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
	} else {
		fmt.Printf("  Latency: N/A\n")
	}

}
