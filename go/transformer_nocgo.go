//go:build !cgo
// +build !cgo

package main

// Pure Go fallback when CGO is disabled (e.g. in some Docker builds).
func transformManifestCGO(manifest string, maskSCTE bool) string {
	return transformManifestGo(manifest, maskSCTE)
}
