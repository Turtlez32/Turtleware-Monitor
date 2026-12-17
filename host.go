package main

import "errors"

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
