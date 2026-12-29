// 다른 수집기 파일들을 묶어 5초 주기 스냅샷으로 조합

package collector

import "time"

// Collector gathers system metrics and tracks previous samples for delta calculations.
type Collector struct {
	prevCPU cpuSample
}

// New initializes a Collector with an initial baseline sample.
func New() (*Collector, error) {
	cpu, err := readCPUSample()
	if err != nil {
		return nil, err
	}

	return &Collector{
		prevCPU: cpu,
	}, nil
}

// Collect samples current system metrics and returns a Snapshot.
func (c *Collector) Collect() (Snapshot, error) {
	currCPU, err := readCPUSample()
	if err != nil {
		return Snapshot{}, err
	}

	cpuPct := calcCPUUsagePct(c.prevCPU, currCPU)
	c.prevCPU = currCPU

	return Snapshot{
		Timestamp:   time.Now().Unix(),
		CPUUsagePct: cpuPct,
	}, nil
}
