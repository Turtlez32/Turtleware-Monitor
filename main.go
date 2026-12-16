package main

import (
	"errors"
	"fmt"
	"net"
	"strconv"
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

	const appName = "Turtleware Monitor"
	const appVersion = "0.0.1"

	printHeader(appName, appVersion)

	fmt.Println("Monitoring Hosts: ", len(hosts))

	for i := range hosts {
		host := &hosts[i] // Get a pointer to the current host in the slice

		if err := validateHost(host); err != nil {
			fmt.Printf("Error validating host %s: %v\n", host.hostname, err)
			continue
		}

		online, latency, err := checkHost(host)

		if err != nil {
			fmt.Printf("Error checking host %s: %v\n", host.hostname, err)
			host.isOnline = false
			continue
		}

		if !online {
			fmt.Printf("Host %s is offline\n", host.hostname)
			continue
		}

		host.isOnline = online
		host.latency = latency

		fmt.Println()
	}

	for i := range hosts {
		host := &hosts[i] // Get a pointer to the current host in the slice
		printHost(host)
	}
}

func printHeader(name, version string) {
	fmt.Printf("%s v%s \n", name, version)
	fmt.Println()
}

func printHost(host *Host) {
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
	end := time.Now()
	return true, float64(end.Sub(start).Milliseconds()), nil
}
