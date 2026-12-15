package main

import (
	"context"
	_ "embed"
	"fmt"
	"time"
)

// Dewi (Indonesian, soft & friendly) activation-code announcement.
//
// Clips are 48 kHz stereo S16LE raw PCM, loudness-matched to the Dewi welcome
// (-16 LUFS, TP -1.5 dBTP). The digits are the same Dewi renders the Wi-Fi
// provisioning prompts use, so the device keeps one voice; the lead-in is
// rendered once with that voice. Regenerate with
// core-firmware/builder/build_act_voice.py.
//
//go:embed actvoice/lead.pcm
var actVoiceLeadPCM []byte

//go:embed actvoice/d0.pcm
var actVoiceDigit0PCM []byte

//go:embed actvoice/d1.pcm
var actVoiceDigit1PCM []byte

//go:embed actvoice/d2.pcm
var actVoiceDigit2PCM []byte

//go:embed actvoice/d3.pcm
var actVoiceDigit3PCM []byte

//go:embed actvoice/d4.pcm
var actVoiceDigit4PCM []byte

//go:embed actvoice/d5.pcm
var actVoiceDigit5PCM []byte

//go:embed actvoice/d6.pcm
var actVoiceDigit6PCM []byte

//go:embed actvoice/d7.pcm
var actVoiceDigit7PCM []byte

//go:embed actvoice/d8.pcm
var actVoiceDigit8PCM []byte

//go:embed actvoice/d9.pcm
var actVoiceDigit9PCM []byte

var actVoiceDigitsPCM = [10][]byte{
	actVoiceDigit0PCM, actVoiceDigit1PCM, actVoiceDigit2PCM, actVoiceDigit3PCM,
	actVoiceDigit4PCM, actVoiceDigit5PCM, actVoiceDigit6PCM, actVoiceDigit7PCM,
	actVoiceDigit8PCM, actVoiceDigit9PCM,
}

const (
	actDigitGapMs = 260 // clear pause between spoken digits
	actLeadGapMs  = 420 // pause after "Kode aktivasi Clova adalah"
)

// actAnnounceHook overrides playback in offline unit tests (nil in production).
var actAnnounceHook func(code string, pcm []byte)

// actSilencePCM returns ms of silent 48 kHz stereo S16LE PCM.
func actSilencePCM(ms int) []byte {
	return make([]byte, 48000*ms/1000*4)
}

// activationAnnouncementPCM assembles the lead-in plus every digit of code,
// separated by a fixed pause, so a 6-digit code is read as "0 4 2 1 9 7"
// rather than one run-on number. Non-digit characters are ignored; a code with
// no digits yields nothing to play.
func activationAnnouncementPCM(code string) []byte {
	var digits []byte
	for i := 0; i < len(code); i++ {
		if code[i] >= '0' && code[i] <= '9' {
			digits = append(digits, code[i])
		}
	}
	if len(digits) == 0 {
		return nil
	}
	out := make([]byte, 0, len(actVoiceLeadPCM)+len(digits)*len(actVoiceDigitsPCM[0]))
	out = append(out, actVoiceLeadPCM...)
	out = append(out, actSilencePCM(actLeadGapMs)...)
	for i, d := range digits {
		out = append(out, actVoiceDigitsPCM[d-'0']...)
		if i < len(digits)-1 {
			out = append(out, actSilencePCM(actDigitGapMs)...)
		}
	}
	return out
}

// announceActivationCode speaks a pending Xiaozhi activation code with the Dewi
// voice. The caller passes the code from the latest OTA response, so what is
// spoken always matches the server's current code.
func (a *ClovaApp) announceActivationCode(code string) {
	pcm := activationAnnouncementPCM(code)
	if len(pcm) == 0 {
		return
	}
	if actAnnounceHook != nil {
		actAnnounceHook(code, pcm)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := a.player.playRaw48kStereo(ctx, pcm); err != nil {
		fmt.Printf("[OTA] Gagal membacakan kode aktivasi: %v\n", err)
	}
}

// shouldReplayActivationCode reports whether the O button must re-speak the
// pending activation code instead of opening a session. It stays true only
// while the device has not reached the server.
func (a *ClovaApp) shouldReplayActivationCode() bool {
	return a.pendingActivationCode != ""
}

// markActivated forgets the pending activation code: the device reached the
// server, so the code has been used and O returns to its normal role.
func (a *ClovaApp) markActivated() {
	a.pendingActivationCode = ""
}
