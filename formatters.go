package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type ScanResult struct {
	Target   string
	Protocol string
	Ports    string
	Duration time.Duration
	Results  []PortResult
}

type PortResult struct {
	Number  uint16 `json:"number"`
	State   string `json:"state"`
	Service string `json:"service"`
}

func formatTXT(result ScanResult, includeMetadata bool) string {
	var output strings.Builder

	if includeMetadata {
		fmt.Fprintf(&output, "Target: %s\n", result.Target)
		fmt.Fprintf(&output, "Protocol: %s\n", result.Protocol)
		fmt.Fprintf(&output, "Ports: %s\n\n", result.Ports)
	}

	if len(result.Results) == 0 {
		output.WriteString("No open ports found.\n")
	} else {
		portWidth := len("PORT")
		stateWidth := len("STATE")

		for _, port := range result.Results {
			if width := len(fmt.Sprint(port.Number)); width > portWidth {
				portWidth = width
			}

			if width := len(port.State); width > stateWidth {
				stateWidth = width
			}
		}

		fmt.Fprintf(&output, "%-*s %-*s %s\n",
			portWidth, "PORT",
			stateWidth, "STATE",
			"SERVICE",
		)

		for _, port := range result.Results {
			service := port.Service
			if service == "" {
				service = "unknown"
			}

			fmt.Fprintf(&output, "%-*d %-*s %s\n",
				portWidth, port.Number,
				stateWidth, port.State,
				service,
			)
		}
	}

	fmt.Fprintf(&output, "\nScan completed in %s.\n",
		result.Duration.Round(time.Millisecond))

	return output.String()
}

func formatMarkdown(result ScanResult) string {
	var output strings.Builder

	fmt.Fprintf(&output, "**Target:** %s\n\n", result.Target)
	fmt.Fprintf(&output, "**Protocol:** %s\n\n", result.Protocol)
	fmt.Fprintf(&output, "**Ports:** %s\n\n", result.Ports)

	if len(result.Results) == 0 {
		output.WriteString("No open ports found.\n")
	} else {
		output.WriteString("| Port | State | Service |\n")
		output.WriteString("| ---: | --- | --- |\n")

		for _, port := range result.Results {
			service := port.Service
			if service == "" {
				service = "unknown"
			}

			fmt.Fprintf(&output, "| %d | %s | %s |\n",
				port.Number, port.State, service)
		}
	}

	fmt.Fprintf(&output, "\n*Scan completed in %s.*\n",
		result.Duration.Round(time.Millisecond))

	return output.String()
}

func formatJSON(result ScanResult) (string, error) {
	data := struct {
		Target   string       `json:"target"`
		Protocol string       `json:"protocol"`
		Ports    string       `json:"ports"`
		Duration string       `json:"duration"`
		Results  []PortResult `json:"results"`
	}{
		Target:   result.Target,
		Protocol: result.Protocol,
		Ports:    result.Ports,
		Duration: result.Duration.Round(time.Millisecond).String(),
		Results:  result.Results,
	}

	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	return string(encoded) + "\n", nil
}
