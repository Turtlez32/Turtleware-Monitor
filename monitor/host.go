package monitor

import "errors"

type Host struct {
	Hostname string
	HostIP   string
	HostPort int
	Status   HostStatus
	Latency  float64
}

type HostStatus int

const (
	Unchecked HostStatus = iota
	Online
	Offline
	Invalid
)

func validateHost(host *Host) error {
	if host.Hostname == "" {
		return errors.New("hostname cannot be empty")
	}
	if host.HostIP == "" {
		return errors.New("host IP cannot be empty")
	}
	if host.HostPort <= 0 || host.HostPort > 65535 {
		return errors.New("host port must be between 1 and 65535")
	}

	return nil
}
