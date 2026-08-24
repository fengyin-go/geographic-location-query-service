package service

import "geolocation/internal/trackparser"

func ExportOverlappingTracks(first, second string) (string, string) {
	parser := trackparser.New()
	firstTrack := parser.Parse(first)
	cached := firstTrack
	ready := make(chan struct{})
	release := make(chan struct{})
	exported := make(chan string, 1)
	go func(track []byte) {
		close(ready)
		<-release
		exported <- string(track)
	}(firstTrack)
	<-ready
	parser.Parse(second)
	close(release)
	return <-exported, string(cached)
}
