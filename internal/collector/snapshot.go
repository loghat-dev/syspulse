// 수집된 메트릭 데이터 모델(Snapshot 구조체)

package collector

// Snapshot represents a single point-in-time system measurement.
type Snapshot struct {
	Timestamp      int64   `json:"ts"`
	CPUUsagePct    float64 `json:"cpu_usage_pct"`
	Load1m         float64 `json:"load_1m"`
	MemUsedBytes   uint64  `json:"mem_used_bytes"`
	MemTotalBytes  uint64  `json:"mem_total_bytes"`
	MemUsedPct     float64 `json:"mem_used_pct"`
	DiskUsedBytes  uint64  `json:"disk_used_bytes"`
	DiskTotalBytes uint64  `json:"disk_total_bytes"`
	DiskUsedPct    float64 `json:"disk_used_pct"`
	NetRxBytesSec  float64 `json:"net_rx_bytes_sec"`
	NetTxBytesSec  float64 `json:"net_tx_bytes_sec"`
}
