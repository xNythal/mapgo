package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/pflag"
)

func main() {
	flags := pflag.NewFlagSet("mapgo", pflag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	output := flags.StringP("output", "o", "", "Output file")
	ports := flags.StringP("ports", "p", "", "Port, inclusive range, or 'all'")
	topPortCount := flags.IntP("top-ports", "t", 0, "Scan the top N TCP ports")

	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: mapgo [options] <target>")
		fmt.Fprintln(os.Stderr)
		flags.PrintDefaults()
	}

	if err := flags.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	if flags.NArg() != 1 {
		flags.Usage()
		os.Exit(2)
	}

	target := flags.Arg(0)

	if flags.Changed("ports") && flags.Changed("top-ports") {
		fmt.Fprintln(os.Stderr, "--ports and --top-ports cannot be used together")
		os.Exit(2)
	}

	if flags.Changed("top-ports") && *topPortCount <= 0 {
		fmt.Fprintln(os.Stderr, "--top-ports must be positive")
		os.Exit(2)
	}

	portSelection := *ports
	if *topPortCount > 0 {
		portSelection = fmt.Sprintf("Top %d", *topPortCount)
	} else if portSelection == "" {
		portSelection = "Top 1024"
	} else if strings.EqualFold(strings.TrimSpace(portSelection), "all") {
		portSelection = "All ports"
	}

	var (
		portList []uint16
		err      error
	)

	if *topPortCount > 0 {
		portList, err = topPorts(*topPortCount)
	} else if *ports == "" {
		portList, err = topPorts(1024)
	} else {
		portList, err = parsePorts(*ports)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid ports: %v\n", err)
		os.Exit(2)
	}

	if err := validateTarget(target); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	format := "txt"

	if *output != "" {
		ext := strings.ToLower(filepath.Ext(*output))

		if ext != "" {
			format = strings.TrimPrefix(ext, ".")
		}

		switch format {
		case "txt", "md", "json":
		default:
			fmt.Fprintf(os.Stderr, "Unsupported output format: %s\n", format)
			os.Exit(2)
		}
	}

	fmt.Printf("Scanning %s\n", target)
	fmt.Printf("Protocol: TCP\n")
	fmt.Printf("Ports: %s\n", portSelection)

	result := scanPorts(target, portList, portSelection, 500*time.Millisecond)

	var content string

	switch format {
	case "txt":
		content = formatTXT(result, *output != "")
	case "md":
		content = formatMarkdown(result)
	case "json":
		content, err = formatJSON(result)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to format results: %v\n", err)
		os.Exit(1)
	}

	if *output != "" {
		if err := os.WriteFile(*output, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to write output: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Results saved to %s\n", *output)
	} else {
		fmt.Print("\n" + content)
	}
}
