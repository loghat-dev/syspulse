// /proc/stat 기반 CPU Delta 계산

package collector

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type cpuSample struct {
	idle  uint64
	total uint64
}

func calcCPUUsagePct(prev, curr cpuSample) float64 {
	if curr.total <= prev.total {
		return 0
	}

	totalDelta := curr.total - prev.total
	var idleDelta uint64
	if curr.idle > prev.idle {
		idleDelta = curr.idle - prev.idle
	}
	if idleDelta >= totalDelta {
		return 0
	}

	busyDelta := totalDelta - idleDelta
	return (float64(busyDelta) / float64(totalDelta)) * 100
}

func parseCPUStat(line string) (cpuSample, error) {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return cpuSample{}, fmt.Errorf("invalid /proc/stat cpu line: %q", line)
	}

	// Only sum the first 8 numeric fields (user..steal); guest/guest_nice are already included.
	limit := len(fields)
	if limit > 9 {
		limit = 9
	}

	var total, idle uint64
	for i := 1; i < limit; i++ {
		val, err := strconv.ParseUint(fields[i], 10, 64)
		if err != nil {
			return cpuSample{}, fmt.Errorf("parse cpu field %d (%q): %w", i, fields[i], err)
		}
		total += val
		// fields[4] is idle, fields[5] is iowait.
		if i == 4 || i == 5 {
			idle += val
		}
	}

	return cpuSample{idle: idle, total: total}, nil
}

func readCPUSample() (cpuSample, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuSample{}, fmt.Errorf("open /proc/stat: %w", err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "cpu ") {
			return parseCPUStat(line)
		}
	}
	if err := scanner.Err(); err != nil {
		return cpuSample{}, fmt.Errorf("scan /proc/stat: %w", err)
	}

	return cpuSample{}, fmt.Errorf("cpu line not found in /proc/stat")
}
