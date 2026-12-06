package main

import "fmt"

type Host struct {
	hostname string
	hostIP   string
	hostPort int
	isOnline bool
	latency  float64
}

func main() {
	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"

	

	truenas := Host{
		hostname: "TrueNAS",
		hostIP:   "10.3.40.174",
		hostPort: 443,
		isOnline: false,
		latency: 0.08,
	}
	
	printHeader(appName, appVersion)
	printHost(truenas)
}

func printHeader(name, version string) {
	fmt.Printf("%s v%s \n", name, version)
	fmt.Println()
}

func printHost(host Host) {
	fmt.Println("  Host Name:", host.hostname)
	fmt.Println("  Host IP:", host.hostIP)
	fmt.Printf("  Host Port: %v\n", host.hostPort)
	fmt.Printf("  Host Status: %s\n", getHostStatus(host.isOnline))
	fmt.Printf("  Latency: %v ms\n", host.latency)
}

func getHostStatus(isOnline bool) string {
	if isOnline {
		return "Online"
	}
	
	return "Offline"
}