package main

import (
	"fmt"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"
)

var servicesByPort = func() map[uint16]string {
	services, err := loadServices()
	if err != nil {
		panic(err)
	}

	lookup := make(map[uint16]string)

	for _, service := range services {
		if service.Protocol == "tcp" {
			if _, exists := lookup[service.Port]; !exists {
				lookup[service.Port] = service.Name
			}
		}
	}

	return lookup
}()

func scanPort(target string, port uint16, timeout time.Duration) PortResult {
	address := net.JoinHostPort(target, strconv.Itoa(int(port)))

	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return PortResult{
			Number: port,
			State:  "closed",
		}
	}

	conn.Close()

	return PortResult{
		Number:  port,
		State:   "open",
		Service: servicesByPort[port],
	}
}

func scanPorts(target string, ports []uint16, portSelection string, timeout time.Duration) ScanResult {
	start := time.Now()

	results := make(chan PortResult)
	sem := make(chan struct{}, 100)

	var wg sync.WaitGroup

	for _, port := range ports {
		wg.Add(1)

		go func(port uint16) {
			defer wg.Done()

			sem <- struct{}{}
			result := scanPort(target, port, timeout)
			<-sem

			if result.State == "open" {
				results <- result
			}
		}(port)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	result := ScanResult{
		Target:   target,
		Protocol: "TCP",
		Ports:    portSelection,
		Results:  []PortResult{},
	}

	for port := range results {
		result.Results = append(result.Results, port)
	}

	sort.Slice(result.Results, func(i, j int) bool {
		return result.Results[i].Number < result.Results[j].Number
	})

	result.Duration = time.Since(start)

	return result
}

func validateTarget(target string) error {
	if target == "" {
		return fmt.Errorf("target cannot be empty")
	}

	if _, err := net.ResolveIPAddr("ip", target); err != nil {
		return fmt.Errorf("invalid target: %s", target)
	}

	return nil
}
