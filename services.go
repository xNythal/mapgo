package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
)

//go:embed data/services.json
var servicesData []byte

type Service struct {
	Name      string  `json:"name"`
	Port      uint16  `json:"port"`
	Protocol  string  `json:"protocol"`
	Frequency float64 `json:"frequency"`
}

func loadServices() ([]Service, error) {
	var services []Service

	if err := json.Unmarshal(servicesData, &services); err != nil {
		return nil, fmt.Errorf("failed to load services database: %w", err)
	}

	return services, nil
}

func topPorts(count int) ([]uint16, error) {
	services, err := loadServices()
	if err != nil {
		return nil, err
	}

	frequencies := make(map[uint16]float64)

	for _, service := range services {
		if service.Protocol != "tcp" {
			continue
		}

		current, exists := frequencies[service.Port]
		if !exists || service.Frequency > current {
			frequencies[service.Port] = service.Frequency
		}
	}

	type portFrequency struct {
		port      uint16
		frequency float64
	}

	ranked := make([]portFrequency, 0, len(frequencies))

	for port, frequency := range frequencies {
		ranked = append(ranked, portFrequency{port, frequency})
	}

	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].frequency == ranked[j].frequency {
			return ranked[i].port < ranked[j].port
		}

		return ranked[i].frequency > ranked[j].frequency
	})

	if count > len(ranked) {
		count = len(ranked)
	}

	ports := make([]uint16, count)

	for i := range count {
		ports[i] = ranked[i].port
	}

	return ports, nil
}
