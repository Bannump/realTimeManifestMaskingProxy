// Minimal origin server: serves a sample HLS manifest for testing.
package main

import (
	"log"
	"net/http"
)

func main() {
	sampleManifest := `#EXTM3U
#EXT-X-VERSION:3
#EXT-X-SCTE35:CUE="..."
#EXTINF:6.0,
seg1.ts
#EXT-X-SCTE35:CUE="..."
#EXTINF:6.0,
seg2.ts
#EXT-X-ENDLIST
`
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stream/playlist.m3u8" || r.URL.Path == "/stream/" || r.URL.Path == "/" {
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Write([]byte(sampleManifest))
			return
		}
		http.NotFound(w, r)
	})
	log.Println("Origin listening on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}
