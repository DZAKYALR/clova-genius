package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"time"
)

//go:embed startup_chime_and_welcome.pcm
var startupChimeAndWelcomePCM []byte

func (p *AudioPlayer) playOriginalStartupChime() {
	// /tmp is reset at cold boot. A supervised client restart should stay silent.
	marker, err := os.OpenFile("/tmp/clova-original-startup-played", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return
	}
	if err != nil {
		fmt.Printf("[AUDIO] Cannot create startup marker: %v\n", err)
		return
	}
	_ = marker.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := p.playRaw48kStereo(ctx, startupChimeAndWelcomePCM); err != nil {
		p.mixer.aiQ.Clear()
		fmt.Printf("[AUDIO] Startup chime and welcome failed: %v\n", err)
		return
	}
	fmt.Println("[AUDIO] Startup chime and welcome queued and drained")
}
