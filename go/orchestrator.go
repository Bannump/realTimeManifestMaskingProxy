// Orchestrator: high-concurrency middleware. Calls Python for rules, then C++ for transform.

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

const (
	controlPlaneURL = "http://control-plane:8000"
	originBaseURL   = "http://origin:8082"
)

// MaskingRules from Python Control Plane
type MaskingRules struct {
	MaskSCTE      bool   `json:"mask_scte"`
	InsertAds     bool   `json:"insert_ads"`
	CodecOverride string `json:"codec_override"`
}

func callPythonControlPlane(clientID string) (MaskingRules, error) {
	url := controlPlaneURL + "/rules/" + clientID
	resp, err := http.Get(url)
	if err != nil {
		return MaskingRules{MaskSCTE: true}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return MaskingRules{MaskSCTE: true}, fmt.Errorf("control plane: %d", resp.StatusCode)
	}
	var rules MaskingRules
	if err := json.NewDecoder(resp.Body).Decode(&rules); err != nil {
		return MaskingRules{MaskSCTE: true}, err
	}
	return rules, nil
}

func fetchManifest(path string) (string, error) {
	url := originBaseURL + path
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("origin: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func handleStreamRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	clientID := r.Header.Get("User-ID")
	if clientID == "" {
		clientID = "default"
	}
	path := r.URL.Path
	if path == "" || path == "/" {
		path = "/stream/playlist.m3u8"
	}

	// 1. Concurrent: fetch rules from Python and manifest from origin (simulated if origin down)
	var rules MaskingRules
	var manifest string
	var rulesErr, manifestErr error
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		rules, rulesErr = callPythonControlPlane(clientID)
	}()
	go func() {
		defer wg.Done()
		manifest, manifestErr = fetchManifest(path)
		if manifestErr != nil {
			// Fallback: minimal manifest for demo
			manifest = "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-SCTE35:CUE=\"...\"\n#EXTINF:6.0,\nseg1.ts\n"
		}
	}()
	wg.Wait()

	if rulesErr != nil {
		// Default rules on control plane failure
		rules = MaskingRules{MaskSCTE: true}
	}
	if manifestErr != nil && manifest == "" {
		manifest = "#EXTM3U\n#EXT-X-VERSION:3\n#EXT-X-SCTE35:CUE=\"...\"\n#EXTINF:6.0,\nseg1.ts\n"
	}

	// 2. Call Data Plane (C++ via CGO or Go fallback)
	transformed := transformManifestCGO(manifest, rules.MaskSCTE)

	// 3. Response
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(transformed))

	// Metrics: track latency
	elapsed := time.Since(start).Microseconds()
	recordTransformLatency(uint64(elapsed))
}
