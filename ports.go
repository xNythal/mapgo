package main

import (
	"fmt"
	"strconv"
	"strings"
)

func parsePorts(value string) ([]uint16, error) {
	if strings.EqualFold(strings.TrimSpace(value), "all") {
		ports := make([]uint16, 0, 65535)
		for port := 1; port <= 65535; port++ {
			ports = append(ports, uint16(port))
		}
		return ports, nil
	}

	parts := strings.Split(value, "-")

	if len(parts) > 2 {
		return nil, fmt.Errorf("invalid port range: %s", value)
	}

	start, err := strconv.Atoi(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid port: %s", parts[0])
	}

	end := start

	if len(parts) == 2 {
		end, err = strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("invalid port: %s", parts[1])
		}
	}

	if start < 1 || end > 65535 || start > end {
		return nil, fmt.Errorf("invalid port range: %s (valid ports: 1-65535)", value)
	}

	ports := make([]uint16, 0, end-start+1)

	for port := start; port <= end; port++ {
		ports = append(ports, uint16(port))
	}

	return ports, nil
}
