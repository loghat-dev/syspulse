package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"syspulse/internal/collector"
)

func main() {
	c, err := collector.New()
	if err != nil {
		log.Fatalf("init collector: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	log.Println("syspulse agent started (5s interval)")

	for {
		select {
		case <-ctx.Done():
			log.Println("shutting down...")
			return
		case <-ticker.C:
			snap, err := c.Collect()
			if err != nil {
				log.Printf("collect error: %v", err)
				continue
			}
			log.Printf("ts=%d cpu=%.2f%%", snap.Timestamp, snap.CPUUsagePct)
		}
	}
}
