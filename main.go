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
	hosts := []Host{
		{"TrueNAS", "10.3.40.174", 443, false, 0.08},
		{"Proxmox", "10.3.40.6", 443, true, 0.05},
		{"AdGuard", "10.3.40.33", 443, true, 0.07},
	}

	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"

	printHeader(appName, appVersion)

	for _, host := range hosts {
		printHost(host)
		fmt.Println()
	}

	fmt.Println("  Hosts found:", len(hosts))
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
