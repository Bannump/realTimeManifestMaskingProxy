package main

import (
	"net/http"
	"sync"
	"sync/atomic"
)

var (
	transformLatencyMicros uint64
	requestCount           uint64
	mu                     sync.Mutex
	latencySamples         []uint64
	maxSamples             = 1000
)

func recordTransformLatency(micros uint64) {
	atomic.AddUint64(&requestCount, 1)
	atomic.StoreUint64(&transformLatencyMicros, micros)
	mu.Lock()
	defer mu.Unlock()
	if len(latencySamples) >= maxSamples {
		latencySamples = latencySamples[1:]
	}
	latencySamples = append(latencySamples, micros)
}

func serveMetrics(w http.ResponseWriter, r *http.Request) {
	count := atomic.LoadUint64(&requestCount)
	last := atomic.LoadUint64(&transformLatencyMicros)
	mu.Lock()
	p99 := uint64(0)
	if len(latencySamples) > 0 {
		idx := len(latencySamples) * 99 / 100
		if idx >= len(latencySamples) {
			idx = len(latencySamples) - 1
		}
		p99 = latencySamples[idx]
	}
	mu.Unlock()

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte("# HELP orchestrator_requests_total Total stream requests\n"))
	w.Write([]byte("# TYPE orchestrator_requests_total counter\n"))
	w.Write([]byte("orchestrator_requests_total " + formatUint(count) + "\n"))
	w.Write([]byte("# HELP orchestrator_transform_latency_microseconds Last transform latency (µs)\n"))
	w.Write([]byte("# TYPE orchestrator_transform_latency_microseconds gauge\n"))
	w.Write([]byte("orchestrator_transform_latency_microseconds " + formatUint(last) + "\n"))
	w.Write([]byte("# HELP orchestrator_transform_p99_microseconds P99 transform latency (µs)\n"))
	w.Write([]byte("# TYPE orchestrator_transform_p99_microseconds gauge\n"))
	w.Write([]byte("orchestrator_transform_p99_microseconds " + formatUint(p99) + "\n"))
}

func formatUint(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
