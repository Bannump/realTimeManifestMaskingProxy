package main

import "strings"

// Pure Go implementation for fallback / no-CGO environments.
func transformManifestGo(manifest string, maskSCTE bool) string {
	if !maskSCTE {
		return manifest
	}
	const target = "#EXT-X-SCTE35"
	return strings.ReplaceAll(manifest, target, strings.Repeat(" ", len(target)))
}
