package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Dewi (Indonesian, soft & friendly) voice notifications for Bluetooth Speaker mode.
// Clips are 48 kHz stereo S16LE raw PCM, loudness-matched to the Dewi welcome (-16 LUFS).
//
//go:embed btvoice/bt_active.pcm
var btVoiceActivePCM []byte

//go:embed btvoice/bt_connected.pcm
var btVoiceConnectedPCM []byte

//go:embed btvoice/bt_disconnected.pcm
var btVoiceDisconnectedPCM []byte

//go:embed btvoice/bt_exit.pcm
var btVoiceExitPCM []byte

// btCtlPath returns the Bluetooth stack controller path (overridable for testing).
func btCtlPath() string {
	if p := strings.TrimSpace(os.Getenv("CLOVA_BT_CTL")); p != "" {
		return p
	}
	return "/opt/bt/bin/clova-bt-ctl"
}

// playBTClipHook overrides playback in offline unit tests (nil in production).
var playBTClipHook func(pcm []byte)

// playBTClip plays a notification clip through the AI mixer (which applies device volume).
// The caller decides whether the mixer is suspended.
func (a *ClovaApp) playBTClip(pcm []byte) {
	if len(pcm) == 0 {
		return
	}
	if playBTClipHook != nil {
		playBTClipHook(pcm)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := a.player.playRaw48kStereo(ctx, pcm); err != nil {
		fmt.Printf("[BT] Gagal putar notifikasi suara: %v\n", err)
	}
}

// playBTNotify speaks a notification while the BlueALSA A2DP sink owns plughw:0,0.
// It releases the sink, plays through the mixer, then hands the device back so
// music playback resumes seamlessly. No AVRCP transport commands are sent, so a
// connected phone that is not playing is never started.
func (a *ClovaApp) playBTNotify(pcm []byte) {
	a.btNotifyMu.Lock()
	defer a.btNotifyMu.Unlock()
	if !a.btActive.Load() {
		return
	}
	_ = exec.Command(btCtlPath(), "aplay-stop").Run()
	time.Sleep(250 * time.Millisecond)
	a.player.mixer.SetSuspended(false)
	a.playBTClip(pcm)
	a.player.mixer.SetSuspended(true)
	_ = exec.Command(btCtlPath(), "aplay-start").Run()
}

// readBTConnState reads the connection state published by clova-bt-ctl's watcher.
func readBTConnState() string {
	b, err := os.ReadFile("/tmp/clova-bt/state")
	if err != nil {
		return "idle"
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "idle"
	}
	return s
}

// watchBTConnection announces phone connect/disconnect while in Bluetooth Speaker mode.
// gen ties the watcher to a single BT session so a rapid toggle never leaves two
// watchers running (which would double the notifications).
func (a *ClovaApp) watchBTConnection(gen uint64) {
	last := "idle"
	for a.btActive.Load() && a.btWatchGen.Load() == gen {
		state := readBTConnState()
		if state != last {
			switch state {
			case "connected":
				fmt.Println("[BT] Ponsel terhubung -> notifikasi suara Dewi")
				a.playBTNotify(btVoiceConnectedPCM)
			case "idle":
				if last == "connected" {
					fmt.Println("[BT] Ponsel terputus -> notifikasi suara Dewi")
					a.playBTNotify(btVoiceDisconnectedPCM)
				}
			}
			last = state
		}
		time.Sleep(1500 * time.Millisecond)
	}
}
