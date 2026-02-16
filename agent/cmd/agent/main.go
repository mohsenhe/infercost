package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kubecostai/agent/internal/collector"
	"github.com/kubecostai/agent/internal/config"
	"github.com/kubecostai/agent/internal/shipper"
)

func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.Println("kubecostai-agent starting...")

	// ── 1. Load configuration ──────────────────────────────────────────
	cfg := config.Load()
	log.Printf("config: cluster=%s server=%s collect_interval=%s batch_size=%d mock=%v",
		cfg.ClusterID, cfg.ServerAddr, cfg.CollectInterval, cfg.BatchSize, cfg.UseMockCollector)

	// ── 2. Initialize GPU collector ────────────────────────────────────
	var gpu collector.GPUCollector
	if cfg.UseMockCollector {
		log.Printf("collector: using MockCollector with %d GPUs", cfg.MockGPUCount)
		gpu = collector.NewMockCollector(cfg.MockGPUCount)
	} else {
		log.Printf("collector: using DCGMCollector at %s", cfg.DCGMEndpoint)
		gpu = collector.NewDCGMCollector(cfg.DCGMEndpoint)
	}

	// ── 3. Initialize gRPC shipper ─────────────────────────────────────
	ship, err := shipper.NewGRPCShipper(cfg.ServerAddr, cfg.ClusterID, cfg.APIKey)
	if err != nil {
		log.Fatalf("shipper: failed to create gRPC shipper: %v", err)
	}
	log.Printf("shipper: connected to %s", cfg.ServerAddr)

	// ── 4. Initialize batcher ──────────────────────────────────────────
	batcher := shipper.NewBatcher[collector.GPUMetric](
		cfg.BatchSize,
		cfg.BatchFlushInterval,
		func(batch []collector.GPUMetric) {
			log.Printf("batcher: flushing %d GPU metrics", len(batch))
			if err := ship.SendGPUMetrics(batch); err != nil {
				log.Printf("batcher: send error (will retry next flush): %v", err)
			}
		},
	)

	// ── 5. Signal handling ─────────────────────────────────────────────
	ctx, cancel := context.WithCancel(context.Background())
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		sig := <-sigCh
		log.Printf("received signal %v, shutting down...", sig)
		cancel()
	}()

	// ── 6. Collect once immediately on startup ─────────────────────────
	collectAndBatch(gpu, batcher)

	// ── 7. Collection ticker loop ──────────────────────────────────────
	ticker := time.NewTicker(cfg.CollectInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			collectAndBatch(gpu, batcher)
		case <-ctx.Done():
			goto shutdown
		}
	}

shutdown:
	// ── 8. Graceful shutdown ───────────────────────────────────────────
	log.Println("shutdown: stopping batcher (flushing remaining metrics)...")
	batcher.Stop()

	log.Println("shutdown: closing shipper...")
	if err := ship.Close(); err != nil {
		log.Printf("shutdown: shipper close error: %v", err)
	}

	log.Println("shutdown: closing collector...")
	if err := gpu.Close(); err != nil {
		log.Printf("shutdown: collector close error: %v", err)
	}

	log.Println("shutdown: complete")
}

// collectAndBatch performs a single collection cycle: collects GPU metrics
// and adds each metric to the batcher.
func collectAndBatch(gpu collector.GPUCollector, batcher *shipper.Batcher[collector.GPUMetric]) {
	metrics, err := gpu.Collect()
	if err != nil {
		log.Printf("collect: error: %v", err)
		return
	}
	log.Printf("collect: got %d GPU metrics", len(metrics))
	for _, m := range metrics {
		batcher.Add(m)
	}
}
