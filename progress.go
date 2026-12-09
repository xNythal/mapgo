package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const progressBarWidth = 30

func renderProgress(completed, total, open int, elapsed time.Duration) {
	filled := 0

	if total > 0 {
		filled = completed * progressBarWidth / total
	}

	bar := strings.Repeat("=", filled) +
		strings.Repeat(".", progressBarWidth-filled)

	fmt.Fprintf(os.Stderr, "\r[%s] %d/%d | %d open | %.1fs",
		bar,
		completed,
		total,
		open,
		elapsed.Seconds(),
	)
}
